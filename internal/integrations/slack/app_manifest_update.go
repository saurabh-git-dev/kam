package slack

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"kam/deploy/slack"
	"kam/internal/contracts/provider"
	"kam/internal/integrations/slack/queries"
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
	urls := s.ManifestURLs()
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
		s.web.Problem(c, http.StatusConflict, "Save the installed Slack app’s signing secret before updating the app.")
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
	app, err := s.store.GetSlackApp(ctx)
	if err != nil {
		s.itemError(c, err)
		return result, false
	}
	slash := cmp.Or(app.Command, slack.DefaultCommand)
	token, err := s.AppToken(ctx)
	if err != nil {
		s.slackManifestUpdateError(c, err)
		return result, false
	}
	result, err = UpdateInstalledManifest(ctx, kit.Client, string(botToken), connection.BotID, token, app.Name, slash, urls)
	if err != nil {
		s.slackManifestUpdateError(c, err)
		return result, false
	}
	// The app in Slack has the chosen command now, so the one it had before is no longer answered.
	if err := s.store.ClearAppliedSlackCommand(ctx, slash); err != nil {
		s.itemError(c, err)
		return result, false
	}
	return result, true
}

// SetAppName saves the name people see for the app in Slack and its slash command. When the app is installed and its
// settings token is saved, the app in Slack is changed at once; otherwise both are used when the app is made or next
// updated, and until then kam answers the command the app has too.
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
	command, problem := parseCommand(input.Command)
	if problem != "" {
		problems = append(problems, provider.FieldError{Pointer: "#/command", Detail: problem})
	}
	if s.web.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	err := s.store.SaveSlackApp(ctx, queries.SaveSlackAppParams{Name: name, Command: command, DefaultCommand: slack.DefaultCommand})
	if err != nil {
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

// appUpdatable reports whether kam can change the installed app in Slack: the app is installed with its signing secret,
// the app's settings token is saved and Slack can reach kam's addresses.
func (s handlers) appUpdatable(ctx context.Context) (bool, error) {
	if !s.ManifestURLs().Public() {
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

type SetAppNameInput struct {
	Name    string `json:"name,omitempty" check:"required,max=200" doc:"Up to 35 letters, digits, spaces, dots, dashes or underscores."`
	Command string `json:"command,omitempty" check:"max=200" doc:"The slash command, with or without its /: up to 32 lowercase letters, digits, dashes or underscores. Empty is the product's name."`
}

type AppNameAnswer struct {
	Slack              string `json:"slack" check:"required" enum:"updated,unchanged,later" doc:"later: the name and command are used when the app is made or next updated."`
	PermissionsUpdated bool   `json:"permissionsUpdated"`
}

func (s handlers) slackManifestUpdateError(c *gin.Context, err error) {
	status, message := http.StatusBadGateway, "Slack could not apply this update. Try again shortly."
	var refused kit.APIError
	switch {
	case errors.Is(err, ErrAppNotConnected):
		status, message = http.StatusFailedDependency, "Connect Slack app settings with a new refresh token first."
	case errors.Is(err, ErrAppIdentity):
		status, message = http.StatusFailedDependency, product.Name+" could not identify the installed Slack app. Verify the bot token and its users:read permission."
	case errors.Is(err, slack.ErrManifestRouting):
		status, message = http.StatusConflict, slack.ErrManifestRouting.Error()
	case errors.As(err, &refused) && refused == "invalid_manifest":
		status, message = http.StatusUnprocessableEntity, "Slack rejected the app's settings. Review the app manifest in Slack App settings."
	default:
		switch refusal(err) {
		case "token":
			status, message = http.StatusUnprocessableEntity, "Slack rejected the saved app settings token. Remove it, then connect again with a new refresh token."
		case "access":
			status, message = http.StatusForbidden, "The saved token cannot edit this app. Remove it, then connect with a token from the workspace that owns the app and an account that can edit it."
		case "busy":
			status, message = http.StatusTooManyRequests, "Slack is rate limiting configuration updates. Try again shortly."
		}
	}
	s.web.Problem(c, status, message)
}

// refusal says in one word why Slack did not change the app: the token is not accepted, it has no access to the app,
// Slack is busy, it did not take the picture, or anything else.
func refusal(err error) string {
	if errors.Is(err, ErrAppNotConnected) {
		return "token"
	}
	var refused kit.APIError
	if !errors.As(err, &refused) {
		return "failed"
	}
	switch refused {
	case "invalid_auth", "not_authed", "token_expired", "token_revoked", "not_allowed_token_type":
		return "token"
	case "access_denied", "missing_scope", "no_permission", "app_not_found", "app_edit_disabled", "app_not_eligible", "app_not_owned_by_manager_app", "team_access_not_granted":
		return "access"
	case "ratelimited":
		return "busy"
	case "invalid_icon_size", "error_bad_format":
		return "picture"
	}
	return "failed"
}
