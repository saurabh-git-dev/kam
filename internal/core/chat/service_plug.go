package chat

import (
	"context"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/provider"
	"kam/internal/core/chat/queries"

	"github.com/jackc/pgx/v5"
)

// Plug is what this kam hands the chat provider of kind, with chat.Core.
func (s Service) Plug(kind string) *provider.Plug {
	return s.PlugOn(chat.Families.Name, kind, s.Core(kind))
}

// Core is what chat.Core answers the provider of kind.
func (s Service) Core(kind string) any { return chatCore{s, kind} }

// Connected says whether a provider on the chat point is connected to this kam, for the first steps of setup.
func (s Service) Connected(ctx context.Context) (bool, error) {
	for _, family := range chat.Families.All() {
		p, _ := provider.Lookup(chat.Families.Name, family.Kind)
		if connector, ok := p.(provider.Connector); ok {
			if yes, err := connector.Connected(ctx, s.Plug(family.Kind)); yes || err != nil {
				return yes, err
			}
		}
	}
	return false, nil
}

var _ chat.Core = chatCore{}

type chatCore struct {
	s    Service
	kind string
}

func (c chatCore) queries(tx pgx.Tx) *queries.Queries {
	if tx == nil {
		return c.s.Queries
	}
	return c.s.Queries.WithTx(tx)
}
