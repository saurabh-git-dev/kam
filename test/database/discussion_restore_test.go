package database

import (
	"errors"
	"testing"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/core/discussions"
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

	// A thread's link brings its channel back too, unless another workspace is connected or the app is not in it.
	if _, err := c.as(c.owner).Link(ctx, c.item, host.DiscussionPlace{Channel: "C1", Thread: "100.1"}, true); err != nil {
		t.Fatal(err)
	}
	state("C1", discussions.SyncThread, false, "a linked thread is synced")
	thread := discussions.NewSubscription{LinkID: c.link()}
	must(s.Archive(ctx, c.manager, c.channel))
	if err := s.AddSubscription(ctx, c.viewer, "TST", c.item, thread); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("someone who may not edit the item does not restore the thread's channel: %v", err)
	}
	var refusal support.Refusal
	syncFake.channel.Workspace = "W2"
	if err := s.AddSubscription(ctx, c.owner, "TST", c.item, thread); !errors.As(err, &refusal) {
		t.Fatalf("another workspace does not bring it back: %v", err)
	}
	syncFake.channel = discussion.Channel{Workspace: "W1", Name: "planning", Unreachable: true}
	if err := s.AddSubscription(ctx, c.owner, "TST", c.item, thread); !errors.As(err, &refusal) {
		t.Fatalf("a channel the app is not in does not come back: %v", err)
	}
	state("C1", discussions.SyncOff, true, "a refused restore leaves the channel archived")
	syncFake.channel.Unreachable = false
	must(s.AddSubscription(ctx, c.owner, "TST", c.item, thread))
	if state("C1", discussions.SyncOff, false, "the thread's channel comes back with its sync off"); posting("C1") != 1 {
		t.Fatal("only the updates of that place are on again")
	}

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
	if state("C1", discussions.SyncThread, false, "the channel comes back as one row that keeps what the newer one kept"); posting("C1") != 2 {
		t.Fatal("the item's updates and those that were on already are on")
	}
	if got := c.texts(c.owner); len(got) != 1 {
		t.Fatalf("its messages are there: %v", got)
	}
}
