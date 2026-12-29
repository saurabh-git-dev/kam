package itemexternalchat

import (
	"context"

	"kam/internal/contracts/host"
	"kam/internal/core/itemexternalchat/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// links answers host.ItemExternalChat for the provider of kind. The rights are checked in SQL.
type links struct {
	s    Service
	kind string
}

var _ host.ItemExternalChat = links{}

func (l links) Link(ctx context.Context, tx pgx.Tx, person, item uuid.UUID, place host.ChatPlace, updates bool) (bool, error) {
	linked, err := l.s.queries(tx).LinkExternalChat(ctx, queries.LinkExternalChatParams{ItemID: item, Actor: person, Provider: l.kind,
		Channel: place.Channel, Thread: place.Thread, Message: place.Message, Updates: updates})
	return linked > 0, err
}

func (l links) Unlink(ctx context.Context, tx pgx.Tx, person, item uuid.UUID, place host.ChatPlace) (bool, error) {
	removed, err := l.s.queries(tx).UnlinkExternalChat(ctx, queries.UnlinkExternalChatParams{ItemID: item, Actor: person, Provider: l.kind,
		Channel: place.Channel, Thread: place.Thread, Message: place.Message})
	return removed > 0, err
}

func (l links) LinkedItems(ctx context.Context, tx pgx.Tx, person uuid.UUID, place host.ChatPlace) ([]host.Found, error) {
	rows, err := l.s.queries(tx).ExternalChatItems(ctx, queries.ExternalChatItemsParams{Actor: person, Provider: l.kind,
		Channel: place.Channel, Thread: place.Thread, Message: place.Message})
	found := make([]host.Found, len(rows))
	for i, row := range rows {
		found[i] = host.Found{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number}
	}
	return found, err
}

func (l links) Links(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) ([]host.ChatLink, error) {
	rows, err := l.s.Queries.ItemExternalChatLinks(ctx, queries.ItemExternalChatLinksParams{Actor: person, ItemID: item, ProjectKey: key, Provider: l.kind})
	found := make([]host.ChatLink, len(rows))
	for i, row := range rows {
		found[i] = host.ChatLink{ID: row.ID, ChatPlace: host.ChatPlace{Channel: row.Channel, Thread: row.Thread, Message: row.Message},
			LinkedAt: row.LinkedAt.Time, LinkedBy: row.LinkedBy, Updates: row.Updates, Shared: row.Shared}
	}
	return found, err
}

func (l links) WritableLink(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, link int64) (host.ChatPlace, error) {
	row, err := l.s.Queries.WritableExternalChatLink(ctx, queries.WritableExternalChatLinkParams{Actor: person, ItemID: item, ObjectID: link, ProjectKey: key, Provider: l.kind})
	return host.ChatPlace{Channel: row.Channel, Thread: row.Thread, Message: row.Message}, err
}

func (l links) SetUpdates(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, link int64, on bool) error {
	changed, err := l.s.Queries.SetExternalChatUpdates(ctx, queries.SetExternalChatUpdatesParams{Actor: person, ItemID: item, ObjectID: link, ProjectKey: key,
		Provider: l.kind, Updates: on})
	if err == nil && changed == 0 {
		err = pgx.ErrNoRows
	}
	return err
}

func (l links) Share(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, link int64, comment int64) (bool, error) {
	shared, err := l.s.Queries.ShareExternalChatComment(ctx, queries.ShareExternalChatCommentParams{Actor: person, ItemID: item, ObjectID: link, ProjectKey: key,
		Provider: l.kind, CommentID: comment})
	return shared > 0, err
}

func (l links) Clear(ctx context.Context, tx pgx.Tx) error {
	return l.s.queries(tx).ClearExternalChat(ctx, l.kind)
}
