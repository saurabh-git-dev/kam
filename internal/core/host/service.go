// Package host is what core answers the host services of contracts/host, handed to every provider, built on the
// services of items, files, reminders and external conversations, with the rights of the person checked in SQL as for
// the web app. It has no routes.
package host

import (
	"context"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/host"
	"kam/internal/core/app"
	"kam/internal/core/externalconversations"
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
	Reminders            *reminders.Service
	ExternalConversation externalconversations.Service
}

func NewService(a *app.App) Service {
	own := reminders.NewService(a)
	return Service{App: a, Queries: queries.New(a.DB), Files: files.NewService(a), Reminders: &own, ExternalConversation: externalconversations.NewService(a)}
}

// Services are the host services for the provider of kind.
func (s Service) Services(kind string) host.Services {
	c := hostCore{s, kind}
	return host.Services{People: c, Items: c, Edits: c, Files: c, Brand: c, ExternalConversations: s.ExternalConversation.For(kind),
		Bind: c.bind}
}

// hostCore answers every host service for the provider of kind.
type hostCore struct {
	s    Service
	kind string
}

// bind gives the host services bound to person.
func (c hostCore) bind(person uuid.UUID) host.Acting {
	a := actingCore{c, person}
	return host.Acting{People: a, Items: a, Edits: a, Files: a, Reminders: a, ExternalConversations: c.s.ExternalConversation.ActingFor(c.kind, person)}
}

// actingCore answers the host services bound to one person for the provider of kind.
type actingCore struct {
	hostCore
	person uuid.UUID
}

// acting is the person the services are bound to, or host.ErrNoActor when they are bound to nobody.
func (c actingCore) acting() (uuid.UUID, error) {
	if c.person == uuid.Nil {
		return uuid.Nil, host.ErrNoActor
	}
	return c.person, nil
}

func (c actingCore) Can(ctx context.Context, permission string) (bool, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return false, nobody
	}
	return c.s.Shared().Can(ctx, shared.CanParams{PersonID: person, Permission: permission})
}
