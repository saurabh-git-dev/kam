package discussions

import (
	"context"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/core/discussions/queries"

	"github.com/google/uuid"
)

// ItemPlace is a channel, or a thread of one, that has to do with a work item: the item is linked to it, its changes
// are posted there, or both. Someone who is not a member of its channel learns only that it is there.
type ItemPlace struct {
	Kind        string     `json:"kind" enum:"channel,thread"`
	Source      string     `json:"source" doc:"The kind of its chat service."`
	Member      bool       `json:"member" doc:"The reader is a member of the channel. Without it, the channel has no name here."`
	ChannelID   *uuid.UUID `json:"channelId" nullable:"true" doc:"The channel on the Discussions page, for a member of it."`
	ChannelName string     `json:"channelName"`
	ChannelKey  string     `json:"channelKey" doc:"What names the channel in its chat service, to turn its updates on again."`
	Thread      string     `json:"thread" doc:"The thread's key in its channel, for reading its messages."`
	URL         string     `json:"url" doc:"The address of the thread, or of the item's card in the channel, at the chat service. Empty when there is none."`
	Archived    bool       `json:"archived" doc:"The channel is archived in kam: nothing is read from it or posted there."`
	Sync        *string    `json:"sync" nullable:"true" enum:"off,thread,channel" doc:"What the channel keeps, for a member of it."`
	Connected   bool       `json:"connected" doc:"Its chat service is connected now."`

	LinkID   *int64    `json:"linkId" nullable:"true" doc:"The item's link to the place."`
	LinkedBy string    `json:"linkedBy" doc:"Who linked it, or who turned its updates on when nothing is linked."`
	LinkedAt time.Time `json:"linkedAt"`

	Synced    bool       `json:"synced" doc:"The thread's messages are stored: a linked thread always is, unless its channel keeps nothing or is archived."`
	Importing bool       `json:"importing"`
	Messages  int64      `json:"messages" doc:"How many messages of the thread are stored."`
	StartedAt *time.Time `json:"startedAt" nullable:"true" doc:"When the thread's first stored message was sent."`

	SubscriptionID *int64     `json:"subscriptionId" nullable:"true" doc:"The item's subscription there, also one that was stopped."`
	Updates        bool       `json:"updates" doc:"The item's changes are posted there, unless the channel is archived: then they wait for it to come back."`
	Comments       bool       `json:"comments" doc:"New comments are posted too."`
	SubscribedBy   string     `json:"subscribedBy" doc:"Who turned the updates on. The changes are posted as them."`
	Paused         bool       `json:"paused" doc:"Who turned the updates on may no longer edit the item, so nothing is posted."`
	StoppedAt      *time.Time `json:"stoppedAt" nullable:"true" doc:"When the chat service could no longer post there."`
}

// ItemDiscussions is what the chat services have to do with a work item.
type ItemDiscussions struct {
	Connected []string    `json:"connected" doc:"The kinds of the chat services that are connected now."`
	Places    []ItemPlace `json:"places"`
}

// ItemPlaces are the channels and threads that an item is linked to or posts its changes in, one entry for each,
// with the chat services that are connected. It is pgx.ErrNoRows when the person may not read the item.
func (s Service) ItemPlaces(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) (ItemDiscussions, error) {
	if _, err := s.ItemRights(ctx, person, key, item); err != nil {
		return ItemDiscussions{}, err
	}
	connected, err := s.connected(ctx)
	if err != nil {
		return ItemDiscussions{}, err
	}
	rows, err := s.Queries.ListItemPlaces(ctx, queries.ListItemPlacesParams{Actor: person, ItemID: item, ProjectKey: key, Connected: connected})
	if err != nil {
		return ItemDiscussions{}, err
	}
	answer := ItemDiscussions{Connected: connected, Places: make([]ItemPlace, len(rows))}
	for i, row := range rows {
		place := ItemPlace{Kind: "channel", Source: row.Source, Member: row.Member, ChannelName: row.ChannelName, ChannelKey: row.ChannelKey, Archived: row.Archived,
			LinkedBy: row.LinkedBy, LinkedAt: row.LinkedAt.Time.UTC(), Importing: row.Importing, Messages: row.Messages, StartedAt: timeOf(row.StartedAt),
			Updates: row.SubscriptionID != 0 && !row.StoppedAt.Valid, Comments: row.Comments, SubscribedBy: row.SubscribedBy, Paused: row.Paused, StoppedAt: timeOf(row.StoppedAt)}
		if row.ThreadKey != "" {
			place.Kind = "thread"
			place.Synced = row.LinkID != 0 && row.Sync != "" && row.Sync != SyncOff && !row.Archived
		}
		for _, kind := range connected {
			place.Connected = place.Connected || kind == row.Source
		}
		if row.LinkID != 0 {
			place.LinkID = &row.LinkID
		} else {
			place.LinkedBy, place.LinkedAt = row.SubscribedBy, row.SubscribedAt.Time.UTC()
		}
		if row.SubscriptionID != 0 {
			place.SubscriptionID = &row.SubscriptionID
		}
		if row.Member {
			id := row.ChannelID
			place.ChannelID, place.Thread, place.Sync = &id, row.ThreadKey, &row.Sync
			if at := (host.DiscussionPlace{Channel: row.ChannelKey, Thread: row.ThreadKey, Message: row.CardKey}); at.Thread != "" || at.Message != "" {
				place.URL = s.linker(row.Source)(ctx, at)
			}
		}
		answer.Places[i] = place
	}
	return answer, nil
}
