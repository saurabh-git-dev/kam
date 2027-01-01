package database

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/contracts/provider"
	"kam/internal/core/discussions"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// cardsKind is a chat provider with channels to subscribe to. It notes what core asks of it.
const cardsKind = "chatcards"

type cards struct{}

// cardsCalls is what core asked the provider since the test last looked.
type cardsCalls struct {
	cards, updates []discussion.Card
	updated        []host.DiscussionPlace
	posts          [][]discussion.Change
	posted         []host.DiscussionPlace
	notices        []discussion.Notice
	noticed        []host.DiscussionPlace
}

var (
	cardsOnce sync.Once
	cardsSeen cardsCalls
	// cardsKeys counts the messages the provider posted; each gets the next key.
	cardsKeys     int
	cardsDelivery discussion.Delivery
)

func nextCardsKey() string {
	cardsKeys++
	return fmt.Sprintf("300.%d", cardsKeys)
}

func (cards) Kind() string { return cardsKind }
func (cards) About() provider.About {
	return provider.About{Name: "Cards", Points: []string{discussion.Drivers.Name}}
}
func (cards) Connected(context.Context, *provider.Plug) (bool, error) { return true, nil }

func (cards) Register(*provider.Plug) error {
	discussion.Implement(discussion.Driver{ID: cardsKind, Name: "Cards",
		Post: func(*provider.Plug) func(context.Context, host.DiscussionPlace, []discussion.Change) (string, discussion.Delivery, error) {
			return func(_ context.Context, place host.DiscussionPlace, changes []discussion.Change) (string, discussion.Delivery, error) {
				cardsSeen.posted, cardsSeen.posts = append(cardsSeen.posted, place), append(cardsSeen.posts, changes)
				return nextCardsKey(), cardsDelivery, nil
			}
		},
		PostCard: func(*provider.Plug) func(context.Context, host.DiscussionPlace, discussion.Card) (string, discussion.Delivery, error) {
			return func(_ context.Context, _ host.DiscussionPlace, card discussion.Card) (string, discussion.Delivery, error) {
				cardsSeen.cards = append(cardsSeen.cards, card)
				return nextCardsKey(), cardsDelivery, nil
			}
		},
		Update: func(*provider.Plug) func(context.Context, host.DiscussionPlace, discussion.Card) (discussion.Delivery, error) {
			return func(_ context.Context, place host.DiscussionPlace, card discussion.Card) (discussion.Delivery, error) {
				cardsSeen.updated, cardsSeen.updates = append(cardsSeen.updated, place), append(cardsSeen.updates, card)
				return cardsDelivery, nil
			}
		},
		Places: func(*provider.Plug) func(context.Context, uuid.UUID) ([]discussion.Channel, error) {
			return func(context.Context, uuid.UUID) ([]discussion.Channel, error) {
				return []discussion.Channel{{Workspace: "W1", Key: "C1", Name: "design"}, {Workspace: "W1", Key: "C2", Name: "planning"}}, nil
			}
		},
		Announce: func(*provider.Plug) func(context.Context, host.DiscussionPlace, discussion.Notice) error {
			return func(_ context.Context, place host.DiscussionPlace, notice discussion.Notice) error {
				cardsSeen.noticed, cardsSeen.notices = append(cardsSeen.noticed, place), append(cardsSeen.notices, notice)
				return nil
			}
		},
		Self: func(*provider.Plug) func(context.Context) (host.DiscussionPerson, error) {
			return func(context.Context) (host.DiscussionPerson, error) {
				return host.DiscussionPerson{Workspace: "W1", Key: "BOT", Kind: host.DiscussionSelfKind, Name: "kam"}, nil
			}
		}})
	return nil
}

