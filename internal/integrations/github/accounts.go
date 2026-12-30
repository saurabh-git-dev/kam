package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/provider"
	"kam/internal/integrations/github/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/oauth2"
)

var UserTransport http.RoundTripper

// RemovePerson removes a deleted person's GitHub account and what they had started: linking it, or registering the app.
func (Provider) RemovePerson(ctx context.Context, p *provider.Plug, tx pgx.Tx, person uuid.UUID) error {
	if err := queries.New(tx).DeleteGitHubPerson(ctx, person); err != nil {
		return err
	}
	return provider.CoreOf[codehost.Core](p).RemovePersonLogin(ctx, tx, person)
}

type oauthConfig struct {
	oauth2.Config
	AppID int64
	at    place
}

func (h Service) oauth(ctx context.Context) (oauthConfig, error) {
	app, err := h.store.GetRegisteredGitHubApp(ctx)
	if err != nil {
		return oauthConfig{}, err
	}
	credentials, err := h.credentials(app.EncryptedCredentials)
	if err != nil || credentials.ClientID == "" || credentials.ClientSecret == "" {
		return oauthConfig{}, errors.New("GitHub App OAuth credentials are unavailable")
	}
	at := placeOf(app.Address)
	return oauthConfig{AppID: app.AppID, at: at,
		ClientID: credentials.ClientID, ClientSecret: credentials.ClientSecret,
		RedirectURL: h.plug.Origin + "/api/v1/integrations/github/account/callback",
		Endpoint: oauth2.Endpoint{
			AuthURL: at.web + "/login/oauth/authorize", TokenURL: at.web + "/login/oauth/access_token", AuthStyle: oauth2.AuthStyleInParams,
		}}, nil
}

func userContext(ctx context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	client := &http.Client{Transport: UserTransport, Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return context.WithValue(ctx, oauth2.HTTPClient, client), cancel
}

func readUserAPI(ctx context.Context, at place, token, path string, output any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, at.api+path, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	response, err := ctx.Value(oauth2.HTTPClient).(*http.Client).Do(req)
	if err != nil {
		return 0, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return response.StatusCode, nil
	}
	err = json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(output)
	return response.StatusCode, err
}

// UserToken is the person's user token, refreshed when it has expired. pgx.ErrNoRows when they have not linked their
// account.
func (h Service) UserToken(ctx context.Context, person uuid.UUID) (*oauth2.Token, error) {
	if _, ok := ctx.Value(oauth2.HTTPClient).(*http.Client); !ok {
		var cancel context.CancelFunc
		ctx, cancel = userContext(ctx)
		defer cancel()
	}
	scope := UserTokenScope(h.plug.SealScope, person.String())
	row, err := h.store.GetGitHubAccount(ctx, person)
	if err != nil {
		return nil, err
	}
	current, err := h.openToken(row.EncryptedToken, scope)
	if err != nil || current.Valid() {
		return current, err
	}
	config, err := h.oauth(ctx)
	if err != nil {
		return nil, err
	}
	// GitHub takes each refresh token once. The row lock makes a second request wait for the first and then use the
	// token that it saved, instead of spending the old refresh token again.
	locked, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
	defer cancel()
	// The transport of the request carries over.
	if client, ok := ctx.Value(oauth2.HTTPClient).(*http.Client); ok {
		locked = context.WithValue(locked, oauth2.HTTPClient, client)
	}
	tx, err := h.plug.DB.Begin(locked)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(locked)
	q := h.store.WithTx(tx)
	saved, err := q.LockGitHubAccount(locked, person)
	if err != nil {
		return nil, err
	}
	if current, err = h.openToken(saved, scope); err != nil || current.Valid() {
		return current, err
	}
	refreshed, err := config.TokenSource(locked, current).Token()
	if err != nil {
		return nil, err
	}
	updated, err := json.Marshal(refreshed)
	if err != nil {
		return nil, err
	}
	count, err := q.RefreshGitHubAccount(locked, queries.RefreshGitHubAccountParams{
		PersonID: person, OldEncryptedToken: saved,
		EncryptedToken: h.plug.Secrets.Seal(updated, scope),
		ExpiresAt:      pgtype.Timestamptz{Time: refreshed.Expiry, Valid: !refreshed.Expiry.IsZero()},
	})
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, errors.New("GitHub account changed while refreshing")
	}
	return refreshed, tx.Commit(locked)
}

