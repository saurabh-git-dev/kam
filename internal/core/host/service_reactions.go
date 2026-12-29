package host

import (
	"context"

	"kam/internal/core/items"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// React keeps a reaction made in the service, which is not sent back to it.
func (c hostCore) React(ctx context.Context, tx pgx.Tx, person uuid.UUID, comment int64, emoji string, added bool) (bool, error) {
	if !items.ValidEmoji(emoji) {
		return false, nil
	}
	reacted, err := items.React(ctx, tx, items.Reaction{Actor: person, Comment: comment, Emoji: emoji, Added: added, Via: c.kind})
	return reacted.Changed, err
}
