package externalconversations

import (
	"context"

	"kam/internal/contracts/points/externalconversation"
	"kam/internal/contracts/provider"
)

// Connected says whether a provider of an external conversation is connected to this kam, for the first steps of setup.
func (s Service) Connected(ctx context.Context) (bool, error) {
	for _, family := range externalconversation.Families.All() {
		p, _ := provider.Lookup(externalconversation.Families.Name, family.Kind)
		if connector, ok := p.(provider.Connector); ok {
			if yes, err := connector.Connected(ctx, s.App.Plug(p)); yes || err != nil {
				return yes, err
			}
		}
	}
	return false, nil
}

// DropUnconnected drops what waits for each provider that is not connected now, such as Slack while it is
// disconnected. The links keep their updates on, and nothing of that time is posted after it connects again.
func (s Service) DropUnconnected(ctx context.Context) error {
	for _, family := range externalconversation.Families.All() {
		p, _ := provider.Lookup(externalconversation.Families.Name, family.Kind)
		connector, ok := p.(provider.Connector)
		if !ok {
			continue
		}
		connected, err := connector.Connected(ctx, s.App.Plug(p))
		if err == nil && !connected {
			err = s.Queries.DropProviderPosts(ctx, family.Kind)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// CommentReacted passes a reaction made in kam on to every provider that listens (externalconversation.Reactor). One
// that fails is noted in its integration's errors; the reaction stays in kam.
func (s Service) CommentReacted(ctx context.Context, reaction externalconversation.Reaction) {
	for _, p := range provider.Registered() {
		if reactor, ok := p.(externalconversation.Reactor); ok {
			if err := reactor.Reacted(ctx, s.App.Plug(p), reaction); err != nil {
				s.SaveIntegrationError(ctx, p.Kind(), "passing on a reaction", err)
			}
		}
	}
}
