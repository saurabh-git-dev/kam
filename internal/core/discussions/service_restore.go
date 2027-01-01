package discussions

import (
	"context"
	"errors"

	"kam/internal/contracts/points/discussion"
	"kam/internal/core/discussions/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Linking an item to an archived channel brings the channel back with its sync off. Whoever may edit the item may do
// it, without the right to manage discussions: nothing new is kept.

// restorePlace brings back the archived channel that a place of the provider names, for someone who may edit the
// item, and gives its ID: uuid.Nil when there is none to bring back.
func (s Service) restorePlace(ctx context.Context, tx pgx.Tx, person, item uuid.UUID, kind string, channel discussion.Channel) (uuid.UUID, error) {
	q := s.Queries.WithTx(tx)
	id, err := q.GetArchivedPlace(ctx, queries.GetArchivedPlaceParams{ItemID: item, Actor: person, Provider: kind, Workspace: channel.Workspace, Channel: channel.Key})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	if err != nil {
		return uuid.Nil, err
	}
	return id, restoreChannel(ctx, q, id, channel)
}

// restoreChannel brings an archived channel back with what its provider says of it now.
func restoreChannel(ctx context.Context, q *queries.Queries, id uuid.UUID, now discussion.Channel) error {
	if err := q.RestoreChannel(ctx, id); err != nil {
		return err
	}
	if err := mergeTwin(ctx, q, id); err != nil {
		return err
	}
	return q.SetChannelFacts(ctx, queries.SetChannelFactsParams{ChannelID: id, Name: now.Name, Workspace: now.Workspace})
}

// subscribeThread subscribes an item to the thread of one of its links. An archived channel comes back first, while
// the same workspace is connected and the provider reaches it. It is pgx.ErrNoRows when the person may not edit the
// item, or the link is not a thread of it.
func (s Service) subscribeThread(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, in NewSubscription) error {
	channel, err := s.Queries.GetLinkedChannel(ctx, queries.GetLinkedChannelParams{Actor: person, ItemID: item, LinkID: in.LinkID, ProjectKey: key})
	if err != nil {
		return err
	}
	thread := queries.SubscribeLinkedThreadParams{Actor: person, ItemID: item, LinkID: in.LinkID, ProjectKey: key, Comments: in.Comments}
	if !channel.Archived {
		return subscribeLinkedThread(ctx, s.Queries, thread)
	}
	// The refusal leaves the channel's name out: the person may not be in it.
	now, driver, plug, err := s.reach(ctx, channel.Source, channel.Key, "")
	if err != nil {
		return err
	}
	if channel.Workspace != "" && now.Workspace != channel.Workspace {
		return support.Refusal("This channel is of another workspace than the one " + driver.Name + " is connected to now, so it stays archived.")
	}
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if err := restoreChannel(ctx, q, channel.ID, now); err != nil {
			return err
		}
		return subscribeLinkedThread(ctx, q, thread)
	})
	if err == nil {
		s.refreshMembers(ctx, driver, plug, channel.Source, channel.ID, channel.Key)
	}
	return err
}

func subscribeLinkedThread(ctx context.Context, q *queries.Queries, thread queries.SubscribeLinkedThreadParams) error {
	row, err := q.SubscribeLinkedThread(ctx, thread)
	if err == nil && row.Found == 0 {
		err = pgx.ErrNoRows
	}
	return err
}
