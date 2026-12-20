// Package services builds the services of kam once, for the routes and the background work to share.
package services

import (
	"kam/internal/core/access"
	"kam/internal/core/accounts"
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/app"
	"kam/internal/core/backups"
	"kam/internal/core/board"
	"kam/internal/core/bots"
	"kam/internal/core/chat"
	"kam/internal/core/codehosts"
	"kam/internal/core/files"
	"kam/internal/core/imports"
	"kam/internal/core/inbox"
	"kam/internal/core/items"
	"kam/internal/core/notifications"
	"kam/internal/core/pilot"
	"kam/internal/core/webhooks"
)

// Core is the app and every service built on it.
type Core struct {
	*app.App
	Accounts      accounts.Service
	Backups       backups.Service
	Board         board.Service
	Bots          bots.Service
	Chat          chat.Service
	CodeHosts     codehosts.Service
	Files         files.Service
	Imports       imports.Service
	Items         items.Service
	Notifications notifications.Service
	Inbox         inbox.Service
	OAuth         oauth.Service
	Pilot         pilot.Service
	StepUp        access.StepUp
	Webhooks      webhooks.Service
}

// New builds the services. A service that needs another gets the one built here.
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
		Notifications: notifications.NewService(a),
		Inbox:         inbox.NewService(a),
		OAuth:         oauth.New(a),
		StepUp:        access.NewStepUp(a),
		Webhooks:      webhooks.NewService(a),
	}
	c.Pilot = pilot.NewService(a)
	c.Pilot.CodeHosts = c.CodeHosts
	c.Bots = bots.NewService(a, c.Pilot.Bot())
	c.Board.Bots = c.Bots
	c.Chat = chat.NewService(a)
	c.Chat.Files, c.Chat.Pilot = c.Files, c.Pilot
	c.Items.Sync = c.Chat
	return c
}
