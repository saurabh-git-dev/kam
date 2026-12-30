// Package externalconversations is what core answers the providers of external conversations, such as Slack. It keeps
// the conversations linked to work items, and posts an item's changes into those with updates on: the provider only
// links them and delivers. It also passes a reaction made in kam on, and says whether one is connected. It has no
// routes: a provider answers for its own, through host.ExternalConversations.
package externalconversations

import (
	"kam/internal/contracts/host"
	"kam/internal/core/app"
	"kam/internal/core/externalconversations/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Service struct {
	*app.App
	Queries *queries.Queries
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB)}
}

// For is host.ExternalConversations for the provider of kind.
func (s Service) For(kind string) host.ExternalConversations {
	return links{s, kind}
}

// ActingFor is host.ActingExternalConversations for the provider of kind, bound to person.
func (s Service) ActingFor(kind string, person uuid.UUID) host.ActingExternalConversations {
	return actingLinks{links{s, kind}, person}
}

func (s Service) queries(tx pgx.Tx) *queries.Queries {
	if tx == nil {
		return s.Queries
	}
	return s.Queries.WithTx(tx)
}
