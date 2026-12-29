// Package chat is what core answers the providers of chat services: chat.Core, the rules that read a message and
// Pilot AI as a service, and the hooks of chat.Families. It has no routes: the providers declare their own, and the
// router mounts them.
package chat

import (
	"kam/internal/core/app"
	"kam/internal/core/chat/queries"
	"kam/internal/core/host"
	"kam/internal/core/pilot"
)

type Service struct {
	*app.App
	Queries *queries.Queries
	Pilot   pilot.Service
	Host    host.Service
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB), Pilot: pilot.NewService(a), Host: host.NewService(a)}
}
