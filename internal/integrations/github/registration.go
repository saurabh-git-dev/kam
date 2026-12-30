package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"kam/internal/contracts/provider"
	"kam/internal/integrations/github/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"kam/internal/platform/product"
)

var accountName = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9-]{0,38}$")

var appSlug = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,99}$")

var manifestCode = regexp.MustCompile("^[A-Za-z0-9_-]{1,256}$")

var errAccountNotFound = errors.New("GitHub account not found")

var RegistrationClient = &http.Client{
	Timeout:       10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// AppCredentials are what GitHub gave for the App when it was registered. They are kept sealed.
type AppCredentials struct {
	WebhookSecret string `json:"webhook_secret"`
	PrivateKey    string `json:"pem"`
	ClientID      string `json:"client_id"`
	ClientSecret  string `json:"client_secret"`
}

type manifestResult struct {
	AppCredentials
	ID    int64
	Slug  string
	Owner appOwner
}

type appOwner struct {
	ID    int64
	Login string
	Type  string
}

func ownerSettingsURL(at place, login, ownerType string) string {
	if ownerType == "Organization" {
		return at.web + "/organizations/" + url.PathEscape(login) + "/settings"
	}
	return at.web + "/settings"
}

func exchangeManifest(ctx context.Context, at place, code string) (manifestResult, error) {
	var result manifestResult
	req, err := newRegistrationRequest(ctx, at, http.MethodPost, "/app-manifests/"+code+"/conversions")
	if err != nil {
		return result, errors.New("could not create GitHub manifest conversion request")
	}
	response, err := RegistrationClient.Do(req)
	if err != nil {
		return result, errors.New("could not reach GitHub manifest conversion API")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		return result, fmt.Errorf("GitHub manifest conversion returned HTTP %d", response.StatusCode)
	}
	if json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&result) != nil || result.ID <= 0 || result.Owner.ID <= 0 ||
		!appSlug.MatchString(result.Slug) || len(result.WebhookSecret) < 32 || result.PrivateKey == "" ||
		result.ClientID == "" || result.ClientSecret == "" {
		return result, errors.New("invalid GitHub App registration")
	}
	return result, nil
}

func newRegistrationRequest(ctx context.Context, at place, method, path string) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, at.api+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	return req, nil
}

func lookUpAppOwner(ctx context.Context, at place, client *http.Client, login string) (appOwner, error) {
	var owner appOwner
	req, err := newRegistrationRequest(ctx, at, http.MethodGet, "/users/"+url.PathEscape(login))
	if err != nil {
		return owner, errors.New("could not create GitHub account lookup request")
	}
	response, err := client.Do(req)
	if err != nil {
		return owner, errors.New("could not reach GitHub account API")
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNotFound {
		return owner, errAccountNotFound
	}
	if response.StatusCode != http.StatusOK {
		return owner, fmt.Errorf("GitHub account lookup returned HTTP %d", response.StatusCode)
	}
	if json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&owner) != nil ||
		owner.ID <= 0 || !strings.EqualFold(owner.Login, login) || (owner.Type != "User" && owner.Type != "Organization") {
		return owner, errors.New("invalid GitHub account lookup response")
	}
	return owner, nil
}

func verifyAppOwner(ctx context.Context, at place, client *http.Client, login string, owner appOwner) (appOwner, error) {
	if !strings.EqualFold(login, owner.Login) {
		return appOwner{}, errors.New("GitHub App owner login does not match the requested account")
	}
	// GitHub's conversion response can report User for an organization owner.
	found, err := lookUpAppOwner(ctx, at, client, login)
	if err != nil {
		return appOwner{}, err
	}
	if found.ID != owner.ID {
		return appOwner{}, errors.New("GitHub App owner ID does not match the requested account")
	}
	return found, nil
}