func TestItemSubscriptions(t *testing.T) {
	c := newDiscussionTest(t, "SUBSCRIPTIONS")
	ctx := t.Context()
	cardsOnce.Do(func() {
		if err := provider.Register([]provider.Provider{cards{}}); err != nil {
			t.Fatal(err)
		}
	})
	s := discussions.NewService(c.s)
	c.as = func(person uuid.UUID) host.ActingDiscussionsInTx { return s.ActingInTx(cardsKind, person, nil) }
	// send runs the job until nothing is due, and gives what it asked the provider.
	send := func() cardsCalls {
		t.Helper()
		c.exec("UPDATE discussion_posts SET due_at=now() WHERE sent_at IS NULL")
		cardsSeen = cardsCalls{}
		for {
			sent, err := s.SendPosts(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !sent {
				return cardsSeen
			}
		}
	}
	fields := func(changes []discussion.Change) string {
		var names []string
		for _, change := range changes {
			names = append(names, change.Field)
		}
		return strings.Join(names, ",")
	}
	text := func(sql string, args ...any) string {
		t.Helper()
		var value string
		if err := c.db.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	listed := func(person uuid.UUID) []discussions.Subscription {
		t.Helper()
		list, connected, err := s.ListSubscriptions(ctx, person, "TST", c.item)
		if err != nil || !connected {
			t.Fatalf("the subscriptions of the item: %v, connected %v", err, connected)
		}
		return list
	}
	comment := func(body string) {
		t.Helper()
		c.exec(addComment, c.item, c.owner, body)
	}
	design := discussions.NewSubscription{Source: cardsKind, Channel: "C1", Comments: true}
	c.change("created", "")

	// Only who may edit the item subscribes it, and only to a channel the provider offers them.
	if err := s.AddSubscription(ctx, c.viewer, "TST", c.item, design); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a viewer may not subscribe: %v", err)
	}
	if _, err := c.as(c.viewer).Subscribe(ctx, c.item, host.DiscussionPlace{Channel: "C1"}, true); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a viewer may not subscribe from the service either: %v", err)
	}
	if _, _, err := s.ListPlaces(ctx, c.viewer, "TST", c.item); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a viewer is offered no place: %v", err)
	}
	if _, _, err := s.ListSubscriptions(ctx, c.stranger, "TST", c.item); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("who may not read the item sees no subscriptions: %v", err)
	}
	if err := s.AddSubscription(ctx, c.owner, "TST", c.item, discussions.NewSubscription{Source: cardsKind, Channel: "C9"}); !errors.Is(err, discussions.ErrNoSuchPlace) {
		t.Fatalf("a channel that is not offered is refused: %v", err)
	}
	if c.count("SELECT count(*) FROM discussion_channels")+c.count("SELECT count(*) FROM item_subscriptions") != 0 {
		t.Fatal("a refused subscription leaves nothing behind")
	}
	if err := s.AddSubscription(ctx, c.owner, "TST", c.item, design); err != nil {
		t.Fatal(err)
	}
	if got := text("SELECT sync||' '||workspace||' '||name FROM discussion_channels WHERE source=$1 AND key='C1'", cardsKind); got != "off W1 design" {
		t.Fatalf("the channel is made with nothing read from it: %q", got)
	}
	if channels, _, err := s.ListPlaces(ctx, c.owner, "TST", c.item); err != nil || len(channels) != 1 || channels[0].Key != "C2" {
		t.Fatalf("the place the item has is not offered again: %v %+v", err, channels)
	}

	// The card is posted once, says who turned updates on, and is kept as a message of the channel by kam's own app.
	got := send()
	if len(got.cards) != 1 || len(got.updates)+len(got.posts) != 0 || got.cards[0].SubscribedBy != "Casey" || got.cards[0].Title != "Fix login" || fields(got.cards[0].Recent) != "created" {
		t.Fatalf("one card and nothing else: %+v", got)
	}
	card := text("SELECT card_key FROM item_subscriptions WHERE item_id=$1", c.item)
	entry := "SELECT m.text||'|'||(m.item_id=$1)::text||'|'||p.kind||'|'||m.thread_key||'|'||(m.edited_at IS NOT NULL)::text FROM discussion_messages m JOIN discussion_people p ON p.id=m.author_id WHERE m.key=$2"
	if got := text(entry, c.item, card); !strings.HasPrefix(got, "TST-1 · Fix login\n") || !strings.HasSuffix(got, "|true|self|"+card+"|false") {
		t.Fatalf("the card is kept as an entry about the item: %q", got)
	}

	// A status change and a comment are replies under the card, which changes in place; other changes only show on it.
	c.change("state", "")
	c.change("priority", "")
	comment("Tested on Friday")
	got = send()
	if len(got.cards) != 0 || len(got.updates) != 1 || got.updated[0].Message != card || fields(got.updates[0].Recent) != "created,state,priority,comment" {
		t.Fatalf("the card is changed in place: %+v", got)
	}
	if len(got.posts) != 1 || got.posted[0] != (host.DiscussionPlace{Channel: "C1", Thread: card}) || fields(got.posts[0]) != "state,comment" || got.posts[0][1].Comment != "Tested on Friday" {
		t.Fatalf("the status change and the comment are one reply under the card: %+v", got)
	}
	if got := text(entry, c.item, card); !strings.HasSuffix(got, "|true|self|"+card+"|true") {
		t.Fatalf("the kept card is marked as edited: %q", got)
	}
	if got := text("SELECT text FROM discussion_messages WHERE thread_key=$1 AND key<>$1 AND item_id=$2", card, c.item); got != "Casey set status \nCasey commented: Tested on Friday" {
		t.Fatalf("the reply is kept in the card's thread: %q", got)
	}
	if c.waiting() != 0 {
		t.Fatal("delivered changes are forgotten")
	}

	// With comments off, a comment neither waits nor shows on the card. Turning it off posts nothing.
	subscription := listed(c.owner)[0].ID
	if err := s.SetComments(ctx, c.viewer, "TST", c.item, subscription, false); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a viewer may not change the comments: %v", err)
	}
	if err := s.SetComments(ctx, c.owner, "TST", c.item, subscription, false); err != nil {
		t.Fatal(err)
	}
	comment("Only in kam")
	c.change("state", "import")
	if c.waiting() != 0 {
		t.Fatal("a comment with comments off and an import do not wait")
	}
	c.change("priority", "")
	if got = send(); len(got.updates) != 1 || len(got.posts) != 0 || slices.ContainsFunc(got.updates[0].Recent, func(one discussion.Change) bool { return one.Field == "comment" }) {
		t.Fatalf("a priority change only shows on the card, without comments: %+v", got)
	}

	// A thread has no card: status and assignee changes are replies there, and comments where they are on.
	if _, err := c.as(c.owner).Link(ctx, c.item, c.place, false); err != nil {
		t.Fatal(err)
	}
	if _, threads, err := s.ListPlaces(ctx, c.owner, "TST", c.item); err != nil || len(threads) != 1 || threads[0].Member || threads[0].Channel != "" {
		t.Fatalf("the linked thread is offered, without its channel's name to who is not in it: %v %+v", err, threads)
	}
	if err := s.AddSubscription(ctx, c.owner, "TST", c.item, discussions.NewSubscription{LinkID: c.link(), Comments: true}); err != nil {
		t.Fatal(err)
	}
	c.change("priority", "")
	comment("For the thread")
	if got = send(); len(got.cards) != 0 || len(got.updates) != 1 || len(got.posts) != 1 || got.posted[0] != c.place || fields(got.posts[0]) != "comment" {
		t.Fatalf("the comment goes into the thread and the priority only onto the card: %+v", got)
	}
	if _, err := c.as(c.owner).Unlink(ctx, c.item, c.place); err != nil {
		t.Fatal(err)
	}

	// Only a member of the channel sees its name: one the provider reported, or one added in kam.
	if got := listed(c.owner); len(got) != 1 || got[0].Member || got[0].Channel != "" || got[0].SubscribedBy != "Casey" || got[0].Thread || !got[0].Connected {
		t.Fatalf("who is not in the channel sees no name: %+v", got)
	}
	c.exec("INSERT INTO discussion_members(channel_id,person_id) SELECT id,$1 FROM discussion_channels WHERE key='C1' ON CONFLICT DO NOTHING", c.owner)
	c.exec(`WITH account AS (INSERT INTO discussion_people(source,workspace,key,name,person_id) VALUES ($1,'W1','U7','jordan',$2) RETURNING id)
 INSERT INTO discussion_members(channel_id,discussion_person_id) SELECT c.id,account.id FROM discussion_channels c,account WHERE c.key='C1'`, cardsKind, c.viewer)
	// An account at the provider counts only while the provider's member list is confirmed.
	if got := listed(c.viewer); got[0].Member || got[0].Channel != "" {
		t.Fatalf("a member by an unconfirmed list sees no name: %+v", got)
	}
	c.exec("UPDATE discussion_channels SET members_synced_at=now() WHERE key='C1'")
	for _, person := range []uuid.UUID{c.owner, c.viewer} {
		if got := listed(person); !got[0].Member || got[0].Channel != "design" || got[0].ChannelID == uuid.Nil {
			t.Fatalf("a member sees the channel's name: %+v", got)
		}
	}

	// Paused: who subscribed the item may no longer edit it, so nothing is posted until someone else takes it over.
	c.exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member')", c.project, c.stranger)
	c.exec("UPDATE project_members SET role='viewer' WHERE person_id=$1", c.owner)
	c.change("state", "")
	if got = send(); len(got.cards)+len(got.updates)+len(got.posts) != 0 || c.waiting() != 0 || !listed(c.owner)[0].Paused {
		t.Fatalf("a paused subscription posts nothing: %+v", got)
	}
	if err := s.TakeOver(ctx, c.owner, "TST", c.item, subscription); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("only who may edit the item takes it over: %v", err)
	}
	if err := s.TakeOver(ctx, c.stranger, "TST", c.item, subscription); err != nil {
		t.Fatal(err)
	}
	if got = send(); len(got.updates) != 1 || len(got.cards)+len(got.posts) != 0 || got.updates[0].SubscribedBy != "Robin" || listed(c.owner)[0].Paused {
		t.Fatalf("taking over keeps the card and brings it up to date: %+v", got)
	}
	c.exec("UPDATE project_members SET role='admin' WHERE person_id=$1", c.owner)

	// The provider's own report of a message and kam's entry are one row, whichever is stored first.
	c.exec("INSERT INTO discussion_messages(channel_id,key,thread_key,text,sent_at) SELECT id,$1,$2,'as the provider sent it',now() FROM discussion_channels WHERE key='C1'",
		fmt.Sprintf("300.%d", cardsKeys+1), card)
	c.change("assignee", "")
	send()
	if got := text("SELECT string_agg(text,'|') FROM discussion_messages WHERE key=$1 AND item_id=$2", fmt.Sprintf("300.%d", cardsKeys), c.item); got != "Casey removed the assignee" {
		t.Fatalf("the reported message becomes the entry: %q", got)
	}
	c.exec("INSERT INTO discussion_messages(channel_id,key,thread_key,text,sent_at) SELECT id,$1,$1,'as the provider sent it',now() FROM discussion_channels WHERE key='C1' ON CONFLICT (channel_id,key) DO NOTHING", card)
	if c.count("SELECT count(*) FROM discussion_messages WHERE key=$1 AND item_id=$2", card, c.item) != 1 {
		t.Fatal("a report that comes after the entry adds no row")
	}

	// Stopped: the provider can no longer post there. Nothing waits until someone subscribes the item again.
	cardsDelivery = discussion.Gone
	c.change("state", "")
	send()
	cardsDelivery = discussion.Delivered
	if got := listed(c.owner); got[0].StoppedAt.IsZero() {
		t.Fatalf("the subscription shows as stopped: %+v", got)
	}
	c.change("state", "")
	if c.waiting() != 0 {
		t.Fatal("nothing waits for a stopped subscription")
	}
	if added, err := c.as(c.owner).Subscribe(ctx, c.item, host.DiscussionPlace{Channel: "C1"}, true); err != nil || !added {
		t.Fatalf("subscribing again starts it: %v %v", added, err)
	}
	if got = send(); len(got.cards) != 1 || !listed(c.owner)[0].StoppedAt.IsZero() {
		t.Fatalf("it gets a new card: %+v", got)
	}
	if added, err := c.as(c.owner).Subscribe(ctx, c.item, host.DiscussionPlace{Channel: "C1"}, true); err != nil || added || c.waiting() != 0 {
		t.Fatalf("a subscription that is on stays as it is: %v %v", added, err)
	}
	if found, err := c.as(c.viewer).SubscribedItems(ctx, "C1"); err != nil || len(found) != 1 || found[0].Number != 1 || found[0].CanEdit {
		t.Fatalf("the channel's items for who may read them: %v %+v", err, found)
	}
	if found, _ := c.as(uuid.New()).SubscribedItems(ctx, "C1"); len(found) != 0 {
		t.Fatal("nobody else sees the channel's items")
	}

	// Removing it says so under the card, and takes what waits along.
	card = text("SELECT card_key FROM item_subscriptions WHERE item_id=$1", c.item)
	c.change("state", "")
	if err := s.RemoveSubscription(ctx, c.viewer, "TST", c.item, subscription); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a viewer may not remove it: %v", err)
	}
	cardsSeen = cardsCalls{}
	if err := s.RemoveSubscription(ctx, c.owner, "TST", c.item, subscription); err != nil {
		t.Fatal(err)
	}
	if len(cardsSeen.notices) != 1 || cardsSeen.noticed[0] != (host.DiscussionPlace{Channel: "C1", Thread: card}) || cardsSeen.notices[0].On || cardsSeen.notices[0].ActorName != "Casey" || cardsSeen.notices[0].Number != 1 {
		t.Fatalf("the notice goes under the card: %+v", cardsSeen)
	}
	if c.waiting()+len(listed(c.owner)) != 0 || c.count("SELECT count(*) FROM discussion_messages WHERE item_id=$1", c.item) == 0 {
		t.Fatal("the subscription and what waited are gone, and the entries stay")
	}

	// The item's tab has one entry for a place, whether the item is linked to it, posts its changes there or both.
	places := func(person uuid.UUID) []discussions.ItemPlace {
		t.Helper()
		answer, err := s.ItemPlaces(ctx, person, "TST", c.item)
		if err != nil || !slices.Contains(answer.Connected, cardsKind) {
			t.Fatalf("the places of the item: %v %+v", err, answer)
		}
		return answer.Places
	}
	if err := s.AddSubscription(ctx, c.owner, "TST", c.item, design); err != nil {
		t.Fatal(err)
	}
	thread := host.DiscussionPlace{Channel: "C1", Thread: "500.0"}
	for _, place := range []host.DiscussionPlace{thread, {Channel: "C1", Thread: "500.0", Message: "500.4"}, {Channel: "C1", Thread: "600.0"}} {
		if _, err := c.as(c.owner).Link(ctx, c.item, place, place == thread); err != nil {
			t.Fatal(err)
		}
	}
	c.exec("INSERT INTO discussion_members(channel_id,person_id) SELECT id,$1 FROM discussion_channels WHERE key='C1' ON CONFLICT DO NOTHING", c.owner)
	c.exec("INSERT INTO discussion_messages(channel_id,key,thread_key,text,sent_at) SELECT id,x,'500.0','said',now() FROM discussion_channels,unnest(ARRAY['500.0','500.1','500.2']) x WHERE key='C1'")
	got3 := places(c.owner)
	if len(got3) != 3 {
		t.Fatalf("a channel and two threads are three entries, a message linked in a thread none of its own: %+v", got3)
	}
	byThread := map[string]discussions.ItemPlace{}
	for _, place := range got3 {
		byThread[place.Thread] = place
	}
	if one := byThread[""]; one.Kind != "channel" || !one.Member || one.ChannelName != "design" || one.ChannelKey != "C1" || one.LinkID != nil || one.SubscriptionID == nil ||
		!one.Updates || !one.Comments || one.LinkedBy != "Casey" || one.Synced || !one.Connected || one.Archived || one.Sync == nil || *one.Sync != discussions.SyncThread {
		t.Fatalf("the channel the item posts its changes in: %+v", one)
	}
	if one := byThread["500.0"]; one.Kind != "thread" || one.LinkID == nil || one.SubscriptionID == nil || !one.Updates || one.Comments || !one.Synced || !one.Importing ||
		one.Messages != 3 || one.StartedAt == nil || one.LinkedBy != "Casey" {
		t.Fatalf("a thread that is linked and gets the updates is one entry: %+v", one)
	}
	if one := byThread["600.0"]; one.LinkID == nil || one.SubscriptionID != nil || one.Updates || one.Messages != 0 || one.StartedAt != nil {
		t.Fatalf("a thread that is only linked: %+v", one)
	}
	if count := c.count("SELECT count(*) FROM (SELECT channel_id,thread_key FROM item_subscriptions WHERE item_id=$1 UNION SELECT channel_id,thread_key FROM item_discussion_links WHERE item_id=$1) x", c.item); count != len(got3) {
		t.Fatalf("the tab counts its entries: %d", count)
	}
	// Who reads the item and is not in the channel learns that the places are there, and nothing of the channel.
	c.exec("DELETE FROM discussion_members m USING discussion_channels c WHERE c.id=m.channel_id AND c.key='C1' AND m.person_id IS DISTINCT FROM $1", c.owner)
	for _, one := range places(c.viewer) {
		if one.Member || one.ChannelName != "" || one.ChannelKey != "" || one.ChannelID != nil || one.Thread != "" || one.URL != "" || one.Messages != 0 || one.StartedAt != nil || one.Synced || one.Sync != nil {
			t.Fatalf("someone outside the channel learns only that a place is there: %+v", one)
		}
	}
	if _, err := s.ItemPlaces(ctx, uuid.New(), "TST", c.item); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("who may not read the item sees none of its places: %v", err)
	}
}
