package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"kam/internal/contracts/provider"
	"kam/internal/integrations/github/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var eventName = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)

func signatureRejection(value string, body, secret []byte) string {
	if value == "" {
		return "missing_signature"
	}
	signature, ok := strings.CutPrefix(value, "sha256=")
	digest, err := hex.DecodeString(signature)
	if !ok || err != nil || len(digest) != sha256.Size {
		return "invalid_signature"
	}
	mac := hmac.New(sha256.New, secret)
	mac.Write(body)
	if !hmac.Equal(digest, mac.Sum(nil)) {
		return "signature_mismatch"
	}
	return ""
}

func positiveID(value int64) *int64 {
	if value <= 0 {
		return nil
	}
	return &value
}

func (h handlers) GitHubWebhook(c *gin.Context) {
	body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20))
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			h.web.Problem(c, http.StatusRequestEntityTooLarge, "")
		} else {
			h.web.Problem(c, http.StatusBadRequest, "")
		}
		return
	}
	event := c.GetHeader("X-GitHub-Event")
	if event == "installation" {
		h.processInstallation(c, body)
		return
	}
	settings, err := h.store.GetGitHubWorkspaceSettings(c.Request.Context())
	if err != nil {
		h.failed(c, err)
		return
	}
	secret, err := h.plug.Secrets.Open(settings.EncryptedSecret, SecretScope(h.plug.SealScope, settings.InstallationID))
	if err != nil {
		h.web.Problem(c, http.StatusInternalServerError, "")
		return
	}
	if reason := signatureRejection(c.GetHeader("X-Hub-Signature-256"), body, secret); reason != "" {
		if err := h.store.RecordGitHubRejection(c.Request.Context(), queries.RecordGitHubRejectionParams{
			Revision: settings.Revision, Reason: reason,
		}); err != nil {
			log.Printf("Could not record GitHub signature rejection: %v", err)
		}
		h.web.Problem(c, http.StatusUnauthorized, "")
		return
	}
	if event == "ping" {
		err := h.store.RecordGitHubPing(c.Request.Context(), settings.Revision)
		if err != nil {
			h.failed(c, err)
			return
		}
		c.Status(http.StatusNoContent)
		return
	}
	if !eventName.MatchString(event) {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	delivery, err := uuid.Parse(c.GetHeader("X-GitHub-Delivery"))
	if err != nil || delivery == uuid.Nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	var payload struct {
		Action                   string
		Installation, Repository struct{ ID int64 }
		Issue                    subject
		PullRequest              subject `json:"pull_request"`
	}
	if json.Unmarshal(body, &payload) != nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	if payload.Installation.ID != 0 && payload.Installation.ID != settings.InstallationID {
		c.Status(http.StatusNoContent)
		return
	}
	if payload.Repository.ID > 0 && payload.Installation.ID == 0 {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	var item subject
	switch event {
	case "issues":
		item = payload.Issue
	case "pull_request":
		item = payload.PullRequest
	}
	if !eventName.MatchString(payload.Action) {
		payload.Action = ""
	}
	// The delivery and its effects commit together, so a failed delivery can be redelivered.
	ctx := c.Request.Context()
	tx, err := h.plug.DB.Begin(ctx)
	if err != nil {
		h.web.Problem(c, http.StatusInternalServerError, "")
		return
	}
	defer tx.Rollback(ctx)
	count, err := h.store.WithTx(tx).RecordGitHubDelivery(ctx, queries.RecordGitHubDeliveryParams{
		InstallationID: settings.InstallationID, RepositoryID: positiveID(payload.Repository.ID),
		SettingsRevision: settings.Revision, DeliveryID: delivery, Event: event, Action: payload.Action,
		SubjectID: positiveID(item.ID), SubjectNumber: positiveID(item.Number),
	})
	if err != nil {
		h.web.Problem(c, http.StatusInternalServerError, "")
		return
	}
	if count == 0 {
		c.Status(http.StatusNoContent)
		return
	}
	projects, err := h.record(ctx, tx, payload.Repository.ID, event, payload.Action, item)
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		log.Printf("Could not process GitHub %s delivery: %v", event, err)
		h.plug.Note(c.Request.Context(), "Reading a message from GitHub", err)
		h.web.Problem(c, http.StatusInternalServerError, "")
		return
	}
	for _, key := range projects {
		h.plug.Announce(ctx, key)
	}
	c.Status(http.StatusAccepted)
}