func (h handlers) StartGitHubRegistration(c *gin.Context) {
	var input StartGitHubRegistrationInput
	problems, ok := h.web.Read(c, &input, 4096)
	if !ok {
		return
	}
	account, accountPointer := strings.TrimSpace(input.Account), "#/account"
	if account == "" {
		account, accountPointer = strings.TrimSpace(input.Organization), "#/organization"
	}
	if !accountName.MatchString(account) {
		problems = append(problems, provider.FieldError{Pointer: accountPointer, Detail: "Enter a GitHub account or organization name."})
	}
	input.AppName = strings.TrimSpace(input.AppName)
	if !support.ValidName(input.AppName) {
		problems = append(problems, provider.FieldError{Pointer: "#/appName", Detail: "Give the App a name of up to 120 characters."})
	}
	typed := strings.TrimSpace(input.WebhookURL)
	hook := typed
	if hook == "" {
		hook = h.plug.Setting(relaySetting)
	}
	if hook == "" {
		hook = h.plug.Origin + WebhookPath
	}
	parsed, err := url.Parse(hook)
	hookWrong := err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || parsed.User != nil || parsed.Fragment != ""
	if hookWrong && typed != "" {
		problems = append(problems, provider.FieldError{Pointer: "#/webhookUrl", Detail: "Use a full https address, such as https://" + product.Name + ".example.com" + WebhookPath + "."})
	}
	address, ok := Address(input.Address)
	if !ok {
		problems = append(problems, provider.FieldError{Pointer: "#/address", Detail: "Use github.com, or the https address of a GitHub Enterprise server."})
	}
	if h.web.Refuse(c, problems...) {
		return
	}
	at := placeOf(address)
	if hookWrong {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	current, err := h.store.GetRegisteredGitHubApp(c.Request.Context())
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		h.failed(c, err)
		return
	}
	if input.Replace != (err == nil) {
		h.web.Problem(c, http.StatusConflict, "")
		return
	}
	var replaceAppID *int64
	if input.Replace {
		replaceAppID = &current.AppID
	}
	owner, err := lookUpAppOwner(c.Request.Context(), at, RegistrationClient, account)
	if errors.Is(err, errAccountNotFound) {
		h.web.Problem(c, http.StatusNotFound, "")
		return
	}
	if err != nil {
		log.Printf("GitHub account lookup: %s", err)
		h.plug.SaveError(c.Request.Context(), "Looking up the account", err)
		h.web.Problem(c, http.StatusBadGateway, "")
		return
	}
	state := support.Token()
	actor := h.web.Me(c)
	err = h.store.StoreGitHubRegistrationState(c.Request.Context(), queries.StoreGitHubRegistrationStateParams{
		Actor: actor.ID, StateHash: support.Digest(state), Organization: owner.Login, ReplaceAppID: replaceAppID, Address: at.web,
	})
	if err != nil {
		h.failed(c, err)
		return
	}
	// Checks: read shows how the checks of a linked pull request went. Admins of an older App add it on GitHub.
	manifest := gin.H{
		"name": input.AppName, "url": h.plug.Origin, "public": false,
		"hook_attributes":     gin.H{"url": hook, "active": true},
		"redirect_url":        h.plug.Origin + "/api/v1/integrations/github/registration/callback",
		"setup_url":           h.plug.Origin + settingsPage,
		"callback_urls":       []string{h.plug.Origin + "/api/v1/integrations/github/account/callback"},
		"default_permissions": gin.H{"issues": "read", "pull_requests": "read", "contents": "read", "checks": "read"},
		"default_events":      []string{"issues", "pull_request"},
	}
	c.JSON(http.StatusOK, GitHubRegistrationAnswer{
		Action:   ownerSettingsURL(at, owner.Login, owner.Type) + "/apps/new?state=" + url.QueryEscape(state),
		Manifest: manifest,
	})
}

