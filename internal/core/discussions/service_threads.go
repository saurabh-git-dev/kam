package discussions

import (
	"context"
	"errors"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/core/discussions/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ItemLink is a channel, a thread or a message linked to a work item. Someone who is not a member of its channel
// learns only that the link is there.
type ItemLink struct {
	ID          int64      `json:"id"`
	Kind        string     `json:"kind" enum:"channel,thread,message" doc:"What of the channel is linked."`
	Source      string     `json:"source" doc:"The kind of its provider."`
	Member      bool       `json:"member" doc:"The reader is a member of the channel. Without it, the channel has no name here."`
	ChannelID   *uuid.UUID `json:"channelId" nullable:"true"`
	ChannelName string     `json:"channelName"`
	Thread      string     `json:"thread" doc:"The thread's key in its channel, for reading its messages."`
	URL         string     `json:"url" doc:"Its address at the provider, or empty."`
	LinkedBy    string     `json:"linkedBy"`
	LinkedAt    time.Time  `json:"linkedAt"`
	Synced      bool       `json:"synced" doc:"The thread's messages are stored because this link asks for it."`
	WithChannel bool       `json:"withChannel" doc:"The channel stores every message, so the thread is stored anyway."`
	KeepsThread bool       `json:"keepsThread" doc:"The channel stores a thread already, so storing this one is nothing new for its members."`
	Importing   bool       `json:"importing"`
	Archived    bool       `json:"archived"`
	Messages    int64      `json:"messages" doc:"How many messages of the thread are stored."`
	Updates     bool       `json:"updates" doc:"The item's changes are posted into the thread."`
	Shared      []int64    `json:"shared" doc:"The comments shared into the thread."`
}

// ItemLinks are the links of an item of a project that the person may read.
func (s Service) ItemLinks(ctx context.Context, person uuid.UUID, key string, item uuid.UUID) ([]ItemLink, error) {
	connected, err := s.connected(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.Queries.ListItemLinks(ctx, queries.ListItemLinksParams{Actor: person, ItemID: item, ProjectKey: key, Connected: connected})
	links := make([]ItemLink, len(rows))
	for i, row := range rows {
		link := ItemLink{ID: row.ID, Kind: "thread", Source: row.Source, Member: row.Member, ChannelName: row.ChannelName, LinkedBy: row.LinkedBy,
			LinkedAt: row.LinkedAt.Time.UTC(), Synced: row.Synced, WithChannel: row.Sync == SyncChannel, KeepsThread: row.Sync == SyncThread, Importing: row.Importing, Archived: row.Archived,
			Messages: row.Messages, Updates: row.Updates, Shared: row.Shared}
		switch {
		case row.ThreadKey == "":
			link.Kind = "channel"
		case row.MessageKey != "":
			link.Kind = "message"
		}
		if row.Member {
			id := row.ChannelID
			link.ChannelID, link.Thread = &id, row.ThreadKey
			link.URL = s.linker(row.Source)(ctx, host.DiscussionPlace{Channel: row.ChannelKey, Thread: row.ThreadKey, Message: row.MessageKey})
		}
		links[i] = link
	}
	return links, err
}

// SetLinkSynced has the thread of a link stored from now on, with its earlier messages, or no longer; what is stored
// stays. It is for someone who may edit the item and is a member of the channel, and ErrNotFound for anyone else.
// The provider posts a notice in the thread the first time.
func (s Service) SetLinkSynced(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, link int64, synced bool) error {
	connected, err := s.connected(ctx)
	if err != nil {
		return err
	}
	set, err := s.Queries.SetLinkSynced(ctx, queries.SetLinkSyncedParams{Actor: person, ItemID: item, ProjectKey: key, LinkID: link, Synced: synced, Connected: connected})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil || !set.Newly {
		return err
	}
	driver, plug, ok := s.plugged(set.Source)
	if !ok || driver.Announce == nil {
		return nil
	}
	name, err := s.Queries.GetPersonName(ctx, person)
	if err == nil {
		err = driver.Announce(plug)(ctx, host.DiscussionPlace{Channel: set.ChannelKey, Thread: set.ThreadKey}, discussion.Notice{About: discussion.NoticeSync, On: true, ActorName: name})
	}
	// The thread is synced whether or not the notice could be posted.
	s.SaveIntegrationError(ctx, set.Source, "Posting the notice that a thread is synced", err)
	return nil
}

// RemoveItemLink removes a link of an item that the person may edit, or is ErrNotFound.
func (s Service) RemoveItemLink(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, link int64) error {
	removed, err := s.Queries.RemoveItemLink(ctx, queries.RemoveItemLinkParams{Actor: person, ItemID: item, ProjectKey: key, LinkID: link})
	if err == nil && removed == 0 {
		return ErrNotFound
	}
	return err
}
