package github

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"kam/internal/contracts/codehost"

	"github.com/gin-gonic/gin"
	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/jackc/pgx/v5"
)

// GitHubRepositoryName is a repository as GitHub names it.
type GitHubRepositoryName struct {
	ID       int64  `json:"id"`
	FullName string `json:"full_name"`
}

// listInstallationRepositories lists what an installation of the App reaches, asked as the App.
func listInstallationRepositories(ctx context.Context, at place, client *http.Client, credentials AppCredentials, installationID int64) ([]GitHubRepositoryName, error) {
	block, _ := pem.Decode([]byte(credentials.PrivateKey))
	if block == nil {
		return nil, errors.New("invalid GitHub App private key")
	}
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: key}, (&jose.SignerOptions{}).WithType("JWT"))
	if err != nil {
		return nil, err
	}
	// GitHub asks for a token of the App that started a minute ago, to allow for a clock that runs behind.
	now := time.Now()
	appToken, err := jwt.Signed(signer).Claims(jwt.Claims{
		Issuer: credentials.ClientID, IssuedAt: jwt.NewNumericDate(now.Add(-time.Minute)), Expiry: jwt.NewNumericDate(now.Add(5 * time.Minute)),
	}).Serialize()
	if err != nil {
		return nil, err
	}
	var access struct{ Token string }
	if err := readInstallationAPI(ctx, at, client, http.MethodPost, fmt.Sprintf("/app/installations/%d/access_tokens", installationID), appToken, http.StatusCreated, &access); err != nil {
		return nil, err
	}
	if access.Token == "" {
		return nil, errors.New("GitHub returned an empty installation token")
	}
	repositories := []GitHubRepositoryName{}
	for page := 1; ; page++ {
		var result struct {
			Total        int                    `json:"total_count"`
			Repositories []GitHubRepositoryName `json:"repositories"`
		}
		path := fmt.Sprintf("/installation/repositories?per_page=100&page=%d", page)
		if err := readInstallationAPI(ctx, at, client, http.MethodGet, path, access.Token, http.StatusOK, &result); err != nil {
			return nil, err
		}
		for _, repo := range result.Repositories {
			if repo.ID > 0 && repo.FullName != "" {
				repositories = append(repositories, repo)
			}
		}
		if len(result.Repositories) < 100 || page*100 >= result.Total {
			return repositories, nil
		}
	}
}

func readInstallationAPI(ctx context.Context, at place, client *http.Client, method, path, token string, expectedStatus int, output any) error {
	req, err := newRegistrationRequest(ctx, at, method, path)
	if err != nil {
		return err
	}
	if method == http.MethodPost {
		body := strings.NewReader(`{"permissions":{"metadata":"read"}}`)
		req.Header.Set("Content-Type", "application/json")
		req.ContentLength = int64(body.Len())
		req.Body = io.NopCloser(body)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != expectedStatus {
		return fmt.Errorf("GitHub installation API returned HTTP %d", response.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(response.Body, 4<<20)).Decode(output)
}

func (h handlers) GitHubInstallationRepositories(c *gin.Context) {
	app, err := h.store.GetRegisteredGitHubApp(c.Request.Context())
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && app.ActiveInstallationID == nil) {
		c.JSON(http.StatusOK, Page[GitHubRepositoryName]{Items: []GitHubRepositoryName{}})
		return
	}
	if err != nil {
		h.failed(c, err)
		return
	}
	credentials, err := h.credentials(app.EncryptedCredentials)
	if err != nil {
		h.web.Problem(c, http.StatusInternalServerError, "")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	repositories, err := listInstallationRepositories(ctx, placeOf(app.Address), RegistrationClient, credentials, *app.ActiveInstallationID)
	if err != nil {
		h.web.Problem(c, http.StatusBadGateway, "")
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, Page[GitHubRepositoryName]{Items: repositories})
}

// FollowInstallation moves the GitHub repositories of the workspace's projects that are listed under an earlier
// installation of its GitHub App, for example from before a reinstall, to the active installation, and gives them the
// names GitHub says. GitHub says which repositories the active installation can reach. The others are noted as
// unreachable, so they are not read and Settings shows them so; once the installation reaches one again, it is connected
// again. Nothing happens without an active installation, or when GitHub can't be asked; the repositories then stay as
// they are, and one under an earlier installation is not read.
func (h Hub) FollowInstallation(ctx context.Context) (moved, noted int64, err error) {
	app, err := h.store.GetRegisteredGitHubApp(ctx)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && app.ActiveInstallationID == nil) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, err
	}
	credentials, err := h.credentials(app.EncryptedCredentials)
	if err != nil {
		return 0, 0, errors.New("the credentials of the GitHub App could not be read")
	}
	ask, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	reachable, err := listInstallationRepositories(ask, placeOf(app.Address), RegistrationClient, credentials, *app.ActiveInstallationID)
	if err != nil {
		return 0, 0, fmt.Errorf("the repositories of the GitHub App installation could not be listed: %w", err)
	}
	found := make([]codehost.Repository, len(reachable))
	for i, repo := range reachable {
		found[i] = codehost.Repository{ID: repo.ID, Path: repo.FullName}
	}
	// The App is held while they follow, and must still have this installation, so a later change wins.
	tx, err := h.plug.DB.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := h.store.WithTx(tx).LockInstallation(ctx, app.ActiveInstallationID); errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, nil
	} else if err != nil {
		return 0, 0, err
	}
	moved, noted, err = h.core.Follow(ctx, tx, h.plug.Kind, *app.ActiveInstallationID, found)
	if err == nil {
		err = tx.Commit(ctx)
	}
	return moved, noted, err
}

// FollowInstallations does FollowInstallation when GitHub repositories are under an installation that is no longer the
// active one, noted as unreachable, or without a name yet.
func (h Hub) FollowInstallations(ctx context.Context) error {
	installation, err := h.Installation(ctx)
	if errors.Is(err, codehost.ErrNotInstalled) {
		return nil
	}
	if err != nil {
		return err
	}
	move, err := h.core.ToFollow(ctx, h.plug.Kind, installation)
	if err != nil || !move {
		return err
	}
	_, _, err = h.FollowInstallation(ctx)
	return err
}