func (h handlers) FinishGitHubRegistration(c *gin.Context) {
	redirect := settingsPage
	code, state := c.Query("code"), c.Query("state")
	if !manifestCode.MatchString(code) || len(state) < 32 || len(state) > 128 {
		c.Redirect(http.StatusSeeOther, redirect+"?githubSetup=invalid_callback")
		return
	}
	actor := h.web.Me(c)
	registration, err := h.store.ConsumeGitHubRegistrationState(c.Request.Context(), queries.ConsumeGitHubRegistrationStateParams{
		Actor: actor.ID, StateHash: support.Digest(state),
	})
	if err != nil {
		c.Redirect(http.StatusSeeOther, redirect+"?githubSetup=expired_state")
		return
	}
	at := placeOf(registration.Address)
	result, err := exchangeManifest(c.Request.Context(), at, code)
	if err != nil {
		log.Printf("GitHub App registration: %s", err)
		h.plug.SaveError(c.Request.Context(), "Registering the app", err)
		c.Redirect(http.StatusSeeOther, redirect+"?githubSetup=conversion_failed")
		return
	}
	owner, err := verifyAppOwner(c.Request.Context(), at, RegistrationClient, registration.Organization, result.Owner)
	if err != nil {
		log.Printf("GitHub App owner verification: %s", err)
		h.plug.SaveError(c.Request.Context(), "Checking the owner of the app", err)
		c.Redirect(http.StatusSeeOther, redirect+"?githubSetup=owner_verification_failed")
		return
	}
	credentials, err := json.Marshal(result.AppCredentials)
	if err != nil {
		c.Redirect(http.StatusSeeOther, redirect+"?githubSetup=save_failed")
		return
	}
	app := queries.RegisterGitHubAppParams{
		AppID: result.ID, Slug: result.Slug, OwnerID: owner.ID, OwnerLogin: owner.Login, OwnerType: owner.Type,
		EncryptedCredentials: h.plug.Secrets.Seal(credentials, AppScope(h.plug.SealScope)), Address: at.web,
	}
	ctx := c.Request.Context()
	if registration.ReplaceAppID != nil && result.ID == *registration.ReplaceAppID {
		err = errors.New("replacement must have a new GitHub App ID")
	} else {
		err = h.inTx(ctx, func(tx pgx.Tx, q *queries.Queries) error {
			if registration.ReplaceAppID == nil {
				if _, err := q.RegisterGitHubApp(ctx, app); err != nil {
					return err
				}
				return h.syncSite(ctx, tx, q)
			}
			// The accounts were linked through the app that is replaced, so they go with it.
			_, err := q.ReplaceGitHubApp(ctx, queries.ReplaceGitHubAppParams{
				AppID: app.AppID, Slug: app.Slug, OwnerID: app.OwnerID, OwnerLogin: app.OwnerLogin,
				OwnerType: app.OwnerType, EncryptedCredentials: app.EncryptedCredentials, PreviousAppID: *registration.ReplaceAppID, Address: at.web,
			})
			if err == nil {
				err = h.core.RemoveAllLogins(ctx, tx)
			}
			if err != nil {
				return err
			}
			return h.syncSite(ctx, tx, q)
		})
	}
	if err != nil {
		c.Redirect(http.StatusSeeOther, redirect+"?githubSetup=save_failed")
		return
	}
	c.Redirect(http.StatusSeeOther, redirect)
}

