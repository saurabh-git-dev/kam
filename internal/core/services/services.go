// Package services builds the services of kam once, for the routes and the background work to share.
package services

import (
	chatpoint "kam/internal/contracts/chat"
	"kam/internal/contracts/codehost"
	"kam/internal/contracts/notify"
	"kam/internal/core/access"
	"kam/internal/core/accounts"
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/ai"
	"kam/internal/core/app"
	"kam/internal/core/backups"
	"kam/internal/core/board"
	"kam/internal/core/bots"
	"kam/internal/core/chat"
	"kam/internal/core/codehosts"
	"kam/internal/core/files"
	"kam/internal/core/host"
	"kam/internal/core/imports"
	"kam/internal/core/inbox"
	"kam/internal/core/itemexternalchat"
	"kam/internal/core/items"
	"kam/internal/core/notifications"
	"kam/internal/core/pilot"
	"kam/internal/core/reminders"
	"kam/internal/core/settings"
	"kam/internal/core/webhooks"
)

type Core struct {
	*app.App
	Accounts      accounts.Service
	Backups       backups.Service
	Board         board.Service
	Bots          bots.Service
	Chat          chat.Service
	CodeHosts     codehosts.Service
	Files         files.Service
	Host          host.Service
	Imports       imports.Service
	Items         items.Service
	ExternalChat  itemexternalchat.Service
	Notifications notifications.Service
	Inbox         inbox.Service
	OAuth         oauth.Service
	AI            ai.Service
	Pilot         pilot.Service
	Releases      *settings.Releases
	Reminders     reminders.Service
	StepUp        access.StepUp
	Webhooks      webhooks.Service
}

func New(a *app.App) *Core {
	c := &Core{
		App:           a,
		Accounts:      accounts.NewService(a),
		Backups:       backups.NewService(a),
		Board:         board.NewService(a),
		CodeHosts:     codehosts.NewService(a),
		Files:         files.NewService(a),
		Imports:       imports.NewService(a),
		Items:         items.NewService(a),
		ExternalChat:  itemexternalchat.NewService(a),
		Notifications: notifications.NewService(a),
		Inbox:         inbox.NewService(a),
		OAuth:         oauth.New(a),
		Releases:      settings.NewReleases(a),
		Reminders:     reminders.NewService(a),
		StepUp:        access.NewStepUp(a),
		Webhooks:      webhooks.NewService(a),
		AI:            ai.NewService(a),
	}
	c.Pilot = pilot.NewService(a)
	c.Pilot.CodeHosts, c.Pilot.Reminders = c.CodeHosts, &c.Reminders
	c.Bots = bots.NewService(a, c.Pilot.Bot())
	c.Board.Bots = c.Bots
	c.Host = host.NewService(a)
	c.Host.Files, c.Host.Reminders, c.Host.ExternalChat = c.Files, &c.Reminders, c.ExternalChat
	c.Chat = chat.NewService(a)
	c.Chat.Pilot = c.Pilot
	c.Items.Sync = c.Chat
	c.Backups.Secrets = c
	c.Reminders.Send, c.Reminders.Ready, c.Reminders.Reach = c.Notifications.SendNote, c.Notifications.ChannelReady, c.Notifications.Reach
	c.Reminders.Pilot = c.Pilot.RunReminder
	a.Cores = map[string]func(kind string) any{chatpoint.Families.Name: c.Chat.Core, codehost.Families.Name: c.CodeHosts.Core,
		notify.Channels.Name: c.Notifications.Core}
	a.HostServices = c.Host.Services
	return c
}
