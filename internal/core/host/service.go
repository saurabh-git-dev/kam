// Package host is what core answers the host services of contracts/host, handed to each provider that names them,
// built on the services of items, files and reminders, with the rights of the person checked in SQL as for the web
// app. It has no routes.
package host

import (
	"context"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/host"
	"kam/internal/core/app"
	"kam/internal/core/files"
	"kam/internal/core/host/queries"
	"kam/internal/core/reminders"

	"github.com/google/uuid"
)

type Service struct {
	*app.App
	Queries *queries.Queries
	Files   files.Service
	// Reminders are the person's own, for the provider's buttons; services.New hands the one service.
	Reminders *reminders.Service
}

func NewService(a *app.App) Service {
	own := reminders.NewService(a)
	return Service{App: a, Queries: queries.New(a.DB), Files: files.NewService(a), Reminders: &own}
}

// hostCore answers every host service for the provider of kind; Hosts hands each part alone.
type hostCore struct {
	s    Service
	kind string
}

var (
	_ host.People    = hostCore{}
	_ host.Items     = hostCore{}
	_ host.Edits     = hostCore{}
	_ host.Files     = hostCore{}
	_ host.Reminders = hostCore{}
	_ host.Brand     = hostCore{}
)

func (c hostCore) Can(ctx context.Context, person uuid.UUID, permission string) (bool, error) {
	return c.s.Shared().Can(ctx, shared.CanParams{PersonID: person, Permission: permission})
}
