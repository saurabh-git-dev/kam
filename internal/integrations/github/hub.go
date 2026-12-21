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

const (
	hooksPath    = "/api/webhooks"
	WebhookPath  = hooksPath + "/github"
	settingsPage = "/settings/integrations/github"
)

type Hub struct {
	plug  *provider.Plug
	store *queries.Queries
	core  codehost.Core
}

func Bind(p *provider.Plug) Hub {
	return Hub{plug: p, store: queries.New(p.DB), core: provider.CoreOf[codehost.Core](p)}
}

// The scopes of what GitHub keeps secret. Each has the seal scope of kam in it, and must stay these bytes, or what is
// sealed stops opening.

func AppScope(seal string) []byte {
	return []byte("github-app:" + seal)
}

func UserTokenScope(seal, person string) []byte {
	return []byte("github-user:" + seal + ":" + person)
}

func PKCEScope(seal, person string) []byte {
	return []byte("github-pkce:" + seal + ":" + person)
}

func SecretScope(seal string, installation int64) []byte {
	return []byte("github:" + seal + ":" + strconv.FormatInt(installation, 10))
}

func (h Hub) credentials(sealed []byte) (AppCredentials, error) {
	decoded, err := h.plug.Secrets.Open(sealed, AppScope(h.plug.SealScope))
	var credentials AppCredentials
	if err == nil {
		err = json.Unmarshal(decoded, &credentials)
	}
	return credentials, err
}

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

func (h Hub) Linked(ctx context.Context, person uuid.UUID) (bool, error) {
	_, err := h.store.GetGitHubAccount(ctx, person)
	return err == nil, nil
}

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

type personal struct{ github }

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

func (h handlers) failed(c *gin.Context, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		h.web.Problem(c, http.StatusNotFound, "")
		return
	}
	h.web.Problem(c, http.StatusInternalServerError, "")
}
