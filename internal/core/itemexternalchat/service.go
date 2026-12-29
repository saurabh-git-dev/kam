// Package itemexternalchat is what core answers the providers of external chats, such as Slack. It keeps the
// conversations linked to work items, and posts an item's changes into those with updates on: the provider only links
// them and delivers. It also passes a reaction made in kam on, and says whether one is connected. It has no routes: a
// provider answers for its own, through host.ItemExternalChat.
package itemexternalchat

import (
	"kam/internal/contracts/host"
	"kam/internal/core/app"
	"kam/internal/core/itemexternalchat/queries"

	"github.com/jackc/pgx/v5"
)

type Service struct {
	*app.App
	Queries *queries.Queries
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB)}
}

// For is host.ItemExternalChat for the provider of kind.
func (s Service) For(kind string) host.ItemExternalChat {
	return links{s, kind}
}

func (s Service) queries(tx pgx.Tx) *queries.Queries {
	if tx == nil {
		return s.Queries
	}
	return s.Queries.WithTx(tx)
}
