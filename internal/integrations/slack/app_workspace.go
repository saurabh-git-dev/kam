package slack

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"kam/deploy/slack"
	"kam/internal/contracts/host"
	"kam/internal/contracts/provider"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func (Provider) Connected(ctx context.Context, p *provider.Plug) (bool, error) {
	return connected(p)(ctx)
}

func connected(p *provider.Plug) func(ctx context.Context) (bool, error) {
	return func(ctx context.Context) (bool, error) { return queries.New(p.DB).SlackConnected(ctx) }
}

func (s handlers) slackVerificationError(c *gin.Context, err error) {
	if errors.Is(err, kit.ErrBotToken) {
		s.web.Problem(c, http.StatusUnprocessableEntity, "")
		return
	}
	s.web.Problem(c, http.StatusBadGateway, "")
}

func (s handlers) WorkspaceStatus(c *gin.Context) {
	urls := s.ManifestURLs()
	redirect, command, interactions, events := urls.Callback, urls.Command, urls.Interactions, urls.Events
	public := urls.Public()
	app, err := s.store.GetSlackApp(c.Request.Context())
	if err != nil {
		s.itemError(c, err)
		return
	}
	name, slash := cmp.Or(app.Name, product.Name), cmp.Or(app.Command, slack.DefaultCommand)
	createAppURL := slack.CreateAppURL(name, slash, redirect, command, interactions, events)
	appConnected, err := s.store.HasSlackAppConfiguration(c.Request.Context())
	if err != nil {
		s.itemError(c, err)
		return
	}
	connection, err := s.store.GetSlackWorkspaceStatus(c.Request.Context())
	if errors.Is(err, pgx.ErrNoRows) {
		_, err := s.store.GetPendingSlackApp(c.Request.Context())
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			s.itemError(c, err)
			return
		}
		created := err == nil
		answer := WorkspaceStatusAnswer{AppConnected: appConnected, AppCreated: &created, AppCommand: slash, AppliedCommand: app.AppliedCommand, AppName: name, OwnIcon: app.HasIcon, CreateAppURL: createAppURL, PublicEndpoints: public}
		if err := s.keptStatus(c.Request.Context(), &answer); err != nil {
			s.itemError(c, err)
			return
		}
		c.JSON(http.StatusOK, answer)
		return
	}
	if err != nil {
		s.itemError(c, err)
		return
	}
	signIn, err := s.store.GetSlackSignInConfig(c.Request.Context())
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		s.itemError(c, err)
		return
	}
	answer := WorkspaceStatusAnswer{
		AppConnected: appConnected, AppCommand: slash, AppliedCommand: app.AppliedCommand, AppName: name, OwnIcon: app.HasIcon, CommandURL: command, CommandsConfigured: connection.CommandsConfigured, Connected: true, CreateAppURL: createAppURL,
		EventsURL: events, InteractionURL: interactions, PublicEndpoints: public, SignInClientID: signIn.ClientID, SignInRedirectURL: redirect,
		TeamID: connection.TeamID, TeamName: connection.TeamName,
	}
	if connection.VerifiedAt.Valid {
		answer.VerifiedAt = &connection.VerifiedAt.Time
	}
	if err := s.keptStatus(c.Request.Context(), &answer); err != nil {
		s.itemError(c, err)
		return
	}
	c.JSON(http.StatusOK, answer)
}

