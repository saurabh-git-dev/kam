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
	Synced      bool       `json:"synced" doc:"The thread's messages are stored: a linked thread always is, unless its channel keeps nothing or is archived."`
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
			LinkedAt: row.LinkedAt.Time.UTC(), Synced: row.ThreadKey != "" && row.Sync != "" && row.Sync != SyncOff && !row.Archived, Importing: row.Importing, Archived: row.Archived,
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

// RemoveItemLink removes a link of an item that the person may edit, or is ErrNotFound. A thread that is no longer
// synced to the item has its notice in the service say so.
func (s Service) RemoveItemLink(ctx context.Context, person uuid.UUID, key string, item uuid.UUID, link int64) error {
	removed, err := s.Queries.RemoveItemLink(ctx, queries.RemoveItemLinkParams{Actor: person, ItemID: item, ProjectKey: key, LinkID: link})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err == nil && removed.Last && removed.ThreadKey != "" && !removed.Archived {
		s.endNotice(ctx, removed.Source, removed.ChannelID, host.DiscussionPlace{Channel: removed.Channel, Thread: removed.ThreadKey},
			discussion.Notice{About: discussion.NoticeSync, On: true, ProjectKey: removed.ProjectKey, Number: removed.Number}, removed.ActorName)
	}
	return err
}

// endNotice has the provider change the notice that a thread is synced, as on says it, into one that it no longer is.
// The notice is a message of the thread itself, which was stored as the provider posted it: nothing is changed when it
// is not among the stored messages. A failure is noted in the integration's errors, and sync is off all the same.
func (s Service) endNotice(ctx context.Context, source string, channel uuid.UUID, place host.DiscussionPlace, on discussion.Notice, actor string) {
	driver, plug, ok := s.plugged(source)
	if !ok || driver.Announce == nil {
		return
	}
	message, err := s.Queries.FindNotice(ctx, queries.FindNoticeParams{ChannelID: channel, Thread: place.Thread, Start: on.Start()})
	if errors.Is(err, pgx.ErrNoRows) {
		return
	}
	if err == nil {
		place.Message = *message
		err = driver.Announce(plug)(ctx, place, discussion.Notice{About: discussion.NoticeSync, ActorName: actor})
	}
	s.SaveIntegrationError(ctx, source, "Changing the notice that a thread is synced", err)
}
