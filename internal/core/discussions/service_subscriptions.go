package discussions

import (
	"context"
	"errors"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/provider"
	"kam/internal/core/discussions/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ErrNoSuchPlace answers a subscription to a channel that the provider cannot post in or the person cannot see.
var ErrNoSuchPlace = errors.New("that channel is not among those you can choose")

// Subscription is a place where the changes of a work item are posted, as one person may see it.
type Subscription struct {
	ID     int64
	Source string
	// Channel is the channel's name, and empty for someone who is not a member of it.
	Channel string
	Member  bool
	// ChannelID is the channel for a member of it, and URL the address of the item's card or of the thread at the
	// provider, when the provider gives one.
	ChannelID uuid.UUID
	URL       string
	Thread    bool
	// LinkID is the item's link to the thread, or 0.
	LinkID       int64
	Comments     bool
	SubscribedBy string
	SubscribedAt time.Time
	// Paused says that who subscribed the item may no longer edit it, so nothing is posted.
	Paused bool
	// StoppedAt is when the provider could no longer post there, or zero.
	StoppedAt time.Time
	// Connected says whether the place's provider is connected now.
	Connected bool
}

// ItemRights says whether the person may edit an item of the project. It is pgx.ErrNoRows when they may not read it.
func (s Service) ItemRights(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) (canEdit bool, err error) {
	return s.Queries.GetItemRights(ctx, queries.GetItemRightsParams{Actor: person, ItemID: item, ProjectKey: key})
}

// editable is pgx.ErrNoRows unless the person may edit the item.
func (s Service) editable(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) error {
	canEdit, err := s.ItemRights(ctx, person, key, item)
	if err == nil && !canEdit {
		err = pgx.ErrNoRows
	}
	return err
}

// ListSubscriptions are the places where an item's changes are posted, and whether any provider is connected to add
// one. It is pgx.ErrNoRows when the person may not read the item.
func (s Service) ListSubscriptions(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) ([]Subscription, bool, error) {
	if _, err := s.ItemRights(ctx, person, key, item); err != nil {
		return nil, false, err
	}
	connected, err := s.connectedKinds(ctx)
	if err != nil {
		return nil, false, err
	}
	rows, err := s.Queries.ListItemSubscriptions(ctx, queries.ListItemSubscriptionsParams{Actor: person, ItemID: item, ProjectKey: key})
	if err != nil {
		return nil, false, err
	}
	channels := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		channels[i] = row.ChannelID
	}
	member, err := s.readable(ctx, person, channels)
	if err != nil {
		return nil, false, err
	}
	listed := make([]Subscription, len(rows))
	for i, row := range rows {
		listed[i] = Subscription{ID: row.ID, Source: row.Source, Thread: row.ThreadKey != "", LinkID: row.LinkID,
			Comments: row.Comments, SubscribedBy: row.SubscribedBy, SubscribedAt: row.CreatedAt.Time, Paused: row.Paused, StoppedAt: row.StoppedAt.Time,
			Connected: connected[row.Source]}
		if !member[row.ChannelID] {
			continue
		}
		listed[i].Member, listed[i].Channel, listed[i].ChannelID = true, row.Channel, row.ChannelID
		if place := (host.DiscussionPlace{Channel: row.ChannelKey, Thread: row.ThreadKey, Message: row.CardKey}); place.Thread != "" || place.Message != "" {
			listed[i].URL = s.linker(row.Source)(ctx, place)
		}
	}
	return listed, len(connected) > 0, nil
}

// connectedKinds are the kinds of the providers that are connected now.
func (s Service) connectedKinds(ctx context.Context) (map[string]bool, error) {
	connected := map[string]bool{}
	for _, driver := range discussion.Drivers.All() {
		p, _ := provider.Lookup(discussion.Drivers.Name, driver.Kind)
		connector, ok := p.(provider.Connector)
		if !ok {
			continue
		}
		yes, err := connector.Connected(ctx, s.App.Plug(p))
		if err != nil {
			return nil, err
		}
		if yes {
			connected[driver.Kind] = true
		}
	}
	return connected, nil
}

// PlaceChannel is a channel that an item can be subscribed to.
type PlaceChannel struct {
	Source string
	discussion.Channel
}

// PlaceThread is a linked thread of an item that its changes are not posted in.
type PlaceThread struct {
	LinkID int64
	Source string
	// Channel is the channel's name, and empty for someone who is not a member of it.
	Channel string
	Member  bool
}

