package slack

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrAppNotConnected = errors.New("no Slack app configuration token is saved")

func PostForm(ctx context.Context, client *http.Client, method, clientID, secret string, form url.Values, output any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://slack.com/api/"+method, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if clientID != "" {
		req.SetBasicAuth(clientID, secret)
	}
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return errors.New("Slack token request failed")
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if err != nil {
		return err
	}
	var status kit.APIResult
	if err := json.Unmarshal(raw, &status); err != nil {
		return err
	}
	if !status.OK {
		return kit.APIError(status.Error)
	}
	return json.Unmarshal(raw, output)
}

// RotateAppToken spends a refresh token, which works once, and saves the pair that replaces it.
func (s Hub) RotateAppToken(ctx context.Context, q *queries.Queries, refresh string) (string, error) {
	var pair struct {
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresAt    int64  `json:"exp"`
	}
	if err := PostForm(ctx, kit.Client, "tooling.tokens.rotate", "", "", url.Values{"refresh_token": {refresh}}, &pair); err != nil {
		return "", err
	}
	if pair.Token == "" || pair.RefreshToken == "" || pair.ExpiresAt <= 0 {
		return "", errors.New("Slack returned an incomplete configuration token")
	}
	return pair.Token, q.SaveSlackAppConfiguration(ctx, queries.SaveSlackAppConfigurationParams{
		EncryptedAccessToken:  s.seal(pair.Token, AppAccessScope),
		EncryptedRefreshToken: s.seal(pair.RefreshToken, AppRefreshScope),
		ExpiresAt:             pgtype.Timestamptz{Time: time.Unix(pair.ExpiresAt, 0), Valid: true},
	})
}

// AppToken returns a usable configuration token. The row lock stops two requests spending one refresh token.
func (s Hub) AppToken(ctx context.Context) (string, error) {
	// A closed browser tab must not lose the replacement token after Slack has issued it.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	tx, err := s.plug.DB.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	q := s.store.WithTx(tx)
	saved, err := q.LockSlackAppConfiguration(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrAppNotConnected
	}
	if err != nil {
		return "", err
	}
	if saved.Current {
		token, err := s.open(saved.EncryptedAccessToken, AppAccessScope)
		return string(token), err
	}
	refresh, err := s.open(saved.EncryptedRefreshToken, AppRefreshScope)
	if err != nil {
		return "", err
	}
	token, err := s.RotateAppToken(ctx, q, string(refresh))
	if RefreshRejected(err) {
		// Slack will never accept this token again, so ask for a new one.
		if err := q.DeleteSlackAppConfiguration(ctx); err != nil {
			return "", err
		}
		if err := tx.Commit(ctx); err != nil {
			return "", err
		}
		return "", ErrAppNotConnected
	}
	if err != nil {
		return "", err
	}
	return token, tx.Commit(ctx)
}

func RefreshRejected(err error) bool {
	var apiErr kit.APIError
	return errors.As(err, &apiErr) && (apiErr == "invalid_refresh_token" || apiErr == "token_revoked" || apiErr == "token_expired")
}

// slackInstallApp holds the credentials for an install. Pending is set until a new app has been installed once.
type slackInstallApp struct {
	ConfigID              uuid.UUID
	ClientID, TeamID      string
	EncryptedClientSecret []byte
	Pending               *queries.GetPendingSlackAppRow
}

func (s Hub) InstallApp(ctx context.Context) (slackInstallApp, error) {
	config, err := s.store.GetSlackSignInConfig(ctx)
	if err == nil {
		return slackInstallApp{ConfigID: config.ConfigID, ClientID: config.ClientID, TeamID: config.TeamID, EncryptedClientSecret: config.EncryptedClientSecret}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return slackInstallApp{}, err
	}
	pending, err := s.store.GetPendingSlackApp(ctx)
	return slackInstallApp{ConfigID: pending.ConfigID, ClientID: pending.ClientID, EncryptedClientSecret: pending.EncryptedClientSecret, Pending: &pending}, err
}

// SaveNewApp connects the workspace a new app was installed in, with its sealed bot token. Another workspace than the
// one kept replaces it only with replace; otherwise the install waits, and the change says what replacing removes.
func (s Hub) SaveNewApp(ctx context.Context, app queries.GetPendingSlackAppRow, identity kit.BotIdentity, token []byte, replace bool) (*WorkspaceChange, error) {
	tx, err := s.plug.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	q := s.store.WithTx(tx)
	change, err := s.makeRoom(ctx, tx, identity, replace)
	if err != nil {
		return nil, err
	}
	if change != nil {
		if _, err := q.HoldSlackInstall(ctx, queries.HoldSlackInstallParams{TeamID: identity.TeamID, TeamName: identity.TeamName,
			BotID: identity.BotID, EncryptedToken: token, ConfigID: app.ConfigID}); err != nil {
			return nil, err
		}
		return change, tx.Commit(ctx)
	}
	if err := q.SaveSlackWorkspaceConnection(ctx, queries.SaveSlackWorkspaceConnectionParams{
		TeamID: identity.TeamID, TeamName: identity.TeamName, BotID: identity.BotID, EncryptedToken: token,
	}); err != nil {
		return nil, err
	}
	if _, err := q.ConfigureSlackCommands(ctx, app.EncryptedSigningSecret); err != nil {
		return nil, err
	}
	if _, err := q.SaveSlackSignInConfig(ctx, queries.SaveSlackSignInConfigParams{ClientID: app.ClientID, EncryptedClientSecret: app.EncryptedClientSecret}); err != nil {
		return nil, err
	}
	if err := q.DeletePendingSlackApp(ctx); err != nil {
		return nil, err
	}
	return nil, tx.Commit(ctx)
}
