// Package notifications is how people are told: their preferences, quiet hours, devices and delivery settings, and the
// delivery of alerts by web push and email.
package notifications

import (
	"kam/internal/core/app"
	"kam/internal/core/inbox"
	"kam/internal/core/notifications/channels"
	"kam/internal/core/notifications/queries"
)

type Service struct {
	*app.App
	Queries *queries.Queries
	Inbox   inbox.Service
}

func NewService(a *app.App) Service {
	channels.Register()
	return Service{App: a, Queries: queries.New(a.DB), Inbox: inbox.NewService(a)}
}
