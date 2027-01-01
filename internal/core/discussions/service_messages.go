package discussions

import (
	"context"
	"errors"
	"slices"

	"kam/internal/contracts/host"
	"kam/internal/core/discussions/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (l links) Synced(ctx context.Context, channel, thread string) (bool, error) {
	return l.s.queries(l.tx).IsSynced(ctx, queries.IsSyncedParams{Provider: l.kind, Channel: channel, Thread: thread})
}

func (l links) SaveMessages(ctx context.Context, channel string, messages []host.DiscussionMessage) error {
	id, err := l.s.queries(l.tx).GetProviderChannel(ctx, queries.GetProviderChannelParams{Provider: l.kind, Channel: channel})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if l.tx != nil {
		return l.s.saveMessages(ctx, l.tx, l.kind, id, messages, false)
	}
	return l.s.Tx(ctx, func(tx pgx.Tx) error { return l.s.saveMessages(ctx, tx, l.kind, id, messages, false) })
}

func (l links) DeleteMessage(ctx context.Context, channel, message string) error {
	return l.s.queries(l.tx).DeleteDiscussionMessage(ctx, queries.DeleteDiscussionMessageParams{Provider: l.kind, Channel: channel, Message: message})
}

// saveMessages stores messages of a channel of the provider of kind, with their authors and files, after taking
// secrets out of the text. A message without a key is left out. earlier says that an import brought them in, which
// has the files that kam does not have yet fetched.
func (s Service) saveMessages(ctx context.Context, tx pgx.Tx, kind string, channel uuid.UUID, messages []host.DiscussionMessage, earlier bool) error {
	q := s.Queries.WithTx(tx)
	save := queries.SaveDiscussionMessagesParams{ChannelID: channel}
	var authors []host.DiscussionPerson
	var latest []host.DiscussionMessage
	seen := map[string]bool{}
	// The latest of a message handed over twice is the one that counts.
	for _, message := range slices.Backward(messages) {
		if message.Key == "" || seen[message.Key] {
			continue
		}
		seen[message.Key] = true
		latest = append(latest, message)
		thread := message.Thread
		if thread == "" {
			thread = message.Key
		}
		if message.Author.Key != "" {
			authors = append(authors, message.Author)
		}
		save.Keys = append(save.Keys, message.Key)
		save.Threads = append(save.Threads, thread)
		save.AuthorWorkspaces = append(save.AuthorWorkspaces, message.Author.Workspace)
		save.AuthorKeys = append(save.AuthorKeys, message.Author.Key)
		save.Texts = append(save.Texts, support.ScrubSecrets(support.LeaveOutSecrets(message.Text)))
		save.SentAts = append(save.SentAts, pgtype.Timestamptz{Time: message.SentAt, Valid: true})
		save.EditedAts = append(save.EditedAts, pgtype.Timestamptz{Time: message.EditedAt, Valid: !message.EditedAt.IsZero()})
	}
	if len(save.Keys) == 0 {
		return nil
	}
	if err := upsertPeople(ctx, q, kind, authors); err != nil {
		return err
	}
	if err := q.SaveDiscussionMessages(ctx, save); err != nil {
		return err
	}
	return s.saveFiles(ctx, q, channel, latest, earlier)
}