func (s handlers) ConnectWorkspace(c *gin.Context) {
	var input ConnectWorkspaceInput
	problems, ok := s.web.Read(c, &input, 4096)
	if !ok {
		return
	}
	token := strings.TrimSpace(input.BotToken)
	if !strings.HasPrefix(token, "xoxb-") || len(token) <= len("xoxb-") || len(token) > 1024 || strings.ContainsAny(token, " \t\r\n") {
		problems = append(problems, provider.FieldError{Pointer: "#/botToken", Detail: "Enter the Bot User OAuth Token, which starts with xoxb-."})
	}
	if s.web.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	identity, err := kit.CheckBot(ctx, kit.Client, token)
	if err != nil {
		s.slackVerificationError(c, err)
		return
	}
	err = s.plug.Host.InTx(ctx, func(work host.Work) error {
		tx := work.Tx()
		change, err := s.makeRoom(ctx, work, identity, input.Replace)
		if change != nil {
			s.refuseChange(c, change)
			return errAnswered
		}
		if err == nil {
			err = s.store.WithTx(tx).SaveSlackWorkspaceConnection(ctx, queries.SaveSlackWorkspaceConnectionParams{
				TeamID: identity.TeamID, TeamName: identity.TeamName, BotID: identity.BotID,
				EncryptedToken: s.seal(token, TokenScope),
			})
		}
		return err
	})
	if errors.Is(err, errAnswered) {
		return
	}
	if err != nil {
		s.itemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s handlers) VerifyWorkspace(c *gin.Context) {
	ctx := c.Request.Context()
	connection, err := s.store.GetSlackWorkspaceConnection(ctx)
	if err != nil {
		s.itemError(c, err)
		return
	}
	token, err := s.open(connection.EncryptedToken, TokenScope)
	if err != nil {
		s.itemError(c, err)
		return
	}
	identity, err := kit.CheckBot(ctx, kit.Client, string(token))
	if err != nil {
		s.slackVerificationError(c, err)
		return
	}
	if identity.TeamID != connection.TeamID || identity.BotID != connection.BotID {
		s.web.Problem(c, http.StatusUnprocessableEntity, "")
		return
	}
	updated, err := s.store.VerifySlackWorkspaceConnection(ctx, queries.VerifySlackWorkspaceConnectionParams{
		TeamName: identity.TeamName, EncryptedToken: connection.EncryptedToken,
	})
	if err != nil {
		s.itemError(c, err)
		return
	}
	if updated == 0 {
		s.web.Problem(c, http.StatusConflict, "")
		return
	}
	c.Status(http.StatusNoContent)
}

type ConnectWorkspaceInput struct {
	BotToken string `json:"botToken,omitempty" check:"required,max=4000" doc:"The Bot User OAuth Token, which starts with xoxb-."`
	Replace  bool   `json:"replace,omitempty" doc:"Connect it also when it is another workspace than the one kept, which removes that one's data. Without it, that answers 409 with workspaceChange."`
}

type WorkspaceStatusAnswer struct {
	AppConnected       bool             `json:"appConnected"`
	AppCreated         *bool            `json:"appCreated,omitempty"`
	AppCommand         string           `json:"appCommand" check:"required" doc:"The app's slash command with its /: the one Root chose, or the product's name."`
	AppliedCommand     string           `json:"appliedCommand,omitempty" doc:"The command the app in Slack has until it is next updated, when that differs from appCommand. kam answers both."`
	AppName            string           `json:"appName" check:"required" doc:"The name of the app in Slack: the one an admin chose, or the product's."`
	OwnIcon            bool             `json:"ownIcon" doc:"The app has an uploaded icon, and not the logo of this kam."`
	CommandURL         string           `json:"commandUrl,omitempty"`
	CommandsConfigured bool             `json:"commandsConfigured,omitempty"`
	Connected          bool             `json:"connected"`
	CreateAppURL       string           `json:"createAppURL"`
	EventsURL          string           `json:"eventsUrl,omitempty"`
	InteractionURL     string           `json:"interactionUrl,omitempty"`
	PublicEndpoints    bool             `json:"publicEndpoints"`
	SignInClientID     string           `json:"signInClientId,omitempty"`
	SignInRedirectURL  string           `json:"signInRedirectUrl,omitempty"`
	TeamID             string           `json:"teamId,omitempty"`
	TeamName           string           `json:"teamName,omitempty"`
	VerifiedAt         *time.Time       `json:"verifiedAt,omitempty"`
	Kept               *KeptWorkspace   `json:"kept,omitempty" doc:"The workspace that was connected, kept while Slack is disconnected."`
	Held               *WorkspaceChange `json:"held,omitempty" doc:"The app was installed in another workspace than the one kept, and waits for a yes to replace it."`
}
