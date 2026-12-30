package host

import (
	"context"

	"kam/internal/core/items"
)

// React keeps a reaction made in the service, which is not sent back to it.
func (c actingCore) React(ctx context.Context, comment int64, emoji string, added bool) (bool, error) {
	person, nobody := c.acting()
	if nobody != nil {
		return false, nobody
	}
	if !items.ValidEmoji(emoji) {
		return false, nil
	}
	reacted, err := items.React(ctx, c.tx, items.Reaction{Actor: person, Comment: comment, Emoji: emoji, Added: added, Via: c.kind})
	return reacted.Changed, err
}
