package slack

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"kam/deploy/slack"
	"kam/internal/contracts/provider"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func (s handlers) ConnectApp(c *gin.Context) {
	var input ConnectAppInput
	problems, ok := s.web.Read(c, &input, 4096)
	if !ok {
		return
	}
	refresh := strings.TrimSpace(input.RefreshToken)
	if !refreshToken(refresh) {
		problems = append(problems, refreshProblem)
	}
	if s.web.Refuse(c, problems...) {
		return
	}
	if s.saveAppToken(c, refresh) {
		c.Status(http.StatusNoContent)
	}
}

var refreshProblem = provider.FieldError{Pointer: "#/refreshToken", Detail: "Enter the refresh token, which starts with xoxe- and not xoxe.xoxp-."}

func refreshToken(refresh string) bool {
	return strings.HasPrefix(refresh, "xoxe-") && len(refresh) > len("xoxe-") && len(refresh) <= 2048 && !strings.ContainsAny(refresh, " \t\r\n")
}

// saveAppToken trades the refresh token for app settings access, which kam keeps to update the app later. It answers
// the request when Slack refuses.
func (s handlers) saveAppToken(c *gin.Context, refresh string) bool {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), 15*time.Second)
	defer cancel()
	if _, err := s.RotateAppToken(ctx, s.store, refresh); err != nil {
		if RefreshRejected(err) {
			s.web.Refuse(c, provider.FieldError{Pointer: "#/refreshToken", Detail: "Slack rejected this refresh token. Each one works once, so generate a new one."})
			return false
		}
		s.web.Problem(c, http.StatusBadGateway, "Slack could not connect the app settings. Try again with a new refresh token.")
		return false
	}
	return true
}

