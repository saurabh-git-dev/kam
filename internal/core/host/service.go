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
	"github.com/jackc/pgx/v5"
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
	return host.Services{People: people{c, nil}, Items: c, Files: c, Brand: c, ExternalConversations: s.ExternalConversation.For(kind),
		Bind: c.bind, RunInTx: c.runInTx}
}

// runInTx runs fn in a transaction of its own, as host.Services.InTx, whose changes of work items show as made in the
// provider's service.
func (c hostCore) runInTx(ctx context.Context, fn func(host.Tx) error) error {
	tx, err := c.s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	return finish(ctx, tx, func() error {
		if err := c.s.Queries.WithTx(tx).MarkProviderSource(ctx, c.kind); err != nil {
			return err
		}
		return fn(unit{c, tx})
	})
}

// unit is a unit of work of the provider of kind, in tx.
type unit struct {
	hostCore
	tx pgx.Tx
}

func (u unit) Tx() pgx.Tx {
	return u.tx
}

func (u unit) As(person uuid.UUID) host.PersonServicesInTx {
	a := actingCore{u.hostCore, person, u.tx}
	return host.PersonServicesInTx{People: a, Items: a, Edits: a, Files: a, Reminders: a,
		ExternalConversations: u.s.ExternalConversation.ActingInTx(u.kind, person, u.tx)}
}

func (u unit) People() host.People {
	return people{u.hostCore, u.tx}
}

func (u unit) ExternalConversations() host.ExternalConversationsInTx {
	return u.s.ExternalConversation.InTx(u.kind, u.tx)
}

// InTx runs fn in a savepoint of the unit.
func (u unit) InTx(ctx context.Context, fn func(host.Tx) error) error {
	tx, err := u.tx.Begin(ctx)
	if err != nil {
		return err
	}
	return finish(ctx, tx, func() error { return fn(unit{u.hostCore, tx}) })
}

// finish commits tx when work answers nil, and otherwise rolls it back, also when work panics, which then goes on.
func finish(ctx context.Context, tx pgx.Tx, work func() error) error {
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			panic(p)
		}
	}()
	if err := work(); err != nil {
		_ = tx.Rollback(context.WithoutCancel(ctx))
		return err
	}
	return tx.Commit(ctx)
}

// hostCore answers every host service for the provider of kind.
type hostCore struct {
	s    Service
	kind string
}

// bind gives the host services bound to person.
func (c hostCore) bind(person uuid.UUID) host.PersonServices {
	a := actingCore{c, person, nil}
	return host.PersonServices{People: a, Items: a, Reminders: a, ExternalConversations: c.s.ExternalConversation.ActingFor(c.kind, person)}
}

// actingCore answers the host services bound to one person for the provider of kind, in tx when it is a unit of
// work's, and otherwise as lookups on their own.
type actingCore struct {
	hostCore
	person uuid.UUID
	tx     pgx.Tx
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
