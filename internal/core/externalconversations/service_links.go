package externalconversations

import (
	"context"

	"kam/internal/contracts/host"
	"kam/internal/core/externalconversations/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// links answers host.ExternalConversations for the provider of kind, in tx when it is a unit of work's.
type links struct {
	s    Service
	kind string
	tx   pgx.Tx
}

var _ host.ExternalConversationsInWork = links{}

// actingLinks answers host.ActingExternalConversations for the provider of kind, as one person, whose rights are
// checked in SQL.
type actingLinks struct {
	links
	person uuid.UUID
}

var _ host.ActingExternalConversationsInWork = actingLinks{}

// acting is the person the links are bound to, or host.ErrNoActor when they are bound to nobody.
func (l actingLinks) acting() (uuid.UUID, error) {
	if l.person == uuid.Nil {
		return uuid.Nil, host.ErrNoActor
	}
	return l.person, nil
}

func (l actingLinks) Link(ctx context.Context, item uuid.UUID, place host.ConversationPlace, updates bool) (bool, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return false, nobody
	}
	linked, err := l.s.queries(l.tx).LinkExternalConversation(ctx, queries.LinkExternalConversationParams{ItemID: item, Actor: person, Provider: l.kind,
		Channel: place.Channel, Thread: place.Thread, Message: place.Message, Updates: updates})
	return linked > 0, err
}

func (l actingLinks) Unlink(ctx context.Context, item uuid.UUID, place host.ConversationPlace) (bool, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return false, nobody
	}
	removed, err := l.s.queries(l.tx).UnlinkExternalConversation(ctx, queries.UnlinkExternalConversationParams{ItemID: item, Actor: person, Provider: l.kind,
		Channel: place.Channel, Thread: place.Thread, Message: place.Message})
	return removed > 0, err
}

func (l actingLinks) LinkedItems(ctx context.Context, place host.ConversationPlace) ([]host.Found, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := l.s.queries(l.tx).ExternalConversationItems(ctx, queries.ExternalConversationItemsParams{Actor: person, Provider: l.kind,
		Channel: place.Channel, Thread: place.Thread, Message: place.Message})
	found := make([]host.Found, len(rows))
	for i, row := range rows {
		found[i] = host.Found{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number}
	}
	return found, err
}

func (l actingLinks) Links(ctx context.Context, key string, item uuid.UUID) ([]host.ConversationLink, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := l.s.queries(l.tx).ItemExternalConversationLinks(ctx, queries.ItemExternalConversationLinksParams{Actor: person, ItemID: item, ProjectKey: key, Provider: l.kind})
	found := make([]host.ConversationLink, len(rows))
	for i, row := range rows {
		found[i] = host.ConversationLink{ID: row.ID, ConversationPlace: host.ConversationPlace{Channel: row.Channel, Thread: row.Thread, Message: row.Message},
			LinkedAt: row.LinkedAt.Time, LinkedBy: row.LinkedBy, Updates: row.Updates, Shared: row.Shared}
	}
	return found, err
}

func (l actingLinks) WritableLink(ctx context.Context, key string, item uuid.UUID, link int64) (host.ConversationPlace, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return host.ConversationPlace{}, nobody
	}
	row, err := l.s.queries(l.tx).WritableExternalConversationLink(ctx, queries.WritableExternalConversationLinkParams{Actor: person, ItemID: item, ObjectID: link, ProjectKey: key, Provider: l.kind})
	return host.ConversationPlace{Channel: row.Channel, Thread: row.Thread, Message: row.Message}, err
}

func (l actingLinks) SetUpdates(ctx context.Context, key string, item uuid.UUID, link int64, on bool) error {
	person, nobody := l.acting()
	if nobody != nil {
		return nobody
	}
	changed, err := l.s.queries(l.tx).SetExternalConversationUpdates(ctx, queries.SetExternalConversationUpdatesParams{Actor: person, ItemID: item, ObjectID: link, ProjectKey: key,
		Provider: l.kind, Updates: on})
	if err == nil && changed == 0 {
		err = pgx.ErrNoRows
	}
	return err
}

func (l actingLinks) Share(ctx context.Context, key string, item uuid.UUID, link int64, comment int64) (bool, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return false, nobody
	}
	shared, err := l.s.queries(l.tx).ShareExternalConversationComment(ctx, queries.ShareExternalConversationCommentParams{Actor: person, ItemID: item, ObjectID: link, ProjectKey: key,
		Provider: l.kind, CommentID: comment})
	return shared > 0, err
}

func (l links) Count(ctx context.Context) (int64, error) {
	return l.s.queries(l.tx).CountExternalConversations(ctx, l.kind)
}

func (l links) Clear(ctx context.Context) error {
	return l.s.queries(l.tx).ClearExternalConversation(ctx, l.kind)
}
