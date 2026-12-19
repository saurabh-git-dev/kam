package chat

import (
	"context"

	"kam/internal/contracts/chat"
	"kam/internal/core/items"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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

// React keeps a reaction made in the service, which is not sent back to it.
func (c chatCore) React(ctx context.Context, tx pgx.Tx, person uuid.UUID, comment int64, emoji string, added bool) (bool, error) {
	if !items.ValidEmoji(emoji) {
		return false, nil
	}
	reacted, err := items.React(ctx, tx, items.Reaction{Actor: person, Comment: comment, Emoji: emoji, Added: added, Via: c.kind})
	return reacted.Changed, err
}
