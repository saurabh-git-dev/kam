package chat

import (
	"context"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/provider"
)

// Plug is what this kam hands the chat provider of kind. The chat point has no core of its own.
func (s Service) Plug(kind string) *provider.Plug {
	return s.PlugOn(chat.Families.Name, kind, nil)
}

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
