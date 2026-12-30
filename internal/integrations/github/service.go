package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/provider"
	"kam/internal/integrations/github/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	hooksPath    = "/api/webhooks"
	WebhookPath  = hooksPath + "/github"
	settingsPage = "/settings/integrations/github"
	// relaySetting is the address that forwards GitHub's webhooks to a kam in development, such as a Smee channel.
	relaySetting = "KAM_DEV_GITHUB_RELAY_URL"
)

// Service is the GitHub provider bound to the Plug of this kam.
type Service struct {
	plug  *provider.Plug
	store *queries.Queries
	core  codehost.Core
}

func NewService(p *provider.Plug) Service {
	return Service{plug: p, store: queries.New(p.DB), core: provider.CoreOf[codehost.Core](p)}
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

func (h Service) credentials(sealed []byte) (AppCredentials, error) {
	decoded, err := h.plug.Secrets.Open(sealed, AppScope(h.plug.SealScope))
	var credentials AppCredentials
	if err == nil {
		err = json.Unmarshal(decoded, &credentials)
	}
	return credentials, err
}

func (h Service) Installation(ctx context.Context) (int64, error) {
	app, err := h.store.GetRegisteredGitHubApp(ctx)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && app.ActiveInstallationID == nil) {
		return 0, codehost.ErrNotInstalled
	}
	if err != nil {
		return 0, err
	}
	return *app.ActiveInstallationID, nil
}

func (h Service) Linked(ctx context.Context, person uuid.UUID) (bool, error) {
	_, err := h.store.GetGitHubAccount(ctx, person)
	return err == nil, nil
}

func (h Service) As(ctx context.Context, person uuid.UUID) (codehost.PersonAccess, error) {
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
	Service
	web provider.Web
}

func (h handlers) failed(c *gin.Context, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		h.web.Problem(c, http.StatusNotFound, "")
		return
	}
	if refusal, ok := errors.AsType[support.Refusal](err); ok {
		h.web.Problem(c, http.StatusConflict, string(refusal))
		return
	}
	h.web.Problem(c, http.StatusInternalServerError, "")
}

// Sealed are the saved secrets of GitHub: the App's, and people's own accounts.
func (Provider) Sealed(ctx context.Context, p *provider.Plug) ([]provider.Sealed, error) {
	h := NewService(p)
	apps, err := h.store.SealedAppSecrets(ctx)
	if err != nil {
		return nil, err
	}
	var sealed []provider.Sealed
	for _, row := range apps {
		if len(row.Credentials) > 0 {
			sealed = append(sealed, provider.Sealed{What: "The GitHub App (recreate it under Integrations)", Value: row.Credentials, Scope: AppScope(p.SealScope)})
		}
		if len(row.Secret) > 0 {
			sealed = append(sealed, provider.Sealed{What: "The webhook secret of GitHub", Value: row.Secret, Scope: SecretScope(p.SealScope, row.InstallationID)})
		}
	}
	accounts, err := h.store.SealedAccounts(ctx)
	for _, row := range accounts {
		sealed = append(sealed, provider.Sealed{What: "People's linked GitHub accounts", Value: row.EncryptedToken, Scope: UserTokenScope(p.SealScope, row.PersonID.String())})
	}
	return sealed, err
}
