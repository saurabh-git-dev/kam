package core

import (
	"kam/internal/contracts/chat"
	"kam/internal/contracts/codehost"
	"kam/internal/contracts/provider"
	"kam/internal/core/accounts"
	"kam/internal/core/apps"
	"kam/internal/core/backups"
	"kam/internal/core/base"
	"kam/internal/core/board"
	"kam/internal/core/bots"
	"kam/internal/core/calendar"
	"kam/internal/core/codehosts"
	"kam/internal/core/imports"
	"kam/internal/core/inbox"
	"kam/internal/core/items"
	"kam/internal/core/mcp"
	"kam/internal/core/middleware"
	"kam/internal/core/notifications"
	"kam/internal/core/people"
	"kam/internal/core/pilot"
	"kam/internal/core/projects"
	"kam/internal/core/services"
	"kam/internal/core/settings"
	"kam/internal/core/webhooks"
	"kam/internal/core/wiki"
)

type controllers struct {
	Accounts      accounts.Handlers
	Apps          apps.Handlers
	Calendar      calendar.Handlers
	Board         board.Handlers
	Bots          bots.Handlers
	CodeHosts     codehosts.Handlers
	Inbox         inbox.Handlers
	Notifications notifications.Handlers
	Items         items.Handlers
	MCP           mcp.Handlers
	Middleware    middleware.Middleware
	Pilot         pilot.Handlers
	Projects      projects.Handlers
	Imports       imports.Handlers
	Settings      settings.Handlers
	People        people.Handlers
	Backups       backups.Handlers
	Webhooks      webhooks.Handlers
	Wiki          wiki.Handlers
	// plugs are what this kam hands a provider, by its point: the Plug of the point's service, with the core that the
	// point asks for.
	plugs map[string]func(kind string) *provider.Plug
}

func newControllers(c *services.Core) controllers {
	b := base.New(c.App, c.Files, c.StepUp)
	return controllers{
		Accounts:      accounts.NewHandlers(b, c.Accounts, c.OAuth),
		Apps:          apps.NewHandlers(b, c.OAuth),
		Calendar:      calendar.NewHandlers(b),
		Board:         board.NewHandlers(b, c.Board),
		Bots:          bots.NewHandlers(b, c.Bots),
		CodeHosts:     codehosts.NewHandlers(b, c.CodeHosts),
		Imports:       imports.NewHandlers(b, c.Imports),
		Inbox:         inbox.NewHandlers(b),
		Notifications: notifications.NewHandlers(b, c.Notifications, c.Chat),
		Items:         items.NewHandlers(b, c.Files, c.Items, c.Bots),
		MCP:           mcp.NewHandlers(b, c.Pilot, c.Items),
		Middleware:    middleware.New(c.App),
		Pilot:         pilot.NewHandlers(b, c.Pilot),
		Projects:      projects.NewHandlers(b, c.Bots),
		Settings:      settings.NewHandlers(b, c.Accounts),
		People:        people.NewHandlers(b, c.Accounts, c.Chat),
		Backups:       backups.NewHandlers(b, c.Backups),
		Webhooks:      webhooks.NewHandlers(b, c.Webhooks),
		Wiki:          wiki.NewHandlers(b),
		plugs:         map[string]func(string) *provider.Plug{chat.Families.Name: c.Chat.Plug, codehost.Families.Name: c.CodeHosts.Plug},
	}
}
