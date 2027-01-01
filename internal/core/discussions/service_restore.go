package discussions

import (
	"context"
	"errors"
	"slices"

	"kam/internal/contracts/points/discussion"
	"kam/internal/core/discussions/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// An archived channel comes back with its sync off when an item is linked to it, or from the row of an item that is.
// Whoever may edit the item may do it, without the right to manage discussions: nothing new is kept.

// PlaceOfItem names a place of an item by the item's link to it, or by its subscription there.
type PlaceOfItem struct {
	LinkID, SubscriptionID int64
}

// RestorePlace brings back the archived channel of a place of an item, by someone who may edit the item
// (pgx.ErrNoRows otherwise), while the same workspace is connected and the provider reaches the channel. A channel
// itself must be one that the person can see there, as when it is linked, or it is ErrNoSuchPlace. The updates that
// are on there go on by themselves, and the cards there are brought up to date. A channel that is not archived stays as it is.
func (s Service) RestorePlace(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, place PlaceOfItem) error {
	channel, err := s.Queries.GetItemPlaceChannel(ctx, queries.GetItemPlaceChannelParams{Actor: person, ItemID: item, ProjectKey: key,
		LinkID: place.LinkID, SubscriptionID: place.SubscriptionID})
	if err != nil || !channel.Archived {
		return err
	}
	// The refusal leaves the channel's name out: the person may not be in it.
	now, driver, plug, err := s.reach(ctx, channel.Source, channel.Key, "")
	if err != nil {
		return err
	}
	if channel.Workspace != "" && now.Workspace != channel.Workspace {
		return support.Refusal("This channel is of another workspace than the one " + driver.Name + " is connected to now, so it stays archived.")
	}
	if channel.ThreadKey == "" {
		seen, err := s.providerPlaces(ctx, channel.Source, person)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(seen, func(one discussion.Channel) bool { return one.Key == channel.Key }) {
			return ErrNoSuchPlace
		}
	}
	if err := s.Tx(ctx, func(tx pgx.Tx) error { return restoreChannel(ctx, s.Queries.WithTx(tx), channel.ID, now) }); err != nil {
		return err
	}
	s.refreshMembers(ctx, driver, plug, channel.Source, channel.ID, channel.Key)
	return nil
}

// restoreNamed brings back the archived channel that a place of the provider names, for someone who may edit the
// item, and gives its ID: uuid.Nil when there is none to bring back.
func (s Service) restoreNamed(ctx context.Context, tx pgx.Tx, person, item uuid.UUID, kind string, channel discussion.Channel) (uuid.UUID, error) {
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
	if err := q.DeleteWaitingPosts(ctx, id); err != nil {
		return err
	}
	if err := mergeTwin(ctx, q, id); err != nil {
		return err
	}
	if err := q.SetChannelFacts(ctx, queries.SetChannelFactsParams{ChannelID: id, Name: now.Name, Workspace: now.Workspace}); err != nil {
		return err
	}
	return q.QueueChannelCards(ctx, id)
}
