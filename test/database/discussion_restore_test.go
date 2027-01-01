package database

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/core/discussions"
	"kam/internal/database/migration"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Linking an item to a channel never changes what the channel keeps, and brings an archived one back with its sync
// off, by someone who may edit the item and does not manage discussions.
func TestDiscussionRestore(t *testing.T) {
	c := newSyncTest(t, "DISCUSSION_RESTORE")
	ctx := t.Context()
	s := c.service
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// state checks a channel's row: its sync, and whether it is archived.
	state := func(key, sync string, archived bool, why string) {
		t.Helper()
		if c.count("SELECT count(*) FROM discussion_channels WHERE key=$1", key) != 1 ||
			c.count("SELECT count(*) FROM discussion_channels WHERE key=$1 AND sync=$2 AND (archived_at IS NOT NULL)=$3", key, sync, archived) != 1 {
			t.Fatal(why)
		}
	}
	posting := func(key string) int {
		t.Helper()
		return c.count("SELECT count(*) FROM item_subscriptions s JOIN discussion_channels x ON x.id=s.channel_id WHERE x.key=$1 AND s.stopped_at IS NULL", key)
	}
	in := func(key string) discussions.NewSubscription {
		return discussions.NewSubscription{Source: syncKind, Channel: key}
	}
	t.Cleanup(func() { syncFake.places = nil })
	syncFake.places = []discussion.Channel{{Workspace: "W1", Key: "C1", Name: "planning"}, {Workspace: "W1", Key: "C2", Name: "design"}}

	// A channel kam does not have is made with its sync off, from the web app and from the chat service.
	must(s.AddSubscription(ctx, c.owner, "TST", c.item, in("C2")))
	state("C2", discussions.SyncOff, false, "a channel linked for updates is made with its sync off")
	if _, err := c.as(c.owner).Subscribe(ctx, c.item, host.DiscussionPlace{Channel: "C3"}, true); err != nil {
		t.Fatal(err)
	}
	state("C3", discussions.SyncOff, false, "the same from the chat service")

	// One kam has is only linked, whatever it keeps.
	for _, sync := range []string{discussions.SyncChannel, discussions.SyncThread, discussions.SyncOff} {
		c.exec("DELETE FROM item_subscriptions")
		c.exec("UPDATE discussion_channels SET sync=$1 WHERE key='C1'", sync)
		must(s.AddSubscription(ctx, c.owner, "TST", c.item, in("C1")))
		if state("C1", sync, false, "linking a channel leaves its sync as it is"); posting("C1") != 1 {
			t.Fatal("the item posts its changes there")
		}
	}

	// An archived one comes back with its sync off and its messages, for its members of now.
	must(c.links.SetPerson(ctx, account("U1", "casey.slack"), owned(c.owner)))
	syncFake.members = []host.DiscussionPerson{account("U1", "casey.slack")}
	c.exec("UPDATE discussion_channels SET sync='channel' WHERE key='C1'")
	must(c.links.SaveMessages(ctx, "C1", []host.DiscussionMessage{message("100.1", "", "U1", "kept", 1)}))
	must(s.Archive(ctx, c.manager, c.channel))
	if err := s.AddSubscription(ctx, c.viewer, "TST", c.item, in("C1")); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("someone who may not edit the item does not restore the channel: %v", err)
	}
	state("C1", discussions.SyncOff, true, "a refused link leaves the channel archived")
	must(s.AddSubscription(ctx, c.owner, "TST", c.item, in("C1")))
	if state("C1", discussions.SyncOff, false, "linking an archived channel brings it back with its sync off"); posting("C1") != 1 {
		t.Fatal("the updates of the item are on again")
	}
	if got := c.texts(c.owner); len(got) != 1 || got[0] != "kept" {
		t.Fatalf("a restored channel keeps its messages: %v", got)
	}

	// Archived, every link stays with its updates on, and nothing is posted. Restoring it posts the next change by
	// itself, and nothing of the time between.
	if _, err := c.as(c.owner).Link(ctx, c.item, host.DiscussionPlace{Channel: "C1", Thread: "100.1"}, true); err != nil {
		t.Fatal(err)
	}
	state("C1", discussions.SyncThread, false, "a linked thread is synced")
	// send posts what is due, and gives where a change was posted.
	send := func() []host.DiscussionPlace {
		t.Helper()
		c.exec("UPDATE discussion_posts SET due_at=now() WHERE sent_at IS NULL")
		syncFake.posted, syncFake.updated = nil, nil
		for {
			sent, err := s.SendPosts(ctx)
			must(err)
			if !sent {
				return syncFake.posted
			}
		}
	}
	both := func(why string) {
		t.Helper()
		c.change("state", "")
		if got := send(); len(got) != 2 || !slices.Contains(got, host.DiscussionPlace{Channel: "C1", Thread: "100.1"}) || !slices.Contains(got, host.DiscussionPlace{Channel: "C1", Thread: "900.1"}) {
			t.Fatalf("%s: %+v", why, got)
		}
	}
	both("the channel's card and the thread get the change")
	c.change("state", "")
	must(s.Archive(ctx, c.manager, c.channel))
	if posting("C1") != 2 || c.waiting() != 0 {
		t.Fatal("archiving leaves the updates on and drops what waits")
	}
	cards := syncFake.cards
	c.change("state", "")
	c.exec(addComment, c.item, c.owner, "Said meanwhile")
	if c.waiting() != 0 {
		t.Fatal("nothing waits for an archived channel")
	}
	if got := send(); len(got) != 0 || len(syncFake.updated) != 0 || syncFake.cards != cards {
		t.Fatalf("nothing is posted in an archived channel: %+v", got)
	}
	thread := discussions.PlaceOfItem{LinkID: c.link()}
	var itself discussions.PlaceOfItem
	if err := c.db.QueryRow(ctx, "SELECT id FROM item_subscriptions WHERE item_id=$1 AND channel_id=$2 AND thread_key=''", c.item, c.channel).Scan(&itself.SubscriptionID); err != nil {
		t.Fatal(err)
	}
	for _, person := range []uuid.UUID{c.viewer, c.stranger} {
		for _, place := range []discussions.PlaceOfItem{thread, itself} {
			if err := s.RestorePlace(ctx, person, "TST", c.item, place); !errors.Is(err, pgx.ErrNoRows) {
				t.Fatalf("someone who may not edit the item does not restore its channel: %v", err)
			}
		}
	}
	// Another workspace does not bring it back, nor does a channel the app is not in or the person cannot see.
	var refusal support.Refusal
	syncFake.channel.Workspace = "W2"
	if err := s.RestorePlace(ctx, c.owner, "TST", c.item, thread); !errors.As(err, &refusal) {
		t.Fatalf("another workspace does not bring it back: %v", err)
	}
	syncFake.channel = discussion.Channel{Workspace: "W1", Name: "planning", Unreachable: true}
	if err := s.RestorePlace(ctx, c.owner, "TST", c.item, thread); !errors.As(err, &refusal) {
		t.Fatalf("a channel the app is not in does not come back: %v", err)
	}
	syncFake.channel.Unreachable = false
	offered := syncFake.places
	syncFake.places = nil
	if err := s.RestorePlace(ctx, c.owner, "TST", c.item, itself); !errors.Is(err, discussions.ErrNoSuchPlace) {
		t.Fatalf("a channel the person cannot see does not come back: %v", err)
	}
	syncFake.places = offered
	state("C1", discussions.SyncOff, true, "a refused restore leaves the channel archived")
	for i, place := range []discussions.PlaceOfItem{thread, itself} {
		title := fmt.Sprintf("Fix login %d", i)
		c.exec("UPDATE work_items SET title=$1,state_id=(SELECT s.id FROM project_states s WHERE s.project_id=$2 ORDER BY s.position DESC LIMIT 1) WHERE id=$3", title, c.project, c.item)
		c.change("state", "")
		must(s.RestorePlace(ctx, c.owner, "TST", c.item, place))
		state("C1", discussions.SyncOff, false, "the channel comes back with its sync off")
		if got := send(); len(got) != 0 {
			t.Fatalf("what changed while it was archived is not posted: %+v", got)
		}
		var now string
		must(c.db.QueryRow(ctx, "SELECT s.name FROM work_items w JOIN project_states s ON s.id=w.state_id WHERE w.id=$1", c.item).Scan(&now))
		if cards := syncFake.updated; len(cards) != 1 || cards[0].Title != title || cards[0].State != now || len(cards[0].Recent) == 0 || syncFake.cards != 1 {
			t.Fatalf("the card is brought up to date once, in place: %+v", cards)
		}
		both("the next change is posted again, with no switch touched")
		must(s.Archive(ctx, c.manager, c.channel))
	}
	// Turning sync on brings it back the same way.
	must(s.SetSync(ctx, c.manager, c.channel, discussions.Settings{Sync: discussions.SyncThread}))
	if got := send(); len(got) != 0 || len(syncFake.updated) != 1 {
		t.Fatalf("the settings bring the card up to date too: %+v %+v", got, syncFake.updated)
	}
	both("the updates go on after the settings bring the channel back")
	c.exec("DELETE FROM item_subscriptions WHERE thread_key=''")

	// What archiving the channel, or turning its sync off, would stop: one item with a thread and a channel, and one
	// with the channel alone. Updates that stopped count no more.
	second := uuid.New()
	c.exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,project_id,3,'Second',state_id,created_by FROM work_items WHERE id=$2", second, c.item)
	counts := func(items, threads int64) {
		t.Helper()
		details, err := s.Channel(ctx, c.manager, c.channel)
		if must(err); details.LinkedItems != items || details.SyncedThreads != threads {
			t.Fatalf("want %d items and %d threads linked: %+v", items, threads, details)
		}
	}
	counts(1, 1)
	must(s.AddSubscription(ctx, c.owner, "TST", second, in("C1")))
	must(s.AddSubscription(ctx, c.owner, "TST", c.item, in("C1")))
	counts(2, 1)
	c.exec("UPDATE item_subscriptions SET stopped_at=now() WHERE item_id=$1", second)
	counts(1, 1)
	c.exec("DELETE FROM work_items WHERE id=$1", second)

	// Archived with its workspace, the links stay with their updates on and go on when it is restored.
	must(c.links.Archive(ctx))
	if posting("C1") != 2 {
		t.Fatal("the updates stay on when the workspace goes")
	}
	must(s.RestorePlace(ctx, c.owner, "TST", c.item, thread))
	both("the next change is posted once the workspace's channel is back")

	// Archived with its workspace, which is connected again: a row made for the channel meanwhile keeps its sync and
	// the updates that are on there, and one row is left.
	must(c.links.Archive(ctx))
	other := uuid.New()
	c.exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,project_id,2,'Other',state_id,created_by FROM work_items WHERE id=$2", other, c.item)
	c.exec("INSERT INTO item_subscriptions(item_id,channel_id,thread_key,subscribed_by,stopped_at) VALUES ($1,$2,'',$3,now())", other, c.channel, c.owner)
	if _, err := c.as(c.owner).Link(ctx, c.item, host.DiscussionPlace{Channel: "C1", Thread: "300.1"}, false); err != nil {
		t.Fatal(err)
	}
	c.exec("INSERT INTO item_subscriptions(item_id,channel_id,thread_key,subscribed_by) SELECT $1,id,'',$2 FROM discussion_channels WHERE key='C1' AND archived_at IS NULL", other, c.owner)
	must(s.AddSubscription(ctx, c.owner, "TST", c.item, in("C1")))
	if state("C1", discussions.SyncThread, false, "the channel comes back as one row that keeps what the newer one kept"); posting("C1") != 3 {
		t.Fatal("the item's updates and those that were on already are on")
	}
	if got := c.texts(c.owner); !slices.Contains(got, "kept") {
		t.Fatalf("its messages are there: %v", got)
	}

	// Updates that archiving stopped before it left them on are on again after the upgrade; one the provider stopped is not.
	must(s.Archive(ctx, c.manager, c.channel))
	for applied, err := migration.Applied(ctx, c.db); applied[len(applied)-1] != "core/0039"; applied, err = migration.Applied(ctx, c.db) {
		must(err)
		must(migration.Run(ctx, c.db, true))
	}
	if posting("C1") != 0 {
		t.Fatal("before the upgrade an archived channel's updates are stopped")
	}
	c.exec("UPDATE item_subscriptions SET stopped_at=now()-interval '1 day' WHERE item_id=$1", other)
	must(migration.Run(ctx, c.db, false))
	if posting("C1") == 0 || c.count("SELECT count(*) FROM item_subscriptions WHERE item_id=$1 AND stopped_at IS NULL", other) != 0 {
		t.Fatal("only the updates that archiving stopped are on again")
	}
}
