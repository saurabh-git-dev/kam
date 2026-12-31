package discussions

import (
	"context"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/core/discussions/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// FoundMessage is a message that a search found.
type FoundMessage struct {
	ChannelID   uuid.UUID
	ChannelName string
	Thread      string
	Message     Message
}

// Search is what to look for in the stored messages. Channel, Author, From and To are optional.
type Search struct {
	Words    string
	Channel  uuid.UUID
	Author   string
	From, To time.Time
}

// Search finds the messages with these words in the channels the person may read, best first. Nothing found reads
// the same whether nothing matches or the person may not read where it is.
func (s Service) Search(ctx context.Context, person uuid.UUID, search Search) ([]FoundMessage, error) {
	connected, err := s.connected(ctx)
	if err != nil {
		return nil, err
	}
	find := queries.SearchDiscussionMessagesParams{Actor: person, Connected: connected, Words: search.Words, Author: search.Author,
		ChannelID: pgtype.UUID{Bytes: search.Channel, Valid: search.Channel != uuid.Nil},
		SentFrom:  pgtype.Timestamptz{Time: search.From, Valid: !search.From.IsZero()}, SentTo: pgtype.Timestamptz{Time: search.To, Valid: !search.To.IsZero()}}
	rows, err := s.Queries.SearchDiscussionMessages(ctx, find)
	found := make([]FoundMessage, len(rows))
	for i, row := range rows {
		found[i] = FoundMessage{ChannelID: row.ChannelID, ChannelName: row.ChannelName, Thread: row.ThreadKey,
			Message: Message{Key: row.Key, Text: row.Text, SentAt: row.SentAt.Time.UTC(), EditedAt: timeOf(row.EditedAt),
				Author: author(row.AuthorName, row.AuthorKind, pgtype.UUID{}),
				URL:    s.linker(row.Source)(ctx, host.DiscussionPlace{Channel: row.ChannelKey, Thread: row.ThreadKey, Message: row.Key})}}
	}
	return found, err
}
