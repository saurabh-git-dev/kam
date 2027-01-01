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
	"github.com/jackc/pgx/v5/pgtype"
)

// Someone who manages discussions adds a channel the provider reaches, changes what it stores, archives it and
// brings it back.
func TestDiscussionChannels(t *testing.T) {
	c := newSyncTest(t, "DISCUSSION_CHANNELS")
	ctx := t.Context()
	s := c.service
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	refused := func(err error, why string) {
		t.Helper()
		var refusal support.Refusal
		if !errors.As(err, &refusal) {
			t.Fatalf("%s: %v", why, err)
		}
	}
	whole := discussions.Settings{Sync: discussions.SyncChannel, ImportDays: 30}

	// The settings take only the choices the page offers.
	days := int32(7)
	for _, wrong := range []discussions.Settings{{Sync: "all"}, {Sync: discussions.SyncOff, KeepDays: &days}, {Sync: discussions.SyncChannel, ImportDays: 7}} {
		if field, _ := wrong.Check(); field == "" {
			t.Fatalf("%+v is no valid choice", wrong)
		}
	}
	if field, detail := whole.Check(); field != "" {
		t.Fatal(detail)
	}

	// Adding needs the right, a connected provider and a channel the provider reaches.
	if _, err := s.AddChannel(ctx, c.owner, syncKind, "C2", whole); !errors.Is(err, discussions.ErrNotFound) {
		t.Fatalf("only who manages discussions adds a channel: %v", err)
	}
	syncFake.channel = discussion.Channel{Workspace: "W1", Name: "design", Unreachable: true}
	_, err := s.AddChannel(ctx, c.manager, syncKind, "C2", whole)
	refused(err, "a channel the provider does not reach is refused")
	syncFake.connected = false
	_, err = s.AddChannel(ctx, c.manager, syncKind, "C2", whole)
	refused(err, "a provider that is not connected is refused")
	syncFake.connected, syncFake.channel.Unreachable = true, false
	if c.count("SELECT count(*) FROM discussion_channels WHERE key='C2'") != 0 {
		t.Fatal("a refused channel leaves no row")
	}
	// The provider's members are read at once, so that they read the channel from the start.
	must(c.links.SetPerson(ctx, account("U1", "casey.slack"), owned(c.owner)))
	syncFake.members = []host.DiscussionPerson{account("U1", "casey.slack")}
	added, err := s.AddChannel(ctx, c.manager, syncKind, "C2", whole)
	must(err)
	details, err := s.Channel(ctx, c.owner, added)
	must(err)
	if details.Name != "design" || details.Sync != discussions.SyncChannel || !details.Importing || details.ImportDays != 30 || !details.Member || details.Members != 1 ||
		!details.Connected || details.MembersStale || len(syncFake.notices) != 1 || syncFake.notices[0] != (host.DiscussionPlace{Channel: "C2"}) {
		t.Fatalf("the added channel has the provider's name and members, waits for its import and was announced: %+v %+v", details, syncFake.notices)
	}
	if c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND workspace='W1' AND created_by=$2", added, c.manager) != 1 {
		t.Fatal("the channel is of the provider's workspace")
	}
	// Adding it again changes the one that is there.
	again, err := s.AddChannel(ctx, c.manager, syncKind, "C2", discussions.Settings{Sync: discussions.SyncThread, KeepDays: ptr(int32(90))})
	must(err)
	if again != added || c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND sync='thread' AND keep_days=90 AND import_due_at IS NULL", added) != 1 {
		t.Fatal("a channel that is here takes the settings, and no longer waits for an import")
	}
	// The whole channel again: saving with no days leaves the import as it is, and days bring them in again.
	must(s.SetSync(ctx, c.manager, added, whole))
	c.exec("UPDATE discussion_channels SET import_due_at=NULL,import_cursor='x' WHERE id=$1", added)
	must(s.SetSync(ctx, c.manager, added, discussions.Settings{Sync: discussions.SyncChannel}))
	if c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND import_due_at IS NULL AND import_cursor='x' AND import_days=30", added) != 1 {
		t.Fatal("saving with no days to bring in starts no import")
	}
	must(s.SetSync(ctx, c.manager, added, whole))
	if c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND import_due_at IS NOT NULL AND import_cursor IS NULL", added) != 1 {
		t.Fatal("asking for the same days again brings them in again")
	}
	// Storing the whole channel needs the provider to reach it; the refusal changes nothing.
	must(s.SetSync(ctx, c.manager, added, discussions.Settings{Sync: discussions.SyncOff}))
	syncFake.channel.Unreachable = true
	refused(s.SetSync(ctx, c.manager, added, whole), "the app must be in the channel to store it")
	if c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND sync='off'", added) != 1 {
		t.Fatal("a refused change leaves the channel as it was")
	}
	syncFake.channel.Unreachable = false

	// The places to add are the provider's channels that are not here: none while the provider cannot list them.
	if places, err := s.Places(ctx, c.manager); err != nil || len(places) != 0 {
		t.Fatalf("a provider that lists no channels offers none: %v %+v", err, places)
	}

	// Archiving: read-only, sync off, the item stays subscribed there, and the messages stay for the same members.
	must(s.SetSync(ctx, c.manager, added, whole))
	must(c.links.SaveMessages(ctx, "C2", []host.DiscussionMessage{message("100.1", "", "U1", "kept after archiving", 1)}))
	place := host.DiscussionPlace{Channel: "C2", Thread: "100.1"}
	if _, err := c.as(c.owner).Link(ctx, c.item, place, true); err != nil {
		t.Fatal(err)
	}
	c.change("state", "")
	if err := s.Archive(ctx, c.owner, added); !errors.Is(err, discussions.ErrNotFound) {
		t.Fatalf("only who manages discussions archives: %v", err)
	}
	must(s.Archive(ctx, c.manager, added))
	details, err = s.Channel(ctx, c.owner, added)
	must(err)
	if !details.Archived || details.Sync != discussions.SyncOff || details.Importing || details.Messages != 1 || !details.Member {
		t.Fatalf("an archived channel is off and keeps its messages and members: %+v", details)
	}
	if c.count("SELECT count(*) FROM item_subscriptions WHERE channel_id=$1 AND stopped_at IS NULL", added) != 1 || c.waiting() != 0 {
		t.Fatal("archiving leaves the updates on and drops what waits")
	}
	if synced, _ := c.links.Synced(ctx, "C2", "100.1"); synced {
		t.Fatal("nothing is stored from an archived channel")
	}
	// A stale list does not close an archived channel: its members are frozen.
	c.exec("UPDATE discussion_channels SET members_synced_at=now()-interval '3 days' WHERE id=$1", added)
	if got, _, _ := s.Messages(ctx, c.owner, added, nil); len(got) != 1 {
		t.Fatal("the last known members keep reading an archived channel")
	}

	// Something of the channel linked while it is archived by hand goes to that same row: the provider still
	// reaches the channel. Nothing is posted there, so the item is not subscribed, and a comment is not shared.
	other := host.DiscussionPlace{Channel: "C2", Thread: "200.1"}
	if linked, err := c.as(c.owner).Link(ctx, c.item, other, true); err != nil || !linked {
		t.Fatalf("a link into an archived channel: %v %v", linked, err)
	}
	if c.count("SELECT count(*) FROM discussion_channels WHERE key='C2'") != 1 || c.count("SELECT count(*) FROM item_discussion_links WHERE channel_id=$1", added) != 2 {
		t.Fatal("a link into a channel archived by hand makes no second row for it")
	}
	if found, err := c.as(c.owner).LinkedItems(ctx, other); err != nil || len(found) != 1 {
		t.Fatalf("the link into an archived channel is found by its place: %v %+v", err, found)
	}
	_, err = c.as(c.viewer).Subscribe(ctx, c.item, host.DiscussionPlace{Channel: "C2"}, false)
	if !errors.Is(err, pgx.ErrNoRows) || c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND archived_at IS NOT NULL", added) != 1 {
		t.Fatalf("someone who may not edit the item does not bring the channel back: %v", err)
	}
	if c.count("SELECT count(*) FROM item_subscriptions WHERE channel_id=$1", added) != 1 || c.waiting() != 0 {
		t.Fatal("a thread linked in an archived channel is not subscribed")
	}
	// Archived, the channel is offered again, as the one that comes back.
	syncFake.places = []discussion.Channel{{Workspace: "W1", Key: "C2", Name: "design"}, {Workspace: "W1", Key: "C9", Name: "new"}}
	places, err := s.Places(ctx, c.manager)
	must(err)
	if len(places) != 2 || places[0].ArchivedID == nil || *places[0].ArchivedID != added || places[1].ArchivedID != nil {
		t.Fatalf("an archived channel the provider reaches is offered as that one: %+v", places)
	}
	syncFake.places[0].Workspace = "W2"
	if places, err = s.Places(ctx, c.manager); err != nil || places[0].ArchivedID != nil {
		t.Fatalf("a channel of another workspace is not the archived one: %v %+v", err, places)
	}
	syncFake.places = nil
	// It comes back only in the workspace it was in.
	syncFake.channel.Workspace = "W2"
	refused(s.SetSync(ctx, c.manager, added, whole), "another workspace does not bring it back")
	syncFake.channel.Workspace = "W1"
	must(s.SetSync(ctx, c.manager, added, discussions.Settings{Sync: discussions.SyncThread}))
	details, _ = s.Channel(ctx, c.owner, added)
	if details.Archived || details.Sync != discussions.SyncThread || details.Messages != 1 {
		t.Fatalf("turning sync on brings it back with its messages: %+v", details)
	}
	if c.count("SELECT count(*) FROM discussion_channels WHERE key='C2'") != 1 || c.count("SELECT count(*) FROM item_discussion_links WHERE channel_id=$1", added) != 2 {
		t.Fatal("one row is left for the channel, with every link")
	}

	// Keep days can change on an archived channel without bringing it back.
	must(s.Archive(ctx, c.manager, added))
	must(s.SetSync(ctx, c.manager, added, discussions.Settings{Sync: discussions.SyncOff, KeepDays: ptr(int32(30))}))
	if c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND archived_at IS NOT NULL AND keep_days=30", added) != 1 {
		t.Fatal("an archived channel stays archived while sync stays off")
	}
	// Adding the archived channel again brings it back, whatever it stores.
	back, err := s.AddChannel(ctx, c.manager, syncKind, "C2", discussions.Settings{Sync: discussions.SyncOff})
	must(err)
	if back != added || c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND archived_at IS NULL", added) != 1 {
		t.Fatal("adding an archived channel of the same workspace brings that one back")
	}
	if _, err := s.Channel(ctx, c.manager, uuid.New()); !errors.Is(err, discussions.ErrNotFound) {
		t.Fatalf("a channel that is not there: %v", err)
	}

	// The provider is removed, or its workspace replaced: a channel with stored messages is archived with its links
	// to work items, and one without goes with its links and subscriptions.
	must(s.SetSync(ctx, c.manager, added, whole))
	must(c.links.SetPerson(ctx, account("U7", "Jordan there"), pgtype.UUID{Bytes: c.viewer, Valid: true}))
	must(c.links.SetMembers(ctx, "C2", []host.DiscussionPerson{account("U1", "casey.slack"), account("U7", "Jordan there")}))
	if _, err := c.as(c.owner).Subscribe(ctx, c.item, host.DiscussionPlace{Channel: "C2"}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := c.as(c.owner).Link(ctx, c.item, host.DiscussionPlace{Channel: "C5", Thread: "1.1"}, true); err != nil {
		t.Fatal(err)
	}
	must(c.links.Archive(ctx))
	if c.count("SELECT count(*) FROM discussion_channels WHERE source=$1", syncKind) != c.count("SELECT count(DISTINCT channel_id) FROM discussion_messages") ||
		c.count("SELECT count(*) FROM discussion_channels WHERE key='C5'") != 0 {
		t.Fatal("a channel without stored messages goes with its provider")
	}
	if c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND archived_at IS NOT NULL AND unreachable_at IS NOT NULL AND sync='off' AND import_due_at IS NULL", added) != 1 ||
		c.count("SELECT count(*) FROM item_discussion_links WHERE channel_id=$1", added) != 2 {
		t.Fatal("a channel with stored messages is archived with its links")
	}
	if c.count("SELECT count(*) FROM item_subscriptions WHERE channel_id=$1 AND stopped_at IS NULL", added) != 2 || c.waiting() != 0 ||
		c.count("SELECT count(*) FROM item_subscriptions s JOIN discussion_channels x ON x.id=s.channel_id WHERE x.key='C5'") != 0 {
		t.Fatal("the updates of a provider that was removed stay on where the channel stays, and nothing waits")
	}
	// Its members are frozen: who was a member through a linked account, or was added in kam, goes on reading, also
	// after they link an account of the workspace that replaced it. Nobody else reads it.
	must(c.links.SetPerson(ctx, host.DiscussionPerson{Workspace: "W2", Key: "U70", Kind: host.DiscussionPersonKind, Name: "Jordan"}, pgtype.UUID{Bytes: c.viewer, Valid: true}))
	c.exec("UPDATE discussion_channels SET members_synced_at=now()-interval '3 days' WHERE id=$1", added)
	for person, reads := range map[uuid.UUID]int{c.viewer: 1, c.owner: 1, c.stranger: 0} {
		if got, _, err := s.Messages(ctx, person, added, nil); err != nil || len(got) != reads {
			t.Fatalf("%d threads read in a channel archived with its provider, not %d: %v", len(got), reads, err)
		}
	}
	// A place of the same key in the workspace connected now is another channel: a link there has its own row.
	if _, err := c.as(c.owner).Link(ctx, c.item, host.DiscussionPlace{Channel: "C2", Thread: "300.1"}, false); err != nil {
		t.Fatal(err)
	}
	if c.count("SELECT count(*) FROM discussion_channels WHERE key='C2' AND archived_at IS NULL") != 1 ||
		c.count("SELECT count(*) FROM item_discussion_links WHERE channel_id=$1", added) != 2 {
		t.Fatal("a channel archived with its workspace takes no new link")
	}
	// Another workspace does not bring it back; the same one does, with what was linked meanwhile.
	syncFake.channel.Workspace = "W2"
	refused(s.SetSync(ctx, c.manager, added, whole), "another workspace does not bring back a channel archived with its provider")
	syncFake.channel.Workspace = "W1"
	must(s.SetSync(ctx, c.manager, added, whole))
	if c.count("SELECT count(*) FROM discussion_channels WHERE key='C2'") != 1 ||
		c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND archived_at IS NULL AND unreachable_at IS NULL AND sync='channel'", added) != 1 ||
		c.count("SELECT count(*) FROM item_discussion_links WHERE channel_id=$1", added) != 3 {
		t.Fatal("the same workspace connected again brings the channel back as one row")
	}
}

func ptr[T any](v T) *T { return &v }