func (h handlers) updateInstallation(c *gin.Context, body []byte) {
	app, err := h.store.GetRegisteredGitHubApp(c.Request.Context())
	if errors.Is(err, pgx.ErrNoRows) {
		c.Status(http.StatusNoContent)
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
	if signatureRejection(c.GetHeader("X-Hub-Signature-256"), body, []byte(credentials.WebhookSecret)) != "" {
		h.web.Problem(c, http.StatusUnauthorized, "")
		return
	}
	var payload struct {
		Action       string
		Installation struct {
			ID          int64
			AppID       int64 `json:"app_id"`
			Account     struct{ ID int64 }
			Permissions map[string]string
		}
		Repositories []struct{ ID int64 }
	}
	if json.Unmarshal(body, &payload) != nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	install := payload.Installation
	if install.ID <= 0 || install.AppID != app.AppID || install.Account.ID != app.OwnerID {
		c.Status(http.StatusNoContent)
		return
	}
	delivery, err := uuid.Parse(c.GetHeader("X-GitHub-Delivery"))
	if err != nil || delivery == uuid.Nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	switch payload.Action {
	case "created", "new_permissions_accepted", "unsuspend":
		permissions, err := json.Marshal(install.Permissions)
		if err != nil {
			h.web.Problem(c, http.StatusBadRequest, "")
			return
		}
		var accepted int64
		err = h.inTx(c.Request.Context(), func(tx pgx.Tx, q *queries.Queries) (err error) {
			accepted, err = q.AcceptGitHubInstallation(c.Request.Context(), queries.AcceptGitHubInstallationParams{
				DeliveryID: delivery, AppID: app.AppID, InstallationID: install.ID, Permissions: permissions,
				CanActivate:     payload.Action != "new_permissions_accepted",
				EncryptedSecret: h.plug.Secrets.Seal([]byte(credentials.WebhookSecret), SecretScope(h.plug.SealScope, install.ID)),
			})
			if err != nil {
				return err
			}
			return h.syncSite(c.Request.Context(), tx, q)
		})
		if err == nil && accepted > 0 {
			err = h.core.EnsureBots(c.Request.Context()) // GitHub's own bot.
		}
		if err != nil {
			h.failed(c, err)
			return
		}
		if accepted > 0 {
			// After a reinstall, the repositories linked to projects follow to this installation where it can reach
			// them. If GitHub can't be asked in time, the hourly job tries again.
			follow, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
			if _, _, err := h.FollowInstallation(follow); err != nil {
				log.Printf("GitHub repositories did not follow the new installation yet: %v", err)
			}
			cancel()
		}
		if accepted > 0 || (app.ActiveInstallationID != nil && *app.ActiveInstallationID == install.ID) {
			ids := make([]int64, 0, len(payload.Repositories))
			for _, repo := range payload.Repositories {
				if repo.ID > 0 {
					ids = append(ids, repo.ID)
				}
			}
			if len(ids) > 0 {
				err = h.store.ObserveGitHubRepositories(c.Request.Context(), queries.ObserveGitHubRepositoriesParams{
					InstallationID: install.ID, RepositoryIds: ids,
				})
				if err != nil {
					h.failed(c, err)
					return
				}
			}
		}
	case "deleted", "suspend":
		err = h.inTx(c.Request.Context(), func(tx pgx.Tx, q *queries.Queries) error {
			if _, err := q.RemoveGitHubInstallation(c.Request.Context(), queries.RemoveGitHubInstallationParams{DeliveryID: delivery, AppID: app.AppID, InstallationID: install.ID}); err != nil {
				return err
			}
			return h.syncSite(c.Request.Context(), tx, q)
		})
		if err != nil {
			h.failed(c, err)
			return
		}

	}
	c.Status(http.StatusNoContent)
}

type StartGitHubRegistrationInput struct {
	Account      string `json:"account,omitempty" check:"max=200" doc:"A GitHub login; organization is read when this is left out."`
	Organization string `json:"organization,omitempty" check:"max=200"`
	AppName      string `json:"appName,omitempty" check:"required,max=200" doc:"Up to 120 characters."`
	WebhookURL   string `json:"webhookUrl,omitempty" check:"max=4000" doc:"An https address; left out, kam uses its own."`
	Address      string `json:"address,omitempty" check:"max=200" doc:"Where GitHub is: github.com when left out, or the https address of a GitHub Enterprise server."`
	Replace      bool   `json:"replace,omitempty"`
}

type GitHubRegistrationAnswer struct {
	Action   string `json:"action" format:"uri"`
	Manifest gin.H  `json:"manifest"`
}
