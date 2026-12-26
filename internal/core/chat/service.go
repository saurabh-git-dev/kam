// Package chat is what core answers the providers of chat services: chat.Core, built on the services of
// items, files and Pilot AI, with the rights of the person checked in SQL as for the web app. It has no routes: the providers
// declare their own, and the router mounts them.
package chat

import (
	"kam/internal/core/app"
	"kam/internal/core/chat/queries"
	"kam/internal/core/files"
	"kam/internal/core/pilot"
	"kam/internal/core/reminders"
)

type Service struct {
	*app.App
	Queries *queries.Queries
	Files   files.Service
	Pilot   pilot.Service
	// Reminders are the person's own, for the provider's buttons; services.New hands the one service.
	Reminders *reminders.Service
}

func NewService(a *app.App) Service {
	own := reminders.NewService(a)
	return Service{App: a, Queries: queries.New(a.DB), Files: files.NewService(a), Pilot: pilot.NewService(a), Reminders: &own}
}