func (h Service) openToken(sealed []byte, scope []byte) (*oauth2.Token, error) {
	decoded, err := h.plug.Secrets.Open(sealed, scope)
	var current oauth2.Token
	if err != nil || json.Unmarshal(decoded, &current) != nil {
		return nil, errors.New("invalid GitHub account token")
	}
	return &current, nil
}

func (h handlers) GitHubAccountStatus(c *gin.Context) {
	actor := h.web.Me(c)
	if _, err := h.store.GetRegisteredGitHubApp(c.Request.Context()); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusOK, GitHubAccountStatusAnswer{})
			return
		}
		h.failed(c, err)
		return
	}
	row, err := h.store.GetGitHubAccount(c.Request.Context(), actor.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusOK, GitHubAccountStatusAnswer{Available: true})
		return
	}
	if err != nil {
		h.failed(c, err)
		return
	}
	c.JSON(http.StatusOK, GitHubAccountStatusAnswer{Available: true, Linked: true, Login: row.Login})
}

func (h handlers) StartGitHubAccount(c *gin.Context) {
	actor := h.web.Me(c)
	config, err := h.oauth(c.Request.Context())
	if err != nil {
		h.failed(c, err)
		return
	}
	var input provider.LinkInput
	if err := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 1024)).Decode(&input); err != nil && !errors.Is(err, io.EOF) {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	if !h.web.Checked(c, &input) {
		return
	}
	state, verifier := h.web.LinkState(support.Token(), input.From), oauth2.GenerateVerifier()
	stored, err := h.store.PutGitHubAccountState(c.Request.Context(), queries.PutGitHubAccountStateParams{
		AppID: config.AppID, PersonID: actor.ID, StateHash: support.Digest(state),
		EncryptedVerifier: h.plug.Secrets.Seal([]byte(verifier), PKCEScope(h.plug.SealScope, actor.ID.String())),
	})
	if err != nil {
		h.failed(c, err)
		return
	}
	if stored == 0 {
		h.web.Problem(c, http.StatusConflict, "")
		return
	}
	c.JSON(http.StatusOK, provider.AuthorizeAnswer{AuthorizeURL: config.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))})
}

func (h handlers) FinishGitHubAccount(c *gin.Context) {
	actor := h.web.Me(c)
	code, state := c.Query("code"), c.Query("state")
	redirect := h.web.LinkReturn(state, settingsPage)
	failed := func() { c.Redirect(http.StatusSeeOther, redirect+"?githubAccount=failed#github-account") }
	if !manifestCode.MatchString(code) || len(state) < 32 || len(state) > 128 {
		failed()
		return
	}
	encrypted, err := h.store.ConsumeGitHubAccountState(c.Request.Context(), queries.ConsumeGitHubAccountStateParams{
		PersonID: actor.ID, StateHash: support.Digest(state),
	})
	if err != nil {
		failed()
		return
	}
	verifier, err := h.plug.Secrets.Open(encrypted, PKCEScope(h.plug.SealScope, actor.ID.String()))
	if err != nil {
		failed()
		return
	}
	config, err := h.oauth(c.Request.Context())
	if err != nil {
		failed()
		return
	}
	ctx, cancel := userContext(c.Request.Context())
	defer cancel()
	token, err := config.Exchange(ctx, code, oauth2.VerifierOption(string(verifier)))
	if err != nil || token.AccessToken == "" {
		failed()
		return
	}
	var user struct {
		ID    int64
		Login string
	}
	status, err := readUserAPI(ctx, config.at, token.AccessToken, "/user", &user)
	if err != nil || status != http.StatusOK || user.ID <= 0 || user.Login == "" {
		failed()
		return
	}
	encoded, err := json.Marshal(token)
	if err != nil {
		failed()
		return
	}
	var stored int64
	err = h.inTx(ctx, func(tx pgx.Tx, q *queries.Queries) (err error) {
		stored, err = q.SaveGitHubAccount(ctx, queries.SaveGitHubAccountParams{
			AppID: config.AppID, PersonID: actor.ID, GithubUserID: user.ID, Login: user.Login,
			EncryptedToken: h.plug.Secrets.Seal(encoded, UserTokenScope(h.plug.SealScope, actor.ID.String())),
			ExpiresAt:      pgtype.Timestamptz{Time: token.Expiry, Valid: !token.Expiry.IsZero()},
		})
		if err != nil || stored == 0 {
			return err
		}
		return h.core.SetPersonLogin(ctx, tx, actor.ID, user.Login)
	})
	if err != nil || stored == 0 {
		failed()
		return
	}
	c.Redirect(http.StatusSeeOther, redirect+"#github-account")
}