// ListPlaces are the places an item can be subscribed to by someone who may edit it: the channels each provider can
// post in and the person can see, without those the item is subscribed to, and the item's linked threads without
// updates. It is pgx.ErrNoRows when the person may not edit the item. A provider that fails is noted in its
// integration's errors, and its channels are left out.
func (s Service) ListPlaces(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) ([]PlaceChannel, []PlaceThread, error) {
	if err := s.editable(ctx, person, key, item); err != nil {
		return nil, nil, err
	}
	subscribed, err := s.Queries.ListSubscribedChannels(ctx, item)
	if err != nil {
		return nil, nil, err
	}
	taken := map[[2]string]bool{}
	for _, one := range subscribed {
		taken[[2]string{one.Source, one.Key}] = true
	}
	var channels []PlaceChannel
	for _, driver := range discussion.Drivers.All() {
		found, err := s.providerPlaces(ctx, driver.Kind, person)
		s.SaveIntegrationError(ctx, driver.Kind, "Listing the channels to post in", err)
		for _, channel := range found {
			if !taken[[2]string{driver.Kind, channel.Key}] {
				channels = append(channels, PlaceChannel{Source: driver.Kind, Channel: channel})
			}
		}
	}
	rows, err := s.Queries.ListUnsubscribedThreads(ctx, item)
	if err != nil {
		return nil, nil, err
	}
	linked := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		linked[i] = row.ChannelID
	}
	member, err := s.readable(ctx, person, linked)
	threads := make([]PlaceThread, len(rows))
	for i, row := range rows {
		threads[i] = PlaceThread{LinkID: row.ID, Source: row.Source}
		if member[row.ChannelID] {
			threads[i].Member, threads[i].Channel = true, row.Channel
		}
	}
	return channels, threads, err
}

// providerPlaces are the channels that the provider of kind can post in and the person can see.
func (s Service) providerPlaces(ctx context.Context, kind string, person uuid.UUID) ([]discussion.Channel, error) {
	driver, found := discussion.Lookup(kind)
	p, plugged := provider.Lookup(discussion.Drivers.Name, kind)
	if !found || !plugged || driver.Places == nil {
		return nil, nil
	}
	return driver.Places(s.Plug(p))(ctx, person)
}

// NewSubscription names where to post an item's changes: a channel of a provider, or the thread of one of the item's
// links.
type NewSubscription struct {
	Source, Channel string
	LinkID          int64
	Comments        bool
}

// AddSubscription has an item's changes posted in a place, as the person, who must be able to edit the item
// (pgx.ErrNoRows otherwise). A channel must be one of ListPlaces, or it is ErrNoSuchPlace. An archived channel comes
// back with its sync off; what any other channel keeps does not change.
func (s Service) AddSubscription(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, in NewSubscription) error {
	if err := s.editable(ctx, person, key, item); err != nil {
		return err
	}
	if in.LinkID != 0 {
		row, err := s.Queries.SubscribeLinkedThread(ctx, queries.SubscribeLinkedThreadParams{Actor: person, ItemID: item, LinkID: in.LinkID, ProjectKey: key, Comments: in.Comments})
		if err == nil && row.Found == 0 {
			err = pgx.ErrNoRows
		}
		return err
	}
	places, err := s.providerPlaces(ctx, in.Source, person)
	if err != nil {
		return err
	}
	for _, channel := range places {
		if channel.Key == in.Channel {
			_, restored, err := s.subscribe(ctx, nil, person, item, in.Source, channel, "", in.Comments)
			if driver, plug, ok := s.plugged(in.Source); ok && err == nil && restored != uuid.Nil {
				s.refreshMembers(ctx, driver, plug, in.Source, restored, channel.Key)
			}
			return err
		}
	}
	return ErrNoSuchPlace
}

// subscribe subscribes an item to a channel of a provider, or to a thread of it, in tx when there is one, and says
// whether it was not subscribed there before. restored is the channel when it was archived and came back, else
// uuid.Nil. It is pgx.ErrNoRows when the person may not edit the item.
func (s Service) subscribe(ctx context.Context, tx pgx.Tx, person, item uuid.UUID, kind string, channel discussion.Channel, thread string, comments bool) (added bool, restored uuid.UUID, err error) {
	if tx == nil {
		err = s.Tx(ctx, func(tx pgx.Tx) error {
			added, restored, err = s.subscribe(ctx, tx, person, item, kind, channel, thread, comments)
			return err
		})
		return added, restored, err
	}
	if thread == "" {
		if restored, err = s.restoreNamed(ctx, tx, person, item, kind, channel); err != nil {
			return false, uuid.Nil, err
		}
	}
	row, err := s.queries(tx).SubscribeItem(ctx, queries.SubscribeItemParams{ItemID: item, Actor: person, Provider: kind, Channel: channel.Key,
		Workspace: channel.Workspace, Name: channel.Name, Thread: thread, Comments: comments})
	switch {
	case err == nil && row.Allowed == 0:
		err = pgx.ErrNoRows
	case err == nil && row.Archived:
		err = support.Refusal("This channel is archived in " + product.Name + ", so nothing is posted there. Turn its sync on in Discussions to bring it back.")
	}
	return row.Added > 0, restored, err
}

