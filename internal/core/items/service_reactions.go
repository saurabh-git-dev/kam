package items

import (
	"context"
	"regexp"
	"unicode"
	"unicode/utf8"

	"kam/internal/contracts/points/externalconversation"
	"kam/internal/core/items/queries"
	"kam/internal/core/notifications"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Reactions to comments. A reaction is not activity: it wakes no watcher. Only the comment's author hears of it, in
// the inbox, unless they turned that off.

var QuickReactions = []string{"👍", "👎", "😄", "🎉", "😕", "❤️", "🚀", "👀"}

// namedEmoji is an emoji that a chat service named and kam has no character for, such as :partyparrot:.
var namedEmoji = regexp.MustCompile(`^:[a-z0-9_+'-]{1,60}:$`)

func ValidEmoji(emoji string) bool {
	if namedEmoji.MatchString(emoji) {
		return true
	}
	if emoji == "" || len(emoji) > 64 || !utf8.ValidString(emoji) || utf8.RuneCountInString(emoji) > 16 {
		return false
	}
	pictured := false
	for _, r := range emoji {
		switch {
		case r == '#' || r == '*' || r >= '0' && r <= '9':
			// The start of a keycap, such as 1️⃣.
		case r < 0x80 || unicode.IsSpace(r) || unicode.IsControl(r):
			return false
		case r >= 0x2000:
			pictured = true
		}
	}
	return pictured
}

type Reaction struct {
	Actor uuid.UUID
	// Key and Item, when set, must be the comment's project and item, as in the web app's addresses.
	Key     string
	Item    uuid.UUID
	Comment int64
	Emoji   string
	Added   bool
	// Via is the chat service the reaction was made in, or "" for kam.
	Via string
}

// Reacted is what changed: whether anything did, and how many reactions with the emoji were made in kam since.
type Reacted struct {
	Changed  bool
	MadeHere int32
}

// React adds the reaction or takes it off in tx, and tells the author or takes back the note not read yet. It is
// pgx.ErrNoRows when the comment is not there or its item is hidden from the person.
func React(ctx context.Context, tx pgx.Tx, r Reaction) (Reacted, error) {
	q := queries.New(tx)
	target := queries.ReactionTargetParams{CommentID: r.Comment, Actor: r.Actor}
	if r.Key != "" {
		target.Key = &r.Key
	}
	if r.Item != uuid.Nil {
		target.ItemID = pgtype.UUID{Bytes: r.Item, Valid: true}
	}
	if _, err := q.ReactionTarget(ctx, target); err != nil {
		return Reacted{}, err
	}
	var changed int64
	var err error
	if r.Added {
		changed, err = q.AddReaction(ctx, queries.AddReactionParams{CommentID: r.Comment, Actor: r.Actor, Emoji: r.Emoji, Via: r.Via})
		if err == nil && changed > 0 {
			err = q.DeleteEarlierReactionEntry(ctx, queries.DeleteEarlierReactionEntryParams{CommentID: r.Comment, Actor: r.Actor})
		}
		if err == nil && changed > 0 {
			err = noteReaction(ctx, tx, r)
		}
	} else {
		changed, err = q.RemoveReaction(ctx, queries.RemoveReactionParams{CommentID: r.Comment, Actor: r.Actor, Emoji: r.Emoji})
		if err == nil && changed > 0 {
			_, err = q.DeleteReactionEntry(ctx, queries.DeleteReactionEntryParams{CommentID: r.Comment, Actor: r.Actor, Emoji: r.Emoji})
		}
	}
	if err != nil {
		return Reacted{}, err
	}
	made, err := q.ReactionsMadeHere(ctx, queries.ReactionsMadeHereParams{CommentID: r.Comment, Emoji: r.Emoji})
	return Reacted{Changed: changed > 0, MadeHere: made}, err
}

// noteReaction tells the author of the comment in their inbox.
func noteReaction(ctx context.Context, tx pgx.Tx, r Reaction) error {
	authors, err := queries.New(tx).ReactionAuthor(ctx, queries.ReactionAuthorParams{CommentID: r.Comment, Actor: r.Actor})
	for _, author := range authors {
		if err == nil {
			err = notifications.AddReactionNotice(ctx, tx, r.Comment, author, r.Actor, r.Emoji)
		}
	}
	return err
}

func CommentReactions(ctx context.Context, db queries.DBTX, actor uuid.UUID, key string, item uuid.UUID, comment int64) ([]queries.CommentReactionsRow, error) {
	arg := queries.CommentReactionsParams{Actor: actor, Key: key, ItemID: item}
	if comment != 0 {
		arg.CommentID = &comment
	}
	return queries.New(db).CommentReactions(ctx, arg)
}

type ReactionSync interface {
	CommentReacted(ctx context.Context, reaction externalconversation.Reaction)
}

// React changes a reaction made in kam, then tells the chat services. It is pgx.ErrNoRows when the person may not.
func (s Service) React(ctx context.Context, r Reaction) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	reacted, err := React(ctx, tx, r)
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil || !reacted.Changed || s.Sync == nil {
		return err
	}
	s.Sync.CommentReacted(ctx, externalconversation.Reaction{Comment: r.Comment, Emoji: r.Emoji, Added: r.Added, MadeHere: int(reacted.MadeHere)})
	return nil
}
