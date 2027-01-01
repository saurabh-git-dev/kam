package database

import (
	"context"
	"sync"
	"testing"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/provider"
	"kam/internal/core/discussions"

	"github.com/google/uuid"
)

// syncKind is a chat provider whose channels, members and earlier messages are what the test says.
const syncKind = "chatsync"

type syncing struct{}

// syncFake is what the provider answers, and what it was asked.
var syncFake struct {
	once        sync.Once
	connected   bool
	channel     discussion.Channel
	channelErr  error
	members     []host.DiscussionPerson
	pages       map[string]discussion.Page
	historyErr  error
	asked       []string
	since       []time.Time
	notices     []host.DiscussionPlace
	posted      []host.DiscussionPlace
	cards       int
	updated     []discussion.Card
	places      []discussion.Channel
	memberCalls int
	files       map[string]func() (discussion.File, error)
	filesAsked  []string
}

func (syncing) Kind() string { return syncKind }
func (syncing) About() provider.About {
	return provider.About{Name: "Syncing", Points: []string{discussion.Drivers.Name}}
}
func (syncing) Connected(context.Context, *provider.Plug) (bool, error) {
	return syncFake.connected, nil
}

func (syncing) Register(*provider.Plug) error {
	discussion.Implement(discussion.Driver{ID: syncKind, Name: "Syncing",
		Channel: func(*provider.Plug) func(context.Context, string) (discussion.Channel, error) {
			return func(_ context.Context, key string) (discussion.Channel, error) {
				channel := syncFake.channel
				channel.Key = key
				return channel, syncFake.channelErr
			}
		},
		File: func(*provider.Plug) func(context.Context, host.DiscussionPlace, string) (discussion.File, error) {
			return func(_ context.Context, place host.DiscussionPlace, key string) (discussion.File, error) {
				syncFake.filesAsked = append(syncFake.filesAsked, place.Channel+"/"+place.Message+"/"+key)
				return syncFake.files[key]()
			}
		},
		Post: func(*provider.Plug) func(context.Context, host.DiscussionPlace, []discussion.Change) (string, discussion.Delivery, error) {
			return func(_ context.Context, place host.DiscussionPlace, _ []discussion.Change) (string, discussion.Delivery, error) {
				syncFake.posted = append(syncFake.posted, place)
				return "", discussion.Delivered, nil
			}
		},
		PostCard: func(*provider.Plug) func(context.Context, host.DiscussionPlace, discussion.Card) (string, discussion.Delivery, error) {
			return func(context.Context, host.DiscussionPlace, discussion.Card) (string, discussion.Delivery, error) {
				syncFake.cards++
				return "900.1", discussion.Delivered, nil
			}
		},
		Update: func(*provider.Plug) func(context.Context, host.DiscussionPlace, discussion.Card) (discussion.Delivery, error) {
			return func(_ context.Context, _ host.DiscussionPlace, card discussion.Card) (discussion.Delivery, error) {
				syncFake.updated = append(syncFake.updated, card)
				return discussion.Delivered, nil
			}
		},
		Members: func(*provider.Plug) func(context.Context, string) ([]host.DiscussionPerson, error) {
			return func(context.Context, string) ([]host.DiscussionPerson, error) {
				syncFake.memberCalls++
				return syncFake.members, nil
			}
		},
		History: func(*provider.Plug) func(context.Context, host.DiscussionPlace, time.Time, string) (discussion.Page, error) {
			return func(_ context.Context, place host.DiscussionPlace, since time.Time, cursor string) (discussion.Page, error) {
				syncFake.asked, syncFake.since = append(syncFake.asked, place.Thread+"|"+cursor), append(syncFake.since, since)
				return syncFake.pages[place.Thread+"|"+cursor], syncFake.historyErr
			}
		},
		Announce: func(*provider.Plug) func(context.Context, host.DiscussionPlace, discussion.Notice) error {
			return func(_ context.Context, place host.DiscussionPlace, _ discussion.Notice) error {
				syncFake.notices = append(syncFake.notices, place)
				return nil
			}
		},
		Places: func(*provider.Plug) func(context.Context, uuid.UUID) ([]discussion.Channel, error) {
			return func(context.Context, uuid.UUID) ([]discussion.Channel, error) { return syncFake.places, nil }
		},
		Link: func(*provider.Plug) func(context.Context, host.DiscussionPlace) (string, error) {
			return func(_ context.Context, place host.DiscussionPlace) (string, error) {
				return "https://chat.example.test/" + place.Channel + "/" + place.Message, nil
			}
		},
	})
	return nil
}

// syncTest is a discussionTest whose provider is the syncing one, connected, with a person who manages discussions
// and a channel C1 of workspace W1 that stores every message.
type syncTest struct {
	discussionTest
	service discussions.Service
	manager uuid.UUID
	channel uuid.UUID
}

func newSyncTest(t *testing.T, database string) syncTest {
	c := syncTest{discussionTest: newDiscussionTest(t, database), manager: uuid.New()}
	syncFake.once.Do(func() {
		if err := provider.Register([]provider.Provider{syncing{}}); err != nil {
			t.Fatal(err)
		}
	})
	syncFake.connected, syncFake.channel, syncFake.channelErr = true, discussion.Channel{Workspace: "W1", Name: "planning"}, nil
	syncFake.posted, syncFake.updated, syncFake.cards = nil, nil, 0
	syncFake.files, syncFake.filesAsked = map[string]func() (discussion.File, error){}, nil
	syncFake.members, syncFake.pages, syncFake.historyErr, syncFake.asked, syncFake.since, syncFake.notices, syncFake.places = nil, nil, nil, nil, nil, nil, nil
	c.service = discussions.NewService(c.s)
	c.links = c.service.InTx(syncKind, nil)
	c.as = func(person uuid.UUID) host.ActingDiscussionsInTx { return c.service.ActingInTx(syncKind, person, nil) }
	c.exec("WITH p AS (INSERT INTO people(id,email,name) VALUES ($1,'manager@example.test','Morgan')) INSERT INTO person_roles(person_id,role) VALUES ($1,'admin')", c.manager)
	if err := c.db.QueryRow(t.Context(), "INSERT INTO discussion_channels(kind,source,workspace,key,name,sync,members_synced_at) VALUES ('external',$1,'W1','C1','planning','channel',now()) RETURNING id", syncKind).Scan(&c.channel); err != nil {
		t.Fatal(err)
	}
	return c
}

// account is an account of the provider in workspace W1.
func account(key, name string) host.DiscussionPerson {
	return host.DiscussionPerson{Workspace: "W1", Key: key, Kind: host.DiscussionPersonKind, Name: name}
}

func message(key, thread, author, text string, minute int) host.DiscussionMessage {
	return host.DiscussionMessage{Key: key, Thread: thread, Author: account(author, ""), Text: text,
		SentAt: time.Date(2026, 12, 1, 10, minute, 0, 0, time.UTC)}
}

// texts are the messages a person reads in the channel, oldest first.
func (c syncTest) texts(person uuid.UUID) []string {
	c.t.Helper()
	threads, _, err := c.service.Messages(c.t.Context(), person, c.channel, nil)
	if err != nil {
		c.t.Fatal(err)
	}
	var texts []string
	for _, thread := range threads {
		for _, one := range thread.Messages {
			texts = append(texts, one.Text)
		}
	}
	return texts
}
