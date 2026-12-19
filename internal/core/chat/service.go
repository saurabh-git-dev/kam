// Package chat is what core answers the providers of chat services, such as Slack: chat.Core, built on the services of
// items, files and Pilot, with the rights of the person checked in SQL as for the web app. It has no routes: the providers
// declare their own, and the router mounts them. Its rules are in service*.go and its SQL in chat.sql.
package chat

import (
	"kam/internal/core/app"
	"kam/internal/core/chat/queries"
	"kam/internal/core/files"
	"kam/internal/core/pilot"
)

type Service struct {
	*app.App
	Queries *queries.Queries
	Files   files.Service
	Pilot   pilot.Service
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB), Files: files.NewService(a), Pilot: pilot.NewService(a)}
}
