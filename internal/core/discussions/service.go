// Package discussions is what core keeps of the chat services outside kam, such as Slack: the channels of a provider
// that it knows of, what of them is linked to work items, and the subscriptions that post an item's changes in a
// channel or a thread, through the provider, with what kam posted kept as messages of the channel. It stores the
// messages and members of the channels and threads that are synced, as the provider hands them over, and reads them
// for the Discussions page and an item's linked threads: only a member of a channel reads it. It answers the
// providers through host.Discussions, and the web app for an item's subscriptions. It also passes a reaction made in
// kam on, and says whether a provider is connected.
package discussions

import (
	"context"
	"errors"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/provider"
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

// ErrNotFound is a channel, a link or a member that does not exist or that the person may not see: the two answer
// the same.
var ErrNotFound = errors.New("that does not exist")

// plugged is the driver of the provider of kind with its Plug, or false when no such provider is in this kam.
func (s Service) plugged(kind string) (discussion.Driver, *provider.Plug, bool) {
	driver, found := discussion.Lookup(kind)
	p, registered := provider.Lookup(discussion.Drivers.Name, kind)
	if !found || !registered {
		return discussion.Driver{}, nil, false
	}
	return driver, s.Plug(p), true
}

// connected are the kinds of the providers of discussions that are connected to this kam now. One that cannot say
// counts as connected.
func (s Service) connected(ctx context.Context) ([]string, error) {
	kinds := []string{}
	for _, driver := range discussion.Drivers.All() {
		yes, err := s.isConnected(ctx, driver.Kind)
		if err != nil {
			return nil, err
		}
		if yes {
			kinds = append(kinds, driver.Kind)
		}
	}
	return kinds, nil
}

func (s Service) isConnected(ctx context.Context, kind string) (bool, error) {
	p, registered := provider.Lookup(discussion.Drivers.Name, kind)
	if !registered {
		return false, nil
	}
	connector, ok := p.(provider.Connector)
	if !ok {
		return true, nil
	}
	return connector.Connected(ctx, s.Plug(p))
}
