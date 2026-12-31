// Package slack is Slack as the chat service of kam. It connects the workspace: kam's app there (the bot) and its
// settings, sign-in with Slack and people's own Slack accounts, with their store. It delivers what core hands it:
// notifications, and the changes of items to the threads linked to them and to the channels they are subscribed to,
// which core keeps; it fetches the files people keep from Slack in a job of its own. It hands core the messages and
// members of the channels and threads that kam syncs, as Slack's events and history give them, and tells it whose each
// linked account is. It answers what Slack sends: its slash command, mentions of the bot and direct
// messages to it, and the buttons, menus and forms of its cards and replies. It shows the web app an item's linked
// threads and the Slack messages of its comments. It reads a message with the rules
// of contracts/kit/commands. Pilot AI (kam's AI, which the bot asks for what its rules cannot read) and the work items
// themselves are core's, which it reaches through pilot.Core and the host services of its Plug.
package slack

import (
	"strings"

	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/points/notification"
	"kam/internal/contracts/points/pilot"
	"kam/internal/contracts/provider"
)

const Kind = "slack"

// serviceName is Slack as people call it, in the bot's texts and in a message to it.
const serviceName = "Slack"

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return Kind }

func (Provider) About() provider.About {
	return provider.About{Name: "Slack", Points: []string{discussion.Drivers.Name, notification.Channels.Name, pilot.Surfaces.Name}}
}

func (Provider) Register(*provider.Plug) error {
	discussion.Implement(Driver)
	notification.Channels.Implement(Kind, Channel)
	pilot.Surfaces.Implement(Kind, Surface)
	return nil
}

var Driver = discussion.Driver{ID: Kind, Name: serviceName, Post: post, PostCard: postCard, Update: changeCard, Places: places, Announce: announce, Self: self,
	History: history, Members: channelMembers, Channel: channelFacts, Link: placeLink,
}

func (Provider) Hooks(p *provider.Plug, hooks provider.Routes, web provider.Web) {
	h := handlers{NewService(p), web}
	hooks.POST(strings.TrimPrefix(CommandPath, hooksPath), h.Command).Says("A slash command, sent by Slack").ReadsRaw("application/x-www-form-urlencoded").Raw(200, "application/json").Problems(400, 401, 403, 500)
	hooks.POST(strings.TrimPrefix(InteractionPath, hooksPath), h.Interaction).Says("A button, menu or form in Slack, sent by Slack").ReadsRaw("application/x-www-form-urlencoded").Raw(200, "application/json").Problems(400, 401, 403, 409, 500, 502, 503)
	hooks.POST(strings.TrimPrefix(EventsPath, hooksPath), h.Events).Says("An event, sent by Slack").ReadsRaw("application/json").Raw(200, "application/json").Problems(400, 401, 403, 500, 503)
}

func (Provider) ItemRoutes(p *provider.Plug, item provider.Routes, web provider.Web) {
	h := handlers{NewService(p), web}
	item.GET("/slack-threads", h.ListItemThreads).Returns(200, Page[ItemThread]{})
	item.GET("/slack-messages", h.ListCommentMessages).Returns(200, Page[CommentMessage]{})
	item.POST("/slack-threads/:thread/share", h.ShareComment).Comments().Reads(ShareCommentInput{}).Returns(204, nil).Problems(400, 404, 409, 502)
	item.POST("/slack-threads/:thread/remove", h.UnlinkThread).Returns(204, nil).Problems(400, 404)
}

const hooksPath = "/api/webhooks"

func (Provider) Routes(p *provider.Plug, at provider.Addresses) {
	h := handlers{NewService(p), at.Web}
	own := at.Personal
	own.GET("", h.AccountStatus).Returns(200, AccountStatusAnswer{})
	own.POST("/challenge", h.StartAccountLink).Reads(StartAccountLinkInput{}).Returns(204, nil).Problems(400, 422, 424, 429, 500, 502)
	own.POST("/confirm", h.ConfirmAccountLink).Reads(ConfirmAccountLinkInput{}).Returns(204, nil).Problems(400, 409, 422)
	own.POST("/authorize", h.StartSignIn).Reads(StartSignInInput{}).Returns(200, provider.AuthorizeAnswer{}).Problems(400, 409, 422).Named("startSlackSignIn")
	own.GET("/callback", h.FinishSignIn).Says("Slack sends the browser back here after sign-in or an install").Query(FinishSignInQuery{}).Redirects(303).Named("finishSlackSignIn")
	own.POST("/notifications", h.SetNotifications).Reads(SetNotificationsInput{}).Returns(204, nil).Problems(400, 409)
	own.POST("/notifications/test", h.TestNotification).Returns(204, nil).Problems(409, 410, 424, 500, 502)
	own.POST("/unlink", h.UnlinkAccount).Returns(204, nil)
	integration := at.Settings
	integration.GET("", h.WorkspaceStatus).Returns(200, WorkspaceStatusAnswer{})
	integration.POST("", h.ConnectWorkspace).Reads(ConnectWorkspaceInput{}).Returns(204, nil).Problems(400, 409, 422, 502)
	integration.POST("/verify", h.VerifyWorkspace).Returns(204, nil).Problems(409, 422, 500, 502)
	integration.POST("/name", h.SetAppName).Reads(SetAppNameInput{}).Returns(200, AppNameAnswer{}).Problems(400, 403, 409, 422, 424, 429, 502)
	integration.POST("/update-app", h.UpdateApp).Returns(200, ManifestUpdateResult{}).Problems(409, 422, 424, 429, 502)
	integration.GET("/app-icon", h.AppIcon).Raw(200, "image/png").Problems(500)
	integration.POST("/app-icon/upload", h.UploadAppIcon).ReadsRaw("image/png").Returns(204, nil).Problems(400, 409, 413, 422, 424, 429, 500, 502)
	integration.POST("/app-icon", h.SetAppIcon).Returns(204, nil).Problems(409, 422, 424, 429, 500, 502)
	integration.GET("/app-settings", h.OpenAppSettings).Says("Sends the browser to the app's settings on Slack's site").Redirects(303)
	integration.POST("/app", h.ConnectApp).Reads(ConnectAppInput{}).Returns(204, nil).Problems(400, 422, 502)
	integration.POST("/app/remove", h.DisconnectApp).Returns(204, nil).Named("removeSlackApp")
	integration.POST("/app/credentials", h.SaveAppCredentials).Reads(SaveAppCredentialsInput{}).Returns(204, nil).Problems(400, 409, 422, 502)
	integration.POST("/app/discard", h.DiscardApp).Returns(204, nil)
	integration.POST("/install", h.StartInstall).Returns(200, provider.AuthorizeAnswer{}).Problems(409)
	integration.POST("/sign-in", h.ConfigureSignIn).Reads(ConfigureSignInInput{}).Returns(204, nil).Problems(400, 409)
	integration.POST("/commands", h.ConfigureCommands).Reads(ConfigureCommandsInput{}).Returns(204, nil).Problems(400, 409)
	integration.POST("/disconnect", h.DisconnectWorkspace).Returns(204, nil)
	integration.POST("/remove", h.RemoveWorkspace).Returns(204, nil)
	integration.POST("/replace", h.ReplaceWorkspace).Reads(ReplaceWorkspaceInput{}).Returns(204, nil).Problems(400, 409)
}
