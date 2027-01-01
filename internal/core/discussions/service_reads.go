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
	"github.com/jackc/pgx/v5/pgtype"
)

// What a channel stores of its provider's messages.
const (
	SyncOff     = "off"
	SyncThread  = "thread"
	SyncChannel = "channel"
)

// threadsPerPage is how many threads a page of a channel's messages has.
const threadsPerPage = 30

// Provider is a provider of discussions in this kam.
type Provider struct {
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
}

// Channel is a channel in a list.
type Channel struct {
	ID          uuid.UUID `json:"id"`
	Source      string    `json:"source" doc:"The kind of its provider."`
	Name        string    `json:"name"`
	Sync        string    `json:"sync" enum:"off,thread,channel"`
	Archived    bool      `json:"archived"`
	Unreachable bool      `json:"unreachable" doc:"The provider no longer receives or posts there."`
	Importing   bool      `json:"importing" doc:"Earlier messages are being brought in."`
	Member      bool      `json:"member" doc:"False for a channel that someone who manages discussions sees without being in it: they read its name, settings and members, not its messages."`
}

// ChannelDetails is one channel with its settings and state.
type ChannelDetails struct {
	Channel
	KeepDays         *int32     `json:"keepDays" nullable:"true" doc:"Null keeps messages always."`
	KeepFiles        bool       `json:"keepFiles" doc:"The files of new messages are stored too."`
	ImportDays       int32      `json:"importDays"`
	ImportWaitsUntil *time.Time `json:"importWaitsUntil" nullable:"true" doc:"When the import goes on, while it runs."`
	OldestAt         *time.Time `json:"oldestAt" nullable:"true" doc:"The time of the earliest stored message."`
	UnreachableAt    *time.Time `json:"unreachableAt" nullable:"true"`
	ArchivedAt       *time.Time `json:"archivedAt" nullable:"true"`
	MembersSyncedAt  *time.Time `json:"membersSyncedAt" nullable:"true" doc:"When the provider last confirmed its member list."`
	MembersStale     bool       `json:"membersStale" doc:"The provider has not confirmed its list for a day, so only people added in kam read the channel."`
	Connected        bool       `json:"connected" doc:"Its provider is connected now."`
	Members          int64      `json:"members"`
	Messages         int64      `json:"messages"`
	SyncedThreads    int64      `json:"syncedThreads"`
	SubscribedItems  int64      `json:"subscribedItems" doc:"The work items whose changes are posted there."`
	LinkedItems      int64      `json:"linkedItems" doc:"The work items that are linked to it or to a thread of it, or whose changes are posted there."`
	URL              string     `json:"url" doc:"Its address at the provider, or empty."`
}

// Author is who wrote a message: the person of kam when their account is linked, else the account as the provider
// names it.
type Author struct {
	Name     string     `json:"name"`
	Kind     string     `json:"kind" enum:"person,app,self,unknown" doc:"self is kam's own app."`
	PersonID *uuid.UUID `json:"personId" nullable:"true" doc:"The person of kam, when their account is linked."`
}

// MessageItem is the work item that an entry of kam is about, for someone who may read it.
type MessageItem struct {
	ProjectKey string `json:"projectKey"`
	Number     int64  `json:"number"`
	Title      string `json:"title"`
	State      string `json:"state"`
	StateGroup string `json:"stateGroup"`
	StateIcon  string `json:"stateIcon"`
}

type Message struct {
	Key       string        `json:"key"`
	Author    Author        `json:"author"`
	Text      string        `json:"text"`
	SentAt    time.Time     `json:"sentAt"`
	EditedAt  *time.Time    `json:"editedAt" nullable:"true"`
	AboutItem bool          `json:"aboutItem" doc:"An entry kam posted about a work item."`
	Files     []MessageFile `json:"files"`
	Item      *MessageItem  `json:"item" nullable:"true" doc:"That item, when the reader may open it."`
	URL       string        `json:"url" doc:"Its address at the provider, or empty."`
}

// Thread is a thread of a channel: its first stored message and the replies under it.
type Thread struct {
	Key      string    `json:"key"`
	Messages []Message `json:"messages"`
	Folded   int64     `json:"folded" doc:"How many replies are left out, between the second and the third message given."`
}

