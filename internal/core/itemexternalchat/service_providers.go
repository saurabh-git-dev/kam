package itemexternalchat

import (
	"context"

	"kam/internal/contracts/externalchat"
	"kam/internal/contracts/provider"
)

// Connected says whether a provider of an external chat is connected to this kam, for the first steps of setup.
func (s Service) Connected(ctx context.Context) (bool, error) {
	for _, family := range externalchat.Families.All() {
		p, _ := provider.Lookup(externalchat.Families.Name, family.Kind)
		if connector, ok := p.(provider.Connector); ok {
			if yes, err := connector.Connected(ctx, s.App.Plug(p)); yes || err != nil {
				return yes, err
			}
		}
	}
	return false, nil
}

// CommentReacted passes a reaction made in kam on to every provider that listens (externalchat.Reactor). One that
// fails is noted in its integration's errors; the reaction stays in kam.
func (s Service) CommentReacted(ctx context.Context, reaction externalchat.Reaction) {
	for _, p := range provider.Registered() {
		if reactor, ok := p.(externalchat.Reactor); ok {
			if err := reactor.Reacted(ctx, s.App.Plug(p), reaction); err != nil {
				s.NoteError(ctx, p.Kind(), "passing on a reaction", err)
			}
		}
	}
}
