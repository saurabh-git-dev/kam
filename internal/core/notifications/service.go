// Package notifications is how people are told: their preferences, quiet hours, devices and delivery settings, and
// the delivery of alerts by web push and email. Its routes are in routes.go, their handlers in handlers_*.go, its
// rules in service*.go and its SQL in notifications.sql.
package notifications

import (
	"kam/internal/core/app"
	"kam/internal/core/inbox"
	"kam/internal/core/notifications/queries"
)

type Service struct {
	*app.App
	Queries *queries.Queries
	Inbox   inbox.Service
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB), Inbox: inbox.NewService(a)}
}
