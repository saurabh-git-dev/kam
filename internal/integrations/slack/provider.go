// Package slack is Slack as the chat service of kam. It connects the workspace: the Pilot app there and its
// settings, sign-in with Slack and people's own Slack accounts, with their store. It sends in the background what core
// queues: notifications, changes to tracked threads, and the files people keep from Slack. It answers what Slack sends:
// /pilot, mentions of Pilot and direct messages to it, and the buttons, menus and forms of its cards and replies. It
// shows the web app an item's tracked threads and the Slack messages of its comments. How Pilot reads a message, Pilot
// AI and the work items themselves are core's, which it reaches through chat.Core.
package slack

import (
	"strings"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/provider"
)

// Kind is Slack's kind on the chat point. It names its errors, its addresses and its secrets.
const Kind = "slack"

// Provider is Slack on the chat extension point.
type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return Kind }

func (Provider) About() provider.About {
	return provider.About{Name: "Slack", Point: chat.Families.Name}
}

func (Provider) Register(*provider.Plug) error {
	chat.Families.Implement(Kind, Family)
	return nil
}

// Family is Slack. Its files are fetched in core's file work, which reports on them together with core's own.
var Family = chat.Family{Kind: chat.Kind{ID: Kind, Name: "Slack"}, FetchFile: fetchFile, Connected: connected, Forget: forget, Reacted: reacted}

// Hooks adds where Slack sends /pilot, buttons, menus and forms, and its events.
func (Provider) Hooks(p *provider.Plug, hooks provider.Routes, web provider.Web) {
	h := handlers{Bind(p), web}
	hooks.POST(strings.TrimPrefix(CommandPath, hooksPath), h.Command).Says("A slash command, sent by Slack").ReadsRaw("application/x-www-form-urlencoded").Raw(200, "application/json").Problems(400, 401, 403, 500)
	hooks.POST(strings.TrimPrefix(InteractionPath, hooksPath), h.Interaction).Says("A button, menu or form in Slack, sent by Slack").ReadsRaw("application/x-www-form-urlencoded").Raw(200, "application/json").Problems(400, 401, 403, 409, 500, 502, 503)
	hooks.POST(strings.TrimPrefix(EventsPath, hooksPath), h.Events).Says("An event, sent by Slack").ReadsRaw("application/json").Raw(200, "application/json").Problems(400, 401, 403, 500, 503)
}

// ItemRoutes adds what the web app shows of an item's Slack threads, and how it changes them.
func (Provider) ItemRoutes(p *provider.Plug, item provider.Routes, web provider.Web) {
	h := handlers{Bind(p), web}
	item.GET("/slack-threads", h.ListItemThreads).Returns(200, Page[ItemThread]{})
	item.GET("/slack-messages", h.ListCommentMessages).Returns(200, Page[CommentMessage]{})
	item.POST("/slack-threads/:thread", h.SetThreadUpdates).Reads(SetThreadUpdatesInput{}).Returns(204, nil).Problems(400, 404, 409, 502)
	item.POST("/slack-threads/:thread/share", h.ShareComment).Reads(ShareCommentInput{}).Returns(204, nil).Problems(400, 404, 409, 502)
	item.POST("/slack-threads/:thread/remove", h.UnlinkThread).Returns(204, nil).Problems(400, 404)
}

// hooksPath is where the webhooks of providers are.
const hooksPath = "/api/webhooks"

// Routes adds a person's own Slack account, and the workspace's connection in the settings.
func (Provider) Routes(p *provider.Plug, at provider.Addresses) {
	h := handlers{Bind(p), at.Web}
	// Every person, for their own account.
	own := at.Personal
	own.GET("", h.AccountStatus).Returns(200, AccountStatusAnswer{})
	own.POST("/challenge", h.StartAccountLink).Reads(StartAccountLinkInput{}).Returns(204, nil).Problems(400, 422, 424, 429, 500, 502)
	own.POST("/confirm", h.ConfirmAccountLink).Reads(ConfirmAccountLinkInput{}).Returns(204, nil).Problems(400, 409, 422)
	own.POST("/authorize", h.StartSignIn).Reads(StartSignInInput{}).Returns(200, provider.AuthorizeAnswer{}).Problems(400, 409, 422).Named("startSlackSignIn")
	own.GET("/callback", h.FinishSignIn).Says("Slack sends the browser back here after sign-in or an install").Query(FinishSignInQuery{}).Redirects(303).Named("finishSlackSignIn")
	own.POST("/notifications", h.SetNotifications).Reads(SetNotificationsInput{}).Returns(204, nil).Problems(400, 409)
	own.POST("/notifications/test", h.TestNotification).Returns(204, nil).Problems(409, 410, 424, 500, 502)
	own.POST("/unlink", h.UnlinkAccount).Returns(204, nil)
	// People who manage integrations.
	integration := at.Settings
	integration.GET("", h.WorkspaceStatus).Returns(200, WorkspaceStatusAnswer{})
	integration.POST("", h.ConnectWorkspace).Reads(ConnectWorkspaceInput{}).Returns(204, nil).Problems(400, 422, 502)
	integration.POST("/verify", h.VerifyWorkspace).Returns(204, nil).Problems(409, 422, 500, 502)
	integration.POST("/name", h.SetAppName).Reads(SetAppNameInput{}).Returns(200, AppNameAnswer{}).Problems(400, 403, 409, 422, 424, 429, 502)
	integration.POST("/update-app", h.UpdateApp).Returns(200, ManifestUpdateResult{}).Problems(409, 422, 424, 429, 502)
	integration.POST("/app", h.ConnectApp).Reads(ConnectAppInput{}).Returns(204, nil).Problems(400, 422, 502)
	integration.POST("/app/remove", h.DisconnectApp).Returns(204, nil).Named("removeSlackApp")
	integration.POST("/app/credentials", h.SaveAppCredentials).Reads(SaveAppCredentialsInput{}).Returns(204, nil).Problems(400, 409, 422, 502)
	integration.POST("/app/discard", h.DiscardApp).Returns(204, nil)
	integration.POST("/install", h.StartInstall).Returns(200, provider.AuthorizeAnswer{}).Problems(409)
	integration.POST("/sign-in", h.ConfigureSignIn).Reads(ConfigureSignInInput{}).Returns(204, nil).Problems(400, 409)
	integration.POST("/commands", h.ConfigureCommands).Reads(ConfigureCommandsInput{}).Returns(204, nil).Problems(400, 409)
	integration.POST("/disconnect", h.DisconnectWorkspace).Returns(204, nil)
}
