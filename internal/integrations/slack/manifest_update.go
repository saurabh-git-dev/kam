package slack

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"kam/deploy/slack"
	"kam/internal/contracts/provider"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func (s handlers) UpdateApp(c *gin.Context) {
	if result, ok := s.updateApp(c); ok {
		c.JSON(http.StatusOK, result)
	}
}

// updateApp brings the installed app's settings in Slack up to date. When it can't, it answers the request and
// reports false.
func (s handlers) updateApp(c *gin.Context) (ManifestUpdateResult, bool) {
	var result ManifestUpdateResult
	urls := s.PilotURLs()
	if !strings.HasPrefix(urls.Command, "https://") || !strings.HasPrefix(urls.Interactions, "https://") || !strings.HasPrefix(urls.Events, "https://") {
		s.web.Problem(c, http.StatusConflict, slack.ErrPublicEndpoints.Error())
		return result, false
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 25*time.Second)
	defer cancel()
	status, err := s.store.GetSlackWorkspaceStatus(ctx)
	if err != nil {
		s.itemError(c, err)
		return result, false
	}
	if !status.CommandsConfigured {
		s.web.Problem(c, http.StatusConflict, "Save the installed Slack app’s signing secret before updating Pilot.")
		return result, false
	}
	connection, err := s.store.GetSlackWorkspaceConnection(ctx)
	if err != nil {
		s.itemError(c, err)
		return result, false
	}
	botToken, err := s.open(connection.EncryptedToken, TokenScope)
	if err != nil {
		s.itemError(c, err)
		return result, false
	}
	name, err := s.store.GetSlackAppName(ctx)
	if err != nil {
		s.itemError(c, err)
		return result, false
	}
	token, err := s.AppToken(ctx)
	if err != nil {
		s.slackManifestUpdateError(c, err)
		return result, false
	}
	result, err = UpdateInstalledManifest(ctx, kit.Client, string(botToken), connection.BotID, token, name, urls)
	if err != nil {
		s.slackManifestUpdateError(c, err)
		return result, false
	}
	return result, true
}

// SetAppName saves the name people see for the app in Slack. When Pilot is installed and the app's settings token is
// saved, the app in Slack is renamed at once; otherwise the name is used when the app is made or next updated.
func (s handlers) SetAppName(c *gin.Context) {
	var input SetAppNameInput
	problems, ok := s.web.Read(c, &input, 4096)
	if !ok {
		return
	}
	name := strings.TrimSpace(input.Name)
	if !slack.AppName.MatchString(name) {
		problems = append(problems, provider.FieldError{Pointer: "#/name", Detail: "Use up to 35 letters, digits, spaces, dots, dashes or underscores, starting with a letter or digit."})
	}
	if s.web.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	if err := s.store.SaveSlackAppName(ctx, name); err != nil {
		s.itemError(c, err)
		return
	}
	answer := AppNameAnswer{Slack: "later"}
	ready, err := s.appUpdatable(ctx)
	if err != nil {
		s.itemError(c, err)
		return
	}
	if ready {
		result, ok := s.updateApp(c)
		if !ok {
			return
		}
		answer.Slack, answer.PermissionsUpdated = "unchanged", result.PermissionsUpdated
		if result.Updated {
			answer.Slack = "updated"
		}
	}
	c.JSON(http.StatusOK, answer)
}

// appUpdatable reports whether kam can change the installed app in Slack: Pilot is installed with its signing secret,
// the app's settings token is saved and Slack can reach Pilot's addresses.
func (s handlers) appUpdatable(ctx context.Context) (bool, error) {
	if !s.PilotURLs().Public() {
		return false, nil
	}
	token, err := s.store.HasSlackAppConfiguration(ctx)
	if err != nil || !token {
		return false, err
	}
	status, err := s.store.GetSlackWorkspaceStatus(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil && status.CommandsConfigured, err
}

// SetAppNameInput is what SetAppName reads.
type SetAppNameInput struct {
	Name string `json:"name,omitempty" check:"required,max=200" doc:"Up to 35 letters, digits, spaces, dots, dashes or underscores."`
}

// AppNameAnswer says what happened to the app in Slack after its name was saved.
type AppNameAnswer struct {
	Slack              string `json:"slack" check:"required" enum:"updated,unchanged,later" doc:"later: the name is used when the app is made or next updated."`
	PermissionsUpdated bool   `json:"permissionsUpdated"`
}

func (s handlers) slackManifestUpdateError(c *gin.Context, err error) {
	status, message := http.StatusBadGateway, "Slack could not apply this update. Try again shortly."
	var apiErr kit.APIError
	switch {
	case errors.Is(err, ErrAppNotConnected):
		status, message = http.StatusFailedDependency, "Connect Slack app settings with a new refresh token first."
	case errors.Is(err, ErrAppIdentity):
		status, message = http.StatusFailedDependency, product.Name+" could not identify the installed Slack app. Verify the bot token and its users:read permission."
	case errors.Is(err, slack.ErrManifestRouting):
		status, message = http.StatusConflict, slack.ErrManifestRouting.Error()
	case errors.As(err, &apiErr):
		switch apiErr {
		case "invalid_auth", "not_authed", "token_expired", "token_revoked", "not_allowed_token_type":
			status, message = http.StatusUnprocessableEntity, "Slack rejected the saved app settings token. Remove it, then connect again with a new refresh token."
		case "access_denied", "missing_scope", "no_permission", "app_not_found", "app_edit_disabled", "app_not_eligible", "app_not_owned_by_manager_app", "team_access_not_granted":
			status, message = http.StatusForbidden, "The saved token cannot edit this app. Remove it, then connect with a token from the workspace that owns the app and an account that can edit it."
		case "invalid_manifest":
			status, message = http.StatusUnprocessableEntity, "Slack rejected the Pilot app settings. Review the app manifest in Slack App settings."
		case "ratelimited":
			status, message = http.StatusTooManyRequests, "Slack is rate limiting configuration updates. Try again shortly."
		}
	}
	s.web.Problem(c, status, message)
}