func (h handlers) GitHubUserRepositories(c *gin.Context) {
	actor := h.web.Me(c)
	app, err := h.store.GetRegisteredGitHubApp(c.Request.Context())
	if errors.Is(err, pgx.ErrNoRows) {
		h.web.Problem(c, http.StatusConflict, "")
		return
	}
	if err != nil {
		h.failed(c, err)
		return
	}
	if app.ActiveInstallationID == nil {
		h.web.Problem(c, http.StatusConflict, "")
		return
	}
	ctx, cancel := userContext(c.Request.Context())
	defer cancel()
	token, err := h.UserToken(ctx, actor.ID)
	if err != nil {
		h.web.Problem(c, http.StatusUnauthorized, "")
		return
	}
	page := 1
	if value := c.Query("page"); value != "" {
		page, err = strconv.Atoi(value)
		if err != nil || page < 1 || page > 1000 {
			h.web.Problem(c, http.StatusBadRequest, "")
			return
		}
	}
	result := GitHubUserRepositoriesAnswer{Repositories: []GitHubRepositoryName{}}
	status, err := readUserAPI(ctx, placeOf(app.Address), token.AccessToken, fmt.Sprintf("/user/installations/%d/repositories?per_page=100&page=%d", *app.ActiveInstallationID, page), &result)
	if err != nil {
		h.web.Problem(c, http.StatusBadGateway, "")
		return
	}
	switch status {
	case http.StatusOK:
		c.JSON(http.StatusOK, result)
	case http.StatusUnauthorized:
		h.web.Problem(c, http.StatusUnauthorized, "")
	case http.StatusForbidden, http.StatusNotFound:
		h.web.Problem(c, http.StatusForbidden, "")
	default:
		h.web.Problem(c, http.StatusBadGateway, "")
	}
}

func (h handlers) UnlinkGitHubAccount(c *gin.Context) {
	actor := h.web.Me(c)
	ctx := c.Request.Context()
	err := h.inTx(ctx, func(tx pgx.Tx, q *queries.Queries) error {
		if err := q.DeleteGitHubAccount(ctx, actor.ID); err != nil {
			return err
		}
		return h.core.RemovePersonLogin(ctx, tx, actor.ID)
	})
	if err != nil {
		h.failed(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type CallbackQuery struct {
	Code  string `json:"code,omitempty"`
	State string `json:"state,omitempty"`
}

type GitHubUserRepositoriesQuery struct {
	Page string `json:"page,omitempty"`
}

type GitHubUserRepositoriesAnswer struct {
	Repositories []GitHubRepositoryName `json:"repositories"`
	Total        int                    `json:"total_count"`
}

// available is false when the workspace has no GitHub App.
type GitHubAccountStatusAnswer struct {
	Available bool   `json:"available"`
	Linked    bool   `json:"linked"`
	Login     string `json:"login,omitempty"`
}