func (h handlers) SaveGitHubIntegration(c *gin.Context) {
	var input SaveGitHubIntegrationInput
	problems, ok := h.web.Read(c, &input, 4096)
	if !ok {
		return
	}
	if len(input.WebhookSecret) < 32 || len(input.WebhookSecret) > 512 {
		problems = append(problems, provider.FieldError{Pointer: "#/webhookSecret", Detail: "Use 32 to 512 characters."})
	}
	if h.web.Refuse(c, problems...) {
		return
	}
	if _, err := h.store.GetRegisteredGitHubApp(c.Request.Context()); !errors.Is(err, pgx.ErrNoRows) {
		if err != nil {
			h.failed(c, err)
		} else {
			h.web.Problem(c, http.StatusConflict, "")
		}
		return
	}
	secret := h.plug.Secrets.Seal([]byte(input.WebhookSecret), SecretScope(h.plug.SealScope, input.InstallationID))
	err := h.store.SaveGitHubWorkspaceSettings(c.Request.Context(), queries.SaveGitHubWorkspaceSettingsParams{
		InstallationID: input.InstallationID, EncryptedSecret: secret,
	})
	if err != nil {
		h.web.Problem(c, http.StatusInternalServerError, "")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h handlers) GitHubIntegration(c *gin.Context) {
	app, err := h.store.GetRegisteredGitHubApp(c.Request.Context())
	result := GitHubIntegrationAnswer{Address: DefaultAddress, LocalRelay: h.plug.Relay != "", ObservedRepositoryIDs: []int64{}}
	if err == nil {
		at := placeOf(app.Address)
		result.Address = at.web
		settingsURL := ownerSettingsURL(at, app.OwnerLogin, app.OwnerType)
		registered := &RegisteredGitHubApp{
			Slug: app.Slug, Owner: app.OwnerLogin, Permissions: raw[map[string]string](app.ApprovedPermissions), Installed: app.ActiveInstallationID != nil,
			InstallURL:  at.web + "/apps/" + app.Slug + "/installations/new",
			SettingsURL: settingsURL + "/apps/" + app.Slug,
		}
		if app.ActiveInstallationID != nil {
			registered.RepositoryAccessURL = settingsURL + "/installations/" + strconv.FormatInt(*app.ActiveInstallationID, 10)
		}
		result.RegisteredApp = registered
	} else if !errors.Is(err, pgx.ErrNoRows) {
		h.failed(c, err)
		return
	}
	installation, err := h.store.GetGitHubInstallation(c.Request.Context())
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusOK, result)
		return
	}
	if err != nil {
		h.failed(c, err)
		return
	}
	last, err := h.store.LastGitHubDelivery(c.Request.Context(), installation)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		h.web.Problem(c, http.StatusInternalServerError, "")
		return
	}
	if err == nil {
		result.LastDelivery, result.LastEvent = &last.ReceivedAt.Time, &last.Event
	}
	status, err := h.store.GetGitHubWebhookStatus(c.Request.Context(), installation)
	if err != nil {
		h.failed(c, err)
		return
	}
	result.WebhookStatus, result.Configured, result.InstallationID = &status, true, &installation
	observed, err := h.store.ListObservedGitHubRepositories(c.Request.Context(), installation)
	if err != nil {
		h.failed(c, err)
		return
	}
	result.ObservedRepositoryIDs = observed
	c.JSON(http.StatusOK, result)
}

// raw is JSON passed on as the database keeps it, in the shape of T. The API description shows T.
type raw[T any] []byte

// MarshalJSON writes the JSON as it is: null when there is none.
func (r raw[T]) MarshalJSON() ([]byte, error) {
	if len(r) == 0 {
		return []byte("null"), nil
	}
	return r, nil
}

// Shape names T for the API description.
func (raw[T]) Shape() (shape T) { return }

// Page is how a list is answered, as every list of kam is: its items, and the cursor of the next page, or "".
type Page[T any] struct {
	Items []T    `json:"items"`
	Next  string `json:"next"`
}

// SaveGitHubIntegrationInput is the installation of the workspace's GitHub App and its webhook secret.
type SaveGitHubIntegrationInput struct {
	InstallationID int64  `json:"installationId,omitempty" check:"min=1"`
	WebhookSecret  string `json:"webhookSecret,omitempty" check:"required,max=512" doc:"32 to 512 bytes."`
}

// GitHubIntegrationAnswer is the workspace's GitHub App. The installation, its deliveries and repositories are set once
// it is configured.
type GitHubIntegrationAnswer struct {
	// Address is where the registered App's GitHub is, or github.com before one is registered.
	Address               string                             `json:"address" format:"uri"`
	Configured            bool                               `json:"configured"`
	InstallationID        *int64                             `json:"installationId,omitempty"`
	LastDelivery          *time.Time                         `json:"lastDelivery,omitempty"`
	LastEvent             *string                            `json:"lastEvent,omitempty"`
	LocalRelay            bool                               `json:"localRelay"`
	ObservedRepositoryIDs []int64                            `json:"observedRepositoryIds"`
	RegisteredApp         *RegisteredGitHubApp               `json:"registeredApp,omitempty"`
	WebhookStatus         *queries.GetGitHubWebhookStatusRow `json:"webhookStatus,omitempty"`
}

// RegisteredGitHubApp is the App that kam registered on GitHub, with the permissions the owner approved.
type RegisteredGitHubApp struct {
	InstallURL          string                 `json:"installURL" format:"uri"`
	Installed           bool                   `json:"installed"`
	Owner               string                 `json:"owner"`
	Permissions         raw[map[string]string] `json:"permissions" nullable:"true"`
	RepositoryAccessURL string                 `json:"repositoryAccessURL,omitempty" format:"uri"`
	SettingsURL         string                 `json:"settingsURL" format:"uri"`
	Slug                string                 `json:"slug"`
}