func timeOf(at pgtype.Timestamptz) *time.Time {
	if !at.Valid {
		return nil
	}
	utc := at.Time.UTC()
	return &utc
}

// Providers are the providers of discussions in this kam, with whether each is connected.
func (s Service) Providers(ctx context.Context) ([]Provider, error) {
	list := []Provider{}
	for _, driver := range discussion.Drivers.All() {
		connected, err := s.isConnected(ctx, driver.Kind)
		if err != nil {
			return nil, err
		}
		list = append(list, Provider{Kind: driver.Kind, Name: driver.Impl.Name, Connected: connected})
	}
	return list, nil
}

// HasAccount says whether an account at a provider is linked to the person.
func (s Service) HasAccount(ctx context.Context, person uuid.UUID) (bool, error) {
	return s.Queries.HasLinkedAccount(ctx, person)
}

// Channels are the channels the person may see: those they are a member of, and for who manages discussions the
// others too.
func (s Service) Channels(ctx context.Context, person uuid.UUID) ([]Channel, error) {
	connected, err := s.connected(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.Queries.ListChannels(ctx, queries.ListChannelsParams{Actor: person, Connected: connected})
	list := make([]Channel, len(rows))
	for i, row := range rows {
		list[i] = Channel{ID: row.ID, Source: row.Source, Name: row.Name, Sync: row.Sync, Archived: row.ArchivedAt.Valid,
			Unreachable: row.UnreachableAt.Valid, Importing: row.Importing, Member: row.Member}
	}
	return list, err
}

// Channel is one channel that the person may see, or ErrNotFound.
func (s Service) Channel(ctx context.Context, person, channel uuid.UUID) (ChannelDetails, error) {
	connected, err := s.connected(ctx)
	if err != nil {
		return ChannelDetails{}, err
	}
	row, err := s.Queries.GetChannel(ctx, queries.GetChannelParams{Actor: person, Connected: connected, ChannelID: channel})
	if errors.Is(err, pgx.ErrNoRows) {
		return ChannelDetails{}, ErrNotFound
	}
	if err != nil {
		return ChannelDetails{}, err
	}
	details := ChannelDetails{
		Channel: Channel{ID: row.ID, Source: row.Source, Name: row.Name, Sync: row.Sync, Archived: row.ArchivedAt.Valid,
			Unreachable: row.UnreachableAt.Valid, Importing: row.ImportDueAt.Valid, Member: row.Member},
		KeepDays: row.KeepDays, KeepFiles: row.KeepFiles, ImportDays: row.ImportDays, ImportWaitsUntil: timeOf(row.ImportDueAt), OldestAt: timeOf(row.OldestAt),
		UnreachableAt: timeOf(row.UnreachableAt), ArchivedAt: timeOf(row.ArchivedAt), MembersSyncedAt: timeOf(row.MembersSyncedAt),
		Members: row.Members, Messages: row.Messages, SyncedThreads: row.SyncedThreads, SubscribedItems: row.SubscribedItems, LinkedItems: row.LinkedItems,
		URL: s.linker(row.Source)(ctx, host.DiscussionPlace{Channel: row.Key}),
	}
	for _, kind := range connected {
		details.Connected = details.Connected || kind == row.Source
	}
	details.MembersStale = details.Connected && !details.Archived && (!row.MembersSyncedAt.Valid || time.Since(row.MembersSyncedAt.Time) > 24*time.Hour)
	return details, nil
}

// linker gives the address of a place at the provider of kind, or empty when the provider gives none.
func (s Service) linker(kind string) func(context.Context, host.DiscussionPlace) string {
	driver, plug, ok := s.plugged(kind)
	if !ok || driver.Link == nil {
		return func(context.Context, host.DiscussionPlace) string { return "" }
	}
	link := driver.Link(plug)
	return func(ctx context.Context, place host.DiscussionPlace) string {
		address, err := link(ctx, place)
		if err != nil {
			return ""
		}
		return address
	}
}

// Messages is a page of a channel's threads, oldest first, that ends before the cursor, or at the newest without one.
// next is the cursor of the page before it in time, or empty. Someone who is not a member of the channel gets nothing,
// as for a channel that does not exist.
func (s Service) Messages(ctx context.Context, person, channel uuid.UUID, before *MessageCursor) (threads []Thread, next *MessageCursor, err error) {
	list := queries.ListDiscussionMessagesParams{Actor: person, ChannelID: channel, Threads: threadsPerPage + 1}
	if before != nil {
		list.Paged, list.BeforeAt, list.BeforeID = true, pgtype.Timestamptz{Time: before.At, Valid: true}, before.ID
	}
	threads, starters, err := s.threads(ctx, list)
	if err != nil || len(threads) <= threadsPerPage {
		return threads, nil, err
	}
	// The earliest thread only showed that there is a page before this one.
	return threads[1:], &starters[1], nil
}

// MessageCursor is where a page of threads ends: the first message of its earliest thread.
type MessageCursor struct {
	At time.Time
	ID int64
}

// Thread is one whole thread of a channel the person may read. It is empty for anyone else, and for a thread that
// is not stored.
func (s Service) Thread(ctx context.Context, person, channel uuid.UUID, thread string) (Thread, error) {
	if thread == "" {
		return Thread{Messages: []Message{}}, nil
	}
	threads, _, err := s.threads(ctx, queries.ListDiscussionMessagesParams{Actor: person, ChannelID: channel, Thread: thread, Whole: true, Threads: 1})
	if err != nil || len(threads) == 0 {
		return Thread{Key: thread, Messages: []Message{}}, err
	}
	return threads[0], nil
}

// threads reads threads with their messages, oldest first, and where each starts.
func (s Service) threads(ctx context.Context, list queries.ListDiscussionMessagesParams) ([]Thread, []MessageCursor, error) {
	connected, err := s.connected(ctx)
	if err != nil {
		return nil, nil, err
	}
	list.Connected = connected
	rows, err := s.Queries.ListDiscussionMessages(ctx, list)
	if err != nil || len(rows) == 0 {
		return []Thread{}, nil, err
	}
	source, key, err := s.channelPlace(ctx, list.ChannelID)
	if err != nil {
		return nil, nil, err
	}
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	files, err := s.messageFiles(ctx, list.ChannelID, ids)
	if err != nil {
		return nil, nil, err
	}
	link := s.linker(source)
	threads, starters := []Thread{}, []MessageCursor{}
	for _, row := range rows {
		if row.Position == 1 {
			threads = append(threads, Thread{Key: row.ThreadKey, Messages: []Message{}, Folded: row.ThreadSize - shownIn(row.ThreadSize, list.Whole)})
			starters = append(starters, MessageCursor{At: row.StartedAt.Time, ID: row.StarterID})
		}
		message := Message{Key: row.Key, Text: row.Text, SentAt: row.SentAt.Time.UTC(), EditedAt: timeOf(row.EditedAt), AboutItem: row.AboutItem,
			Files:  files[row.ID],
			Author: author(row.AuthorName, row.AuthorKind, row.AuthorPersonID),
			URL:    link(ctx, host.DiscussionPlace{Channel: key, Thread: row.ThreadKey, Message: row.Key})}
		if row.ProjectKey != "" {
			message.Item = &MessageItem{ProjectKey: row.ProjectKey, Number: row.ItemNumber, Title: row.ItemTitle, State: row.ItemState,
				StateGroup: row.ItemStateGroup, StateIcon: row.ItemStateIcon}
		}
		last := &threads[len(threads)-1]
		last.Messages = append(last.Messages, message)
	}
	return threads, starters, nil
}

// shownIn is how many messages of a thread of this size are given: all of a short or whole one, else four.
func shownIn(size int64, whole bool) int64 {
	if whole || size <= 5 {
		return size
	}
	return 4
}

func author(name, kind string, person pgtype.UUID) Author {
	a := Author{Name: name, Kind: kind}
	if kind == "" {
		a.Kind = "unknown"
	}
	if person.Valid {
		id := uuid.UUID(person.Bytes)
		a.PersonID = &id
	}
	return a
}

// channelPlace is the provider and the provider's key of a channel.
func (s Service) channelPlace(ctx context.Context, channel uuid.UUID) (source, key string, err error) {
	row, err := s.Queries.GetChannelPlace(ctx, channel)
	return row.Source, row.Key, err
}
