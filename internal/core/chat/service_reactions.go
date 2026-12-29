package chat

import (
	"context"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/provider"
)

// CommentReacted passes a reaction made in kam on to every provider that listens (chat.Reactor). One that fails is
// noted in its integration's errors; the reaction stays in kam.
func (s Service) CommentReacted(ctx context.Context, reaction chat.Reaction) {
	for _, p := range provider.Registered() {
		if reactor, ok := p.(chat.Reactor); ok {
			if err := reactor.Reacted(ctx, s.App.Plug(p), reaction); err != nil {
				s.NoteError(ctx, p.Kind(), "passing on a reaction", err)
			}
		}
	}
}
