// Package chat is what core answers the providers of chat services: the hooks of chat.Families and whether one is
// connected. It has no routes: the providers declare their own, and the router mounts them.
package chat

import (
	"kam/internal/core/app"
)

type Service struct {
	*app.App
}

func NewService(a *app.App) Service {
	return Service{App: a}
}
