package chat

import (
	"context"

	"kam/internal/contracts/chat"
)

// CommentReacted passes a reaction made in kam on to every chat service that keeps messages of the comment. A
// service that fails is noted in its integration's errors; the reaction stays in kam.
func (s Service) CommentReacted(ctx context.Context, reaction chat.Reaction) {
	for _, family := range chat.Families.All() {
		if reacted := family.Impl.Reacted; reacted != nil {
			if err := reacted(s.Plug(family.Kind))(ctx, reaction); err != nil {
				s.NoteError(ctx, family.Kind, "passing on a reaction", err)
			}
		}
	}
}
