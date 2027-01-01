package discussions

import (
	"context"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/core/discussions/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// CancelUndone drops the waiting posts of undone changes, and the posts of the changes that undid them into the
// conversations that were not told of the first.
func CancelUndone(ctx context.Context, db queries.DBTX, undone, reverted []int64) error {
	return queries.New(db).DeleteUndonePosts(ctx, queries.DeleteUndonePostsParams{Undone: undone, Reverted: reverted})
}

// RemovePerson keeps the name of a person whose account is deleted on the provider accounts that were theirs, so the
// messages they wrote still say who wrote them.
func RemovePerson(ctx context.Context, db queries.DBTX, person uuid.UUID) error {
	return queries.New(db).UnsetAccountsOfPerson(ctx, person)
}

// What follows is how another area, such as Pilot, reads the stored messages: always for one person, and only in the
// channels that person is a member of.

// FoundMessage is a stored message with the channel it was written in.
type FoundMessage struct {
	ChannelID   uuid.UUID
	ChannelName string
	// Source is the kind of the channel's provider, and ChannelKey the provider's own name for the channel.
	Source, ChannelKey string
	Thread             string
	// Message has no Files here: FileNames are all another area reads of them.
	Message   Message
	FileNames []string
}

// Search is what to look for in the stored messages. Channel, Author, From and To are optional.
type Search struct {
	Words    string
	Channel  uuid.UUID
	Author   string
	From, To time.Time
}

// Search finds the messages with these words, in their text or the names of their files, in the channels the person may read, best first. Nothing found reads
// the same whether nothing matches or the person may not read where it is.
func (s Service) Search(ctx context.Context, person uuid.UUID, search Search) ([]FoundMessage, error) {
	connected, err := s.connected(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.Queries.SearchDiscussionMessages(ctx, queries.SearchDiscussionMessagesParams{Actor: person, Connected: connected, Words: search.Words,
		Author: search.Author, ChannelID: pgtype.UUID{Bytes: search.Channel, Valid: search.Channel != uuid.Nil}, SentFrom: optionalTime(search.From), SentTo: optionalTime(search.To)})
	found := make([]FoundMessage, len(rows))
	for i, row := range rows {
		found[i] = s.found(ctx, queries.ReadDiscussionMessagesRow(row))
	}
	return found, err
}

// MaxRead is how many messages one Read gives.
const MaxRead = 2000

// Reading is which messages of a channel to read: one thread, or those of a period. From and To are optional.
type Reading struct {
	Channel  uuid.UUID
	Thread   string
	From, To time.Time
}

// Read gives the messages of a channel the person may read, oldest first, and whether more than MaxRead fit. It
// gives none for a channel that does not exist, and the same for one the person is not a member of.
func (s Service) Read(ctx context.Context, person uuid.UUID, reading Reading) (messages []FoundMessage, more bool, err error) {
	connected, err := s.connected(ctx)
	if err != nil {
		return nil, false, err
	}
	rows, err := s.Queries.ReadDiscussionMessages(ctx, queries.ReadDiscussionMessagesParams{Actor: person, Connected: connected, ChannelID: reading.Channel,
		Thread: reading.Thread, SentFrom: optionalTime(reading.From), SentTo: optionalTime(reading.To), MaxRows: MaxRead + 1})
	if err != nil {
		return nil, false, err
	}
	if more = len(rows) > MaxRead; more {
		rows = rows[:MaxRead]
	}
	messages = make([]FoundMessage, len(rows))
	for i, row := range rows {
		messages[i] = s.found(ctx, row)
	}
	return messages, more, nil
}

// ReadableChannels are the channels the person reads as a member.
func (s Service) ReadableChannels(ctx context.Context, person uuid.UUID) ([]Channel, error) {
	all, err := s.Channels(ctx, person)
	readable := []Channel{}
	for _, channel := range all {
		if channel.Member {
			readable = append(readable, channel)
		}
	}
	return readable, err
}

func (s Service) found(ctx context.Context, row queries.ReadDiscussionMessagesRow) FoundMessage {
	return FoundMessage{ChannelID: row.ChannelID, ChannelName: row.ChannelName, Source: row.Source, ChannelKey: row.ChannelKey, Thread: row.ThreadKey, FileNames: row.FileNames,
		Message: Message{Key: row.Key, Text: row.Text, SentAt: row.SentAt.Time.UTC(), EditedAt: timeOf(row.EditedAt),
			Author: author(row.AuthorName, row.AuthorKind, pgtype.UUID{}),
			URL:    s.linker(row.Source)(ctx, host.DiscussionPlace{Channel: row.ChannelKey, Thread: row.ThreadKey, Message: row.Key})}}
}

func optionalTime(at time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: at, Valid: !at.IsZero()}
}
