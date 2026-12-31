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

// Reactions to comments. comment_reactions is who reacts with what now; the item's log keeps each reaction and each
// one taken back, and never loses one. A reaction wakes no watcher: only the comment's author hears of it, as their
// rules say. Taking it back tells nobody, and takes back what was not read yet.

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

// React adds the reaction or takes it off in tx, logs it, and tells the author or takes back the note not read yet. It is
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
	} else {
		changed, err = q.RemoveReaction(ctx, queries.RemoveReactionParams{CommentID: r.Comment, Actor: r.Actor, Emoji: r.Emoji})
	}
	if err == nil && changed > 0 {
		err = logReaction(ctx, tx, r)
	}
	if err != nil {
		return Reacted{}, err
	}
	made, err := q.ReactionsMadeHere(ctx, queries.ReactionsMadeHereParams{CommentID: r.Comment, Emoji: r.Emoji})
	return Reacted{Changed: changed > 0, MadeHere: made}, err
}

// logReaction adds the reaction, or its taking back, to the item's log. A reaction is queued for the comment's author;
// one taken back takes back what the author was not told of or has not read.
func logReaction(ctx context.Context, tx pgx.Tx, r Reaction) error {
	q := queries.New(tx)
	activity, err := q.LogReaction(ctx, queries.LogReactionParams{Actor: r.Actor, Added: r.Added, Emoji: r.Emoji, CommentID: r.Comment})
	if err != nil {
		return err
	}
	if !r.Added {
		earlier, err := q.ReactionTakenBack(ctx, queries.ReactionTakenBackParams{CommentID: r.Comment, Actor: r.Actor, Emoji: r.Emoji, Before: activity})
		if err != nil || earlier == 0 {
			return err
		}
		return notifications.TakeBackUnread(ctx, tx, earlier)
	}
	authors, err := q.ReactionAuthor(ctx, queries.ReactionAuthorParams{CommentID: r.Comment, Actor: r.Actor})
	if err != nil || len(authors) == 0 {
		return err
	}
	return notifications.QueueForPeople(ctx, tx, activity, authors)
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