// connectedWorkspace is the workspace that the provider of kind is connected to, or empty when it does not say.
func (s Service) connectedWorkspace(ctx context.Context, kind string) (string, error) {
	driver, plug, ok := s.plugged(kind)
	if !ok || driver.Self == nil {
		return "", nil
	}
	self, err := driver.Self(plug)(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return self.Workspace, err
}

// RemoveSubscription ends a subscription of an item that the person may edit (pgx.ErrNoRows otherwise), and has the
// provider say so in the place, unless it can no longer post there. A notice that fails is noted in the
// integration's errors; the subscription is gone all the same.
func (s Service) RemoveSubscription(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, id int64) error {
	removed, err := s.Queries.DeleteItemSubscription(ctx, queries.DeleteItemSubscriptionParams{ID: id, ItemID: item, ProjectKey: key, Actor: person})
	if err != nil || removed.Stopped {
		return err
	}
	driver, found := discussion.Lookup(removed.Source)
	p, plugged := provider.Lookup(discussion.Drivers.Name, removed.Source)
	if !found || !plugged || driver.Announce == nil {
		return nil
	}
	// The notice goes under the item's card, or into the thread.
	place := host.DiscussionPlace{Channel: removed.Channel, Thread: removed.ThreadKey}
	if place.Thread == "" {
		place.Thread = removed.CardKey
	}
	err = driver.Announce(s.Plug(p))(ctx, place, discussion.Notice{About: discussion.NoticeSubscription, ActorName: removed.ActorName,
		ProjectKey: removed.ProjectKey, Number: removed.Number, Title: removed.Title})
	s.SaveIntegrationError(ctx, removed.Source, "Saying that an item's updates stopped", err)
	return nil
}

// SetComments says whether new comments are posted for a subscription of an item that the person may edit
// (pgx.ErrNoRows otherwise). Nothing is posted about it.
func (s Service) SetComments(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, id int64, comments bool) error {
	changed, err := s.Queries.SetSubscriptionComments(ctx, queries.SetSubscriptionCommentsParams{ID: id, ItemID: item, ProjectKey: key, Actor: person, Comments: comments})
	if err == nil && changed == 0 {
		err = pgx.ErrNoRows
	}
	return err
}

// TakeOver has the changes of a subscription posted as the person from now on, who must be able to edit the item
// (pgx.ErrNoRows otherwise). The item's card stays.
func (s Service) TakeOver(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, id int64) error {
	taken, err := s.Queries.TakeOverSubscription(ctx, queries.TakeOverSubscriptionParams{ID: id, ItemID: item, ProjectKey: key, Actor: person})
	if err == nil && taken == 0 {
		err = pgx.ErrNoRows
	}
	return err
}

func (l actingLinks) Subscribe(ctx context.Context, item uuid.UUID, place host.DiscussionPlace, comments bool) (bool, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return false, nobody
	}
	workspace, err := l.s.connectedWorkspace(ctx, l.kind)
	if err != nil {
		return false, err
	}
	// The members of a channel that came back are read by the job that looks for channels without a confirmed list.
	added, _, err := l.s.subscribe(ctx, l.tx, person, item, l.kind, discussion.Channel{Workspace: workspace, Key: place.Channel}, place.Thread, comments)
	return added, err
}

func (l actingLinks) Unsubscribe(ctx context.Context, item uuid.UUID, place host.DiscussionPlace) (bool, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return false, nobody
	}
	removed, err := l.s.queries(l.tx).UnsubscribeItem(ctx, queries.UnsubscribeItemParams{ItemID: item, Actor: person, Provider: l.kind,
		Channel: place.Channel, Thread: place.Thread})
	return removed > 0, err
}

func (l actingLinks) SubscribedItems(ctx context.Context, channel string) ([]host.Found, error) {
	person, nobody := l.acting()
	if nobody != nil {
		return nil, nobody
	}
	rows, err := l.s.queries(l.tx).ListSubscribedItems(ctx, queries.ListSubscribedItemsParams{Actor: person, Provider: l.kind, Channel: channel})
	found := make([]host.Found, len(rows))
	for i, row := range rows {
		found[i] = host.Found{ID: row.ID, ProjectKey: row.ProjectKey, Number: row.Number, Title: row.Title, State: row.State, StateIcon: row.StateIcon, CanEdit: row.CanEdit}
	}
	return found, err
}