func (s handlers) DisconnectApp(c *gin.Context) {
	if err := s.store.DeleteSlackAppConfiguration(c.Request.Context()); err != nil {
		s.itemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// SaveAppCredentials accepts an app the admin created on Slack's site, where Slack does not report back to kam. A
// refresh token is optional: with it, kam can update the app's settings later, such as its addresses.
func (s handlers) SaveAppCredentials(c *gin.Context) {
	var input SaveAppCredentialsInput
	problems, ok := s.web.Read(c, &input, 4096)
	if !ok {
		return
	}
	client, secret, signing := strings.TrimSpace(input.ClientID), strings.TrimSpace(input.ClientSecret), strings.TrimSpace(input.SigningSecret)
	if !ClientID.MatchString(client) || len(client) > 128 {
		problems = append(problems, provider.FieldError{Pointer: "#/clientId", Detail: "Enter the Client ID, which is two numbers joined by a dot."})
	}
	if !slackSecret(secret) {
		problems = append(problems, provider.FieldError{Pointer: "#/clientSecret", Detail: "Copy the full Client Secret from Basic Information in Slack."})
	}
	if !slackSecret(signing) {
		problems = append(problems, provider.FieldError{Pointer: "#/signingSecret", Detail: "Copy the full Signing Secret from Basic Information in Slack."})
	}
	refresh := strings.TrimSpace(input.RefreshToken)
	if refresh != "" && !refreshToken(refresh) {
		problems = append(problems, refreshProblem)
	}
	if s.web.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	if !s.slackAppMissing(c, ctx) || refresh != "" && !s.saveAppToken(c, refresh) {
		return
	}
	s.savePendingSlackApp(c, ctx, "", client, secret, signing)
}

// slackAppMissing reports whether the workspace still needs an app, and answers the request when it does not.
func (s handlers) slackAppMissing(c *gin.Context, ctx context.Context) bool {
	_, err := s.store.GetSlackWorkspaceStatus(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		_, err = s.store.GetPendingSlackApp(ctx)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return true
	}
	if err != nil {
		s.itemError(c, err)
		return false
	}
	s.web.Problem(c, http.StatusConflict, "This "+product.Name+" already has a Slack app.")
	return false
}

// savePendingSlackApp seals the secrets for their final tables, so installing can move them as they are.
func (s handlers) savePendingSlackApp(c *gin.Context, ctx context.Context, appID, clientID, clientSecret, signingSecret string) {
	if err := s.store.SavePendingSlackApp(ctx, queries.SavePendingSlackAppParams{
		AppID: appID, ClientID: clientID,
		EncryptedClientSecret:  s.seal(clientSecret, SignInScope),
		EncryptedSigningSecret: s.seal(signingSecret, SigningScope),
	}); err != nil {
		s.itemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s handlers) DiscardApp(c *gin.Context) {
	if err := s.store.DeletePendingSlackApp(c.Request.Context()); err != nil {
		s.itemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s handlers) StartInstall(c *gin.Context) {
	ctx := c.Request.Context()
	actor := s.web.Me(c)
	redirect := s.SignInRedirect()
	if !strings.HasPrefix(redirect, "https://") {
		s.web.Problem(c, http.StatusConflict, "Slack needs a public HTTPS callback address before "+product.Name+" can install its Slack app.")
		return
	}
	app, err := s.InstallApp(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		s.web.Problem(c, http.StatusConflict, product.Name+" has no client ID and secret for this app. Add them under Advanced first.")
		return
	}
	if err != nil {
		s.itemError(c, err)
		return
	}
	scopes, err := slack.BotScopes()
	if err != nil {
		s.itemError(c, err)
		return
	}
	state := support.Token()
	if err := s.store.StartSlackInstall(ctx, queries.StartSlackInstallParams{
		PersonID: actor.ID, ConfigID: app.ConfigID, StateHash: support.Digest(state),
	}); err != nil {
		s.itemError(c, err)
		return
	}
	query := url.Values{"client_id": {app.ClientID}, "scope": {strings.Join(scopes, ",")}, "redirect_uri": {redirect}, "state": {state}}
	if app.TeamID != "" {
		query.Set("team", app.TeamID)
	}
	c.JSON(http.StatusOK, provider.AuthorizeAnswer{AuthorizeURL: "https://slack.com/oauth/v2/authorize?" + query.Encode()})
}

// finishSlackInstall handles the shared Slack callback when its state belongs to an install, and reports whether it did.
func (s handlers) finishSlackInstall(c *gin.Context) bool {
	actor := s.web.Me(c)
	ctx, cancel := context.WithTimeout(c.Request.Context(), 18*time.Second)
	defer cancel()
	configID, err := s.store.ConsumeSlackInstall(ctx, queries.ConsumeSlackInstallParams{
		PersonID: actor.ID, StateHash: support.Digest(c.Query("state")),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false
	}
	finish := func(result, stage string) bool {
		if stage != "" {
			log.Printf("Slack install failed: %s", stage)
			s.plug.SaveError(c.Request.Context(), "Installing the app", errors.New(stage))
		}
		c.Redirect(http.StatusSeeOther, settingsPage+"?slackInstall="+result+"#slack-install")
		return true
	}
	if err != nil {
		return finish("failed", "install state unavailable")
	}
	if c.Query("error") == "access_denied" {
		return finish("cancelled", "")
	}
	code := c.Query("code")
	if code == "" || len(code) > 1024 {
		return finish("failed", "missing authorization code")
	}
	// The callback is shared with personal account linking, so the permission check happens here.
	allowed, err := s.as(actor.ID).People.Can(ctx, "integrations.manage")
	if err != nil || !allowed {
		return finish("failed", "not allowed to manage integrations")
	}
	app, err := s.InstallApp(ctx)
	if err != nil || app.ConfigID != configID {
		return finish("failed", "app credentials changed")
	}
	secret, err := s.open(app.EncryptedClientSecret, SignInScope)
	if err != nil {
		return finish("failed", "app credentials unavailable")
	}
	var installed struct {
		AccessToken string `json:"access_token"`
		AppID       string `json:"app_id"`
	}
	if err := PostForm(ctx, kit.Client, "oauth.v2.access", app.ClientID, string(secret),
		url.Values{"code": {code}, "redirect_uri": {s.SignInRedirect()}}, &installed); err != nil {
		return finish("failed", "Slack code exchange rejected")
	}
	if !strings.HasPrefix(installed.AccessToken, "xoxb-") {
		return finish("failed", "Slack did not return a long-lived bot token")
	}
	identity, err := kit.CheckBot(ctx, kit.Client, installed.AccessToken)
	if err != nil {
		return finish("failed", "bot token verification rejected")
	}
	if app.Pending != nil {
		// An app entered by hand has no known ID; its client secret already proved which app this is.
		if app.Pending.AppID != "" && installed.AppID != app.Pending.AppID {
			return finish("mismatch", "Slack approved a different app")
		}
		change, err := s.SaveNewApp(ctx, *app.Pending, identity, s.seal(installed.AccessToken, TokenScope), false)
		if err != nil {
			return finish("failed", "could not save the installed app")
		}
		if change != nil {
			return finish("replace", "")
		}
		return finish("done"+s.iconAfterInstall(c.Request.Context(), installed.AppID), "")
	}
	saved, err := s.store.SaveReinstalledSlackBot(ctx, queries.SaveReinstalledSlackBotParams{
		TeamID: identity.TeamID, BotID: identity.BotID, TeamName: identity.TeamName,
		EncryptedToken: s.seal(installed.AccessToken, TokenScope),
	})
	if err != nil {
		return finish("failed", "could not save the bot token")
	}
	if saved == 0 {
		return finish("mismatch", "Slack approved a different app or workspace")
	}
	return finish("done", "")
}

// slackSecret says whether a client or signing secret, trimmed, looks whole: 16 to 512 bytes without spaces.
func slackSecret(value string) bool {
	return len(value) >= 16 && len(value) <= 512 && !strings.ContainsAny(value, " \t\r\n")
}

type ConnectAppInput struct {
	RefreshToken string `json:"refreshToken,omitempty" check:"required,max=4000" doc:"A refresh token of Slack's app settings, which starts with xoxe-."`
}

type SaveAppCredentialsInput struct {
	ClientID      string `json:"clientId,omitempty" check:"required,max=1000" doc:"Two numbers joined by a dot."`
	ClientSecret  string `json:"clientSecret,omitempty" check:"required,max=1000" doc:"16 to 512 characters without spaces."`
	SigningSecret string `json:"signingSecret,omitempty" check:"required,max=1000" doc:"16 to 512 characters without spaces."`
	RefreshToken  string `json:"refreshToken,omitempty" check:"max=4000" doc:"Optional. A refresh token of Slack's app settings, which starts with xoxe-, so kam can update the app later."`
}
