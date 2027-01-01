package database

import (
	"errors"
	"testing"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/core/discussions"
)

// The import brings in earlier messages a page a round, waits when the provider asks, and stops at its limits. The
// upkeep removes what is older than a channel keeps, and takes what the provider says of each channel.
func TestDiscussionJobs(t *testing.T) {
	c := newSyncTest(t, "DISCUSSION_JOBS")
	ctx := t.Context()
	s := c.service
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	round := func() bool {
		t.Helper()
		worked, err := s.Import(ctx)
		must(err)
		return worked
	}
	stored := func() int {
		return c.count("SELECT count(*) FROM discussion_messages WHERE channel_id=$1", c.channel)
	}
	waits := func(where string) bool {
		return c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND "+where, c.channel) == 1
	}

	// Nothing waits: the default is to start fresh.
	if round() || len(syncFake.asked) != 0 {
		t.Fatal("a channel that brings nothing in asks its provider for nothing")
	}
	must(s.SetSync(ctx, c.manager, c.channel, discussions.Settings{Sync: discussions.SyncChannel, ImportDays: 30}))
	if len(syncFake.asked) != 0 {
		t.Fatal("the request that saves the settings does not bring messages in")
	}
	syncFake.pages = map[string]discussion.Page{
		"|":   {Messages: []host.DiscussionMessage{message("100.1", "", "U1", "first", 1), message("100.2", "100.1", "U1", "a reply", 2)}, Cursor: "p2"},
		"|p2": {Wait: 90 * time.Second},
	}
	if !round() || stored() != 2 || !waits("import_cursor='p2' AND import_due_at<=now()") {
		t.Fatal("a round stores one page and keeps its cursor")
	}
	if since := time.Since(syncFake.since[0]); since < 29*24*time.Hour || since > 31*24*time.Hour {
		t.Fatalf("the provider is asked for the days the channel brings in: %s", since)
	}
	// The provider asks to wait: the same page is asked for again, later.
	if !round() || !waits("import_cursor='p2' AND import_due_at>now()+interval '80 seconds' AND import_due_at<now()+interval '100 seconds'") {
		t.Fatal("a wait moves the next page on and keeps the cursor")
	}
	if round() {
		t.Fatal("nothing is brought in while the channel waits")
	}
	// A provider that fails leaves the channel claimed for a while, to try again.
	c.exec("UPDATE discussion_channels SET import_due_at=now() WHERE id=$1", c.channel)
	syncFake.historyErr = errors.New("the provider is down")
	if _, err := s.Import(ctx); err == nil || !waits("import_cursor='p2' AND import_due_at>now()+interval '4 minutes'") {
		t.Fatalf("a failed page is tried again later: %v", err)
	}
	syncFake.historyErr = nil
	// A provider that is not connected is not asked.
	c.exec("UPDATE discussion_channels SET import_due_at=now() WHERE id=$1", c.channel)
	syncFake.connected = false
	asked := len(syncFake.asked)
	if !round() || len(syncFake.asked) != asked {
		t.Fatal("a disconnected provider is not asked")
	}
	syncFake.connected = true
	// The last page ends the import.
	c.exec("UPDATE discussion_channels SET import_due_at=now() WHERE id=$1", c.channel)
	syncFake.pages["|p2"] = discussion.Page{Messages: []host.DiscussionMessage{message("90.1", "", "U1", "the oldest", 0)}}
	if !round() || stored() != 3 || !waits("import_cursor IS NULL AND import_due_at IS NULL") {
		t.Fatal("the last page ends the import")
	}

	// Brought in again, a message that is here takes the text the provider gives now, and an entry about a work item
	// keeps its own.
	c.exec("UPDATE discussion_messages SET item_id=$2,text='TST-1 Fix login' WHERE channel_id=$1 AND key='100.2'", c.channel, c.item)
	must(s.SetSync(ctx, c.manager, c.channel, discussions.Settings{Sync: discussions.SyncChannel, ImportDays: 30}))
	syncFake.pages = map[string]discussion.Page{"|": {Messages: []host.DiscussionMessage{message("100.1", "", "U1", "**first**", 1), message("100.2", "100.1", "U1", "the card as the provider words it", 2)}}}
	if !round() || stored() != 3 || !waits("import_cursor IS NULL AND import_due_at IS NULL") ||
		c.count("SELECT count(*) FROM discussion_messages WHERE channel_id=$1 AND (key='100.1' AND text='**first**' OR key='100.2' AND text='TST-1 Fix login')", c.channel) != 2 {
		t.Fatal("an import that runs again replaces the text of the messages that are here, but of kam's own entries")
	}
	c.exec("UPDATE discussion_messages SET item_id=NULL WHERE channel_id=$1", c.channel)
	syncFake.pages = map[string]discussion.Page{}

	// At 20,000 stored messages the import stops, whatever the provider still has.
	c.exec("INSERT INTO discussion_messages(channel_id,key,thread_key,text,sent_at) SELECT $1,'bulk.'||n,'bulk.'||n,'bulk',now() FROM generate_series(1,19996) n", c.channel)
	c.exec("UPDATE discussion_channels SET import_due_at=now(),import_cursor=NULL WHERE id=$1", c.channel)
	syncFake.pages["|"] = discussion.Page{Messages: []host.DiscussionMessage{message("80.1", "", "U1", "one more", 0)}, Cursor: "more"}
	if !round() || stored() != 20000 || !waits("import_cursor IS NULL AND import_due_at IS NULL") {
		t.Fatalf("the import stops at its limit: %d stored", stored())
	}
	c.exec("DELETE FROM discussion_messages WHERE text='bulk'")
	// A channel that no longer stores everything stops bringing in, without asking.
	c.exec("UPDATE discussion_channels SET import_due_at=now(),import_cursor='p2',sync='thread' WHERE id=$1", c.channel)
	asked = len(syncFake.asked)
	if !round() || len(syncFake.asked) != asked || !waits("import_cursor IS NULL AND import_due_at IS NULL") {
		t.Fatal("an import ends when the channel is no longer stored whole")
	}

	// A synced thread is brought in whole, however old.
	must(c.links.SetPerson(ctx, account("U1", "casey.slack"), owned(c.owner)))
	must(c.links.SetMembers(ctx, "C1", []host.DiscussionPerson{account("U1", "")}))
	place := host.DiscussionPlace{Channel: "C1", Thread: "800.0"}
	if _, err := c.as(c.owner).Link(ctx, c.item, place, false); err != nil {
		t.Fatal(err)
	}
	must(s.SetLinkSynced(ctx, c.owner, "TST", c.item, c.link(), true))
	syncFake.pages = map[string]discussion.Page{
		"800.0|":   {Messages: []host.DiscussionMessage{message("800.0", "800.0", "U1", "the thread starts", 5)}, Cursor: "t2"},
		"800.0|t2": {Messages: []host.DiscussionMessage{message("800.1", "800.0", "U1", "and goes on", 6)}},
	}
	if !round() || !round() || c.count("SELECT count(*) FROM discussion_messages WHERE thread_key='800.0'") != 2 ||
		c.count("SELECT count(*) FROM item_discussion_links WHERE import_due_at IS NOT NULL OR import_cursor IS NOT NULL") != 0 {
		t.Fatal("a synced thread is brought in to its end")
	}
	if !syncFake.since[len(syncFake.since)-1].IsZero() {
		t.Fatal("a thread is asked for from its start")
	}

	// A channel whose members were never read gets them without waiting for the hour.
	c.exec("INSERT INTO discussion_channels(kind,source,key) VALUES ('external',$1,'C7')", syncKind)
	syncFake.members = []host.DiscussionPerson{account("U1", "Casey at the provider"), account("U9", "Sam Guest")}
	if !round() || c.count("SELECT count(*) FROM discussion_channels c JOIN discussion_members m ON m.channel_id=c.id WHERE c.key='C7' AND c.members_synced_at IS NOT NULL AND c.name='planning' AND c.workspace='W1'") != 2 {
		t.Fatal("a new channel gets its name, workspace and members from the provider")
	}
	if round() {
		t.Fatal("then nothing is left to do")
	}

	// Upkeep: messages older than the channel keeps go, kam's own entries no sooner than others.
	c.exec("DELETE FROM discussion_messages")
	c.exec("UPDATE discussion_channels SET keep_days=30,sync='channel' WHERE id=$1", c.channel)
	c.exec(`INSERT INTO discussion_messages(channel_id,key,thread_key,item_id,text,sent_at) VALUES
 ($1,'1','1',NULL,'old',now()-interval '31 days'),($1,'2','2',$2,'an old entry',now()-interval '31 days'),
 ($1,'3','3',NULL,'new',now()-interval '29 days'),($1,'4','4',$2,'a new entry',now()-interval '29 days'),
 ((SELECT id FROM discussion_channels WHERE key='C7'),'5','5',NULL,'kept always',now()-interval '900 days')`, c.channel, c.item)
	syncFake.channel = discussion.Channel{Workspace: "W1", Name: "planning-2027", Unreachable: true}
	syncFake.members = []host.DiscussionPerson{account("U9", "Sam Guest")}
	c.exec("UPDATE discussion_channels SET members_synced_at=now()-interval '2 days' WHERE id=$1", c.channel)
	must(s.Upkeep(ctx))
	if c.count("SELECT count(*) FROM discussion_messages WHERE text IN ('new','a new entry','kept always')") != 3 || c.count("SELECT count(*) FROM discussion_messages") != 3 {
		t.Fatal("only what is older than its channel keeps is removed")
	}
	// And each channel takes what its provider says now.
	if !waits("name='planning-2027' AND unreachable_at IS NOT NULL AND members_synced_at>now()-interval '1 minute'") ||
		c.count("SELECT count(*) FROM discussion_members m JOIN discussion_people p ON p.id=m.discussion_person_id WHERE m.channel_id=$1 AND p.key='U9'", c.channel) != 1 ||
		c.count("SELECT count(*) FROM discussion_members WHERE channel_id=$1", c.channel) != 1 {
		t.Fatal("the upkeep takes the channel's name, reach and members from the provider")
	}
	syncFake.channel.Unreachable = false
	must(s.Upkeep(ctx))
	if !waits("unreachable_at IS NULL") {
		t.Fatal("a channel the provider reaches again says so")
	}
	// An archived channel and a disconnected provider are left as they are.
	must(s.Archive(ctx, c.manager, c.channel))
	syncFake.channel.Name = "renamed"
	must(s.Upkeep(ctx))
	if !waits("name='planning-2027'") {
		t.Fatal("an archived channel is not read from the provider")
	}
}
