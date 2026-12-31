// Package discussions is what core keeps of the chat services outside kam, such as Slack: the channels of a provider
// that it knows of, what of them is linked to work items, and the subscriptions that post an item's changes in a
// channel or a thread, through the provider, with what kam posted kept as messages of the channel. It answers the
// providers through host.Discussions, and the web app for an item's subscriptions. It also passes a reaction made in
// kam on, and says whether a provider is connected.
package discussions

import (
	"errors"

	"kam/internal/contracts/host"
	"kam/internal/core/app"
	"kam/internal/core/discussions/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ErrNotBuilt answers a call of the contract that core does not serve yet.
var ErrNotBuilt = errors.New("this part of discussions is not built yet")

type Service struct {
	*app.App
	Queries *queries.Queries
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB)}
}

// For is host.Discussions for the provider of kind.
func (s Service) For(kind string) host.Discussions {
	return links{s, kind, nil}
}

// InTx is host.DiscussionsInTx for the provider of kind, in tx, a unit of work's; with a nil tx each
// call runs on its own.
func (s Service) InTx(kind string, tx pgx.Tx) host.DiscussionsInTx {
	return links{s, kind, tx}
}

// ActingFor is host.ActingDiscussions for the provider of kind, bound to person.
func (s Service) ActingFor(kind string, person uuid.UUID) host.ActingDiscussions {
	return actingLinks{links{s, kind, nil}, person}
}

// ActingInTx is host.ActingDiscussionsInTx for the provider of kind, bound to person, in tx, a unit of
// work's; with a nil tx each call runs on its own.
func (s Service) ActingInTx(kind string, person uuid.UUID, tx pgx.Tx) host.ActingDiscussionsInTx {
	return actingLinks{links{s, kind, tx}, person}
}

func (s Service) queries(tx pgx.Tx) *queries.Queries {
	if tx == nil {
		return s.Queries
	}
	return s.Queries.WithTx(tx)
}
