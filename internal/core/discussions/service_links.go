package discussions

import (
	"context"

	"kam/internal/contracts/host"
	"kam/internal/core/discussions/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// links answers host.Discussions for the provider of kind, in tx when it is a unit of work's.
type links struct {
	s    Service
	kind string
	tx   pgx.Tx
}

var _ host.DiscussionsInTx = links{}

// actingLinks answers host.ActingDiscussions for the provider of kind, as one person, whose rights are
// checked in SQL.
type actingLinks struct {
	links
	person uuid.UUID
}

var _ host.ActingDiscussionsInTx = actingLinks{}

// acting is the person the links are bound to, or host.ErrNoActor when they are bound to nobody.
func (l actingLinks) acting() (uuid.UUID, error) {
	if l.person == uuid.Nil {
		return uuid.Nil, host.ErrNoActor
	}
	return l.person, nil
}

func (l actingLinks) Link(ctx context.Context, item uuid.UUID, place host.DiscussionPlace, updates bool) (bool, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return false, nobody
	}
	linked, err := l.s.queries(l.tx).LinkDiscussion(ctx, queries.LinkDiscussionParams{ItemID: item, Actor: person, Provider: l.kind,
		Channel: place.Channel, Thread: place.Thread, Message: place.Message, Updates: updates})
	return linked > 0, err
}

func (l actingLinks) Unlink(ctx context.Context, item uuid.UUID, place host.DiscussionPlace) (bool, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return false, nobody
	}
	removed, err := l.s.queries(l.tx).UnlinkDiscussion(ctx, queries.UnlinkDiscussionParams{ItemID: item, Actor: person, Provider: l.kind,
		Channel: place.Channel, Thread: place.Thread, Message: place.Message})
	return removed > 0, err
}

func (l actingLinks) LinkedItems(ctx context.Context, place host.DiscussionPlace) ([]host.Found, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := l.s.queries(l.tx).ListLinkedItems(ctx, queries.ListLinkedItemsParams{Actor: person, Provider: l.kind,
		Channel: place.Channel, Thread: place.Thread, Message: place.Message})
	found := make([]host.Found, len(rows))
	for i, row := range rows {
		found[i] = host.Found{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number}
	}
	return found, err
}

func (l actingLinks) Links(ctx context.Context, key string, item uuid.UUID) ([]host.DiscussionLink, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := l.s.queries(l.tx).ListItemDiscussionLinks(ctx, queries.ListItemDiscussionLinksParams{Actor: person, ItemID: item, ProjectKey: key, Provider: l.kind})
	found := make([]host.DiscussionLink, len(rows))
	for i, row := range rows {
		found[i] = host.DiscussionLink{ID: row.ID, DiscussionPlace: host.DiscussionPlace{Channel: row.Channel, Thread: row.ThreadKey, Message: row.MessageKey},
			LinkedAt: row.LinkedAt.Time, LinkedBy: row.LinkedBy, Updates: row.Updates, Shared: row.Shared}
	}
	return found, err
}

func (l actingLinks) WritableLink(ctx context.Context, key string, item uuid.UUID, link int64) (host.DiscussionPlace, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return host.DiscussionPlace{}, nobody
	}
	row, err := l.s.queries(l.tx).GetWritableDiscussionLink(ctx, queries.GetWritableDiscussionLinkParams{Actor: person, ItemID: item, LinkID: link, ProjectKey: key, Provider: l.kind})
	return host.DiscussionPlace{Channel: row.Channel, Thread: row.ThreadKey, Message: row.MessageKey}, err
}

func (l actingLinks) SetUpdates(ctx context.Context, key string, item uuid.UUID, link int64, on bool) error {
	person, nobody := l.acting()
	if nobody != nil {
		return nobody
	}
	q := l.s.queries(l.tx)
	var changed int64
	var err error
	if on {
		changed, err = q.SubscribeLinkedThread(ctx, queries.SubscribeLinkedThreadParams{Actor: person, ItemID: item, LinkID: link, ProjectKey: key, Provider: l.kind})
	} else {
		changed, err = q.UnsubscribeLinkedThread(ctx, queries.UnsubscribeLinkedThreadParams{Actor: person, ItemID: item, LinkID: link, ProjectKey: key, Provider: l.kind})
	}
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
	shared, err := l.s.queries(l.tx).ShareDiscussionComment(ctx, queries.ShareDiscussionCommentParams{Actor: person, ItemID: item, LinkID: link, ProjectKey: key,
		Provider: l.kind, CommentID: comment})
	return shared > 0, err
}

func (l links) Count(ctx context.Context) (int64, error) {
	return l.s.queries(l.tx).CountLinkedDiscussions(ctx, l.kind)
}

func (l links) Clear(ctx context.Context) error {
	return l.s.queries(l.tx).DeleteProviderChannels(ctx, l.kind)
}

func (l links) Archive(context.Context) error { return ErrNotBuilt }
