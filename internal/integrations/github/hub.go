package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"kam/internal/contracts/codehost"
	"kam/internal/contracts/provider"
	"kam/internal/integrations/github/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The addresses of GitHub's own: where its webhook sends, and the page of its settings that GitHub sends people back to.
const (
	hooksPath    = "/api/webhooks"
	WebhookPath  = hooksPath + "/github"
	settingsPage = "/settings/integrations/github"
)

// Hub is GitHub as one kam reaches it through its App, with what the Plug of that kam hands it.
type Hub struct {
	plug  *provider.Plug
	store *queries.Queries
	core  codehost.Core
}

// Bind gives GitHub as the kam of the Plug reaches it.
func Bind(p *provider.Plug) Hub {
	return Hub{plug: p, store: queries.New(p.DB), core: provider.CoreOf[codehost.Core](p)}
}

// The scopes of what GitHub keeps secret. Each has the seal scope of kam in it, and must stay these bytes, or what is
// sealed stops opening.

// AppScope is the context of the credentials of the App.
func AppScope(seal string) []byte {
	return []byte("github-app:" + seal)
}

// UserTokenScope is the context of a person's user token.
func UserTokenScope(seal, person string) []byte {
	return []byte("github-user:" + seal + ":" + person)
}

// PKCEScope is the context of the verifier kept while someone links their GitHub account.
func PKCEScope(seal, person string) []byte {
	return []byte("github-pkce:" + seal + ":" + person)
}

// SecretScope is the context of the webhook secret of an installation.
func SecretScope(seal string, installation int64) []byte {
	return []byte("github:" + seal + ":" + strconv.FormatInt(installation, 10))
}

// credentials opens the credentials of the registered App.
func (h Hub) credentials(sealed []byte) (AppCredentials, error) {
	decoded, err := h.plug.Secrets.Open(sealed, AppScope(h.plug.SealScope))
	var credentials AppCredentials
	if err == nil {
		err = json.Unmarshal(decoded, &credentials)
	}
	return credentials, err
}

// Installation is the active installation of the App, or codehost.ErrNotInstalled.
func (h Hub) Installation(ctx context.Context) (int64, error) {
	app, err := h.store.GetRegisteredGitHubApp(ctx)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && app.ActiveInstallationID == nil) {
		return 0, codehost.ErrNotInstalled
	}
	if err != nil {
		return 0, err
	}
	return *app.ActiveInstallationID, nil
}

// Linked says whether the person has linked their GitHub account.
func (h Hub) Linked(ctx context.Context, person uuid.UUID) (bool, error) {
	_, err := h.store.GetGitHubAccount(ctx, person)
	return err == nil, nil
}

// As reads GitHub with the person's user token: codehost.ErrUnlinked when they have not linked their account.
func (h Hub) As(ctx context.Context, person uuid.UUID) (codehost.Personal, error) {
	ctx, cancel := userContext(ctx)
	defer cancel()
	token, err := h.UserToken(ctx, person)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, codehost.ErrUnlinked
	}
	if err != nil {
		return nil, err
	}
	at, err := h.place(ctx)
	if err != nil {
		return nil, err
	}
	return personal{github{UserTransport, token.AccessToken, at}}, nil
}

// personal is GitHub as one person sees it with their user token.
type personal struct{ github }

// Installed lists the repositories of the installation that the person's own account can open.
func (p personal) Installed(ctx context.Context, installation int64) ([]codehost.Repository, error) {
	ctx, cancel := userContext(ctx)
	defer cancel()
	found := []codehost.Repository{}
	for page := 1; page <= 10; page++ {
		var result struct {
			Total        int                    `json:"total_count"`
			Repositories []GitHubRepositoryName `json:"repositories"`
		}
		path := fmt.Sprintf("/user/installations/%d/repositories?per_page=100&page=%d", installation, page)
		status, err := readUserAPI(ctx, p.at, p.token, path, &result)
		if err != nil {
			return nil, err
		}
		switch status {
		case http.StatusOK:
		case http.StatusUnauthorized:
			return nil, codehost.ErrSignIn
		case http.StatusForbidden, http.StatusNotFound:
			return found, nil
		default:
			return nil, fmt.Errorf("GitHub answered %d", status)
		}
		for _, repo := range result.Repositories {
			if repo.ID > 0 && repo.FullName != "" {
				found = append(found, codehost.Repository{ID: repo.ID, Path: repo.FullName})
			}
		}
		if len(result.Repositories) < 100 || page*100 >= result.Total {
			break
		}
	}
	return found, nil
}

// Names gives the names of the repositories that the token can read. verified is false when GitHub could not answer
// for at least one of them.
func (p personal) Names(ctx context.Context, ids []int64) (map[int64]string, bool) {
	ctx, cancel := userContext(ctx)
	defer cancel()
	return codehost.Visible(ids, func(id int64) (string, bool) {
		var repo GitHubRepositoryName
		status, err := readUserAPI(ctx, p.at, p.token, fmt.Sprintf("/repositories/%d", id), &repo)
		if err == nil && status == http.StatusOK && repo.ID == id {
			return repo.FullName, true
		}
		return "", err == nil && (status == http.StatusNotFound || status == http.StatusForbidden)
	})
}

// Fetch reads an issue or a pull request as the person linking it.
func (p personal) Fetch(ctx context.Context, path, kind string, number int64) (int64, codehost.Subject, error) {
	ctx, cancel := userContext(ctx)
	defer cancel()
	repositoryID, kind, found, status, err := fetchSubject(ctx, p.at, p.token, path, kind, number)
	if err != nil {
		return 0, codehost.Subject{}, err
	}
	switch status {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return 0, codehost.Subject{}, codehost.ErrSignIn
	case http.StatusForbidden, http.StatusNotFound, http.StatusGone, http.StatusMovedPermanently:
		return 0, codehost.Subject{}, codehost.ErrHidden
	default:
		return 0, codehost.Subject{}, fmt.Errorf("GitHub answered %d", status)
	}
	return repositoryID, found.subject(kind), nil
}

// handlers answer the addresses of GitHub's own. Their names name the operations of the API.
type handlers struct {
	Hub
	web provider.Web
}

// failed answers an error of the store: 404 when there is no such row, 500 otherwise.
func (h handlers) failed(c *gin.Context, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		h.web.Problem(c, http.StatusNotFound, "")
		return
	}
	h.web.Problem(c, http.StatusInternalServerError, "")
}
