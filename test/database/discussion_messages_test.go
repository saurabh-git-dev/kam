package database

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"kam/internal/contracts/host"
	"kam/internal/core/discussions"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func owned(person uuid.UUID) pgtype.UUID { return pgtype.UUID{Bytes: person, Valid: true} }

// Only a member of a channel reads it, by the provider's list or added in kam, and nothing else opens it.
func TestDiscussionReaders(t *testing.T) {
	c := newSyncTest(t, "DISCUSSION_READERS")
	ctx := t.Context()
	s := c.service
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(c.links.SetPerson(ctx, account("U1", "casey.slack"), owned(c.owner)))
	must(c.links.SetMembers(ctx, "C1", []host.DiscussionPerson{account("U1", "casey.slack"), account("U9", "Sam Guest")}))
	must(c.links.SaveMessages(ctx, "C1", []host.DiscussionMessage{
		message("100.1", "100.1", "U9", "The deploy window moved to Friday", 1),
		message("100.2", "100.1", "U1", "Fine with me", 2),
	}))
	// reads says what a person gets of the channel by each way in.
	reads := func(person uuid.UUID) (listed bool, messages, found, thread int, member bool) {
		t.Helper()
		channels, err := s.Channels(ctx, person)
		must(err)
		for _, one := range channels {
			listed, member = true, one.Member
		}
		hits, err := s.Search(ctx, person, discussions.Search{Words: "deploy"})
		must(err)
		whole, err := s.Thread(ctx, person, c.channel, "100.1")
		must(err)
		return listed, len(c.texts(person)), len(hits), len(whole.Messages), member
	}
	closed := func(person uuid.UUID, why string) {
		t.Helper()
		if listed, messages, found, thread, _ := reads(person); listed || messages+found+thread != 0 {
			t.Fatalf("%s: listed %t, %d messages, %d found, %d of the thread", why, listed, messages, found, thread)
		}
		if _, err := s.Channel(ctx, person, c.channel); !errors.Is(err, discussions.ErrNotFound) {
			t.Fatalf("%s: the channel answers %v", why, err)
		}
		if _, err := s.Members(ctx, person, c.channel); !errors.Is(err, discussions.ErrNotFound) {
			t.Fatalf("%s: its members answer %v", why, err)
		}
	}
	open := func(person uuid.UUID, why string) {
		t.Helper()
		if listed, messages, found, thread, member := reads(person); !listed || !member || messages != 2 || found != 1 || thread != 2 {
			t.Fatalf("%s: listed %t as a member %t, %d messages, %d found, %d of the thread", why, listed, member, messages, found, thread)
		}
	}

	open(c.owner, "a member at the provider reads")
	closed(c.viewer, "someone who is not in the channel finds nothing")
	closed(c.stranger, "someone who is not in the channel finds nothing")

	// An author with no account of kam shows by the provider's name; one whose account is linked by their name in kam.
	threads, _, err := s.Messages(ctx, c.owner, c.channel, nil)
	must(err)
	first, second := threads[0].Messages[0], threads[0].Messages[1]
	if first.Author.Name != "Sam Guest" || first.Author.PersonID != nil || second.Author.Name != "Casey" || second.Author.PersonID == nil || *second.Author.PersonID != c.owner {
		t.Fatalf("authors: %+v %+v", first.Author, second.Author)
	}
	if first.URL != "https://chat.example.test/C1/100.1" {
		t.Fatalf("a message has its address at the provider: %q", first.URL)
	}
	// Linking the account later makes the earlier messages theirs, and opens the channel.
	must(c.links.SetPerson(ctx, account("U9", ""), owned(c.stranger)))
	open(c.stranger, "linking an account opens the channels it is in")
	threads, _, _ = s.Messages(ctx, c.owner, c.channel, nil)
	if got := threads[0].Messages[0].Author; got.Name != "Robin" || got.PersonID == nil {
		t.Fatalf("a linked account shows the person of kam: %+v", got)
	}
	// Unlinking keeps the name they had in kam, and closes the channel.
	must(c.links.SetPerson(ctx, account("U9", ""), pgtype.UUID{}))
	closed(c.stranger, "unlinking closes it")
	threads, _, _ = s.Messages(ctx, c.owner, c.channel, nil)
	if got := threads[0].Messages[0].Author; got.Name != "Robin" || got.PersonID != nil {
		t.Fatalf("an unlinked account keeps the name of kam: %+v", got)
	}
	if c.count("SELECT count(*) FROM discussion_people WHERE key='U9' AND person_name='Robin' AND name='Sam Guest' AND person_id IS NULL") != 1 {
		t.Fatal("the provider's name and the kept name of kam are separate")
	}
	// Linking again forgets the kept name.
	must(c.links.SetPerson(ctx, account("U9", ""), owned(c.stranger)))
	if c.count("SELECT count(*) FROM discussion_people WHERE key='U9' AND person_name IS NULL AND person_id IS NOT NULL") != 1 {
		t.Fatal("linking again clears the kept name")
	}
	// A person has one account at a provider: another one takes the link from the first.
	must(c.links.SetPerson(ctx, account("U8", "Robin Two"), owned(c.stranger)))
	closed(c.stranger, "the account they had before no longer counts")
	// Deleting the person keeps their name on the account.
	must(discussions.RemovePerson(ctx, c.db, c.stranger))
	if c.count("SELECT count(*) FROM discussion_people WHERE key='U8' AND person_name='Robin' AND person_id IS NULL") != 1 {
		t.Fatal("a deleted person leaves their name on the account")
	}

	// Adding a person in kam needs the right to manage discussions.
	if err := s.AddMember(ctx, c.owner, c.channel, c.viewer); !errors.Is(err, discussions.ErrNotFound) {
		t.Fatalf("a member may not add: %v", err)
	}
	// Who manages and is not a member sees the channel, its settings and members, and no message.
	if listed, messages, found, thread, member := reads(c.manager); !listed || member || messages+found+thread != 0 {
		t.Fatalf("a manager outside the channel: listed %t, member %t, %d %d %d", listed, member, messages, found, thread)
	}
	if details, err := s.Channel(ctx, c.manager, c.channel); err != nil || details.Member || details.Messages != 2 || details.Members != 2 {
		t.Fatalf("a manager reads the channel's settings: %v %+v", err, details)
	}
	if members, err := s.Members(ctx, c.manager, c.channel); err != nil || len(members) != 2 {
		t.Fatalf("a manager reads the members: %v %+v", err, members)
	}
	must(s.AddMember(ctx, c.manager, c.channel, c.viewer))
	must(s.AddMember(ctx, c.manager, c.channel, c.viewer))
	open(c.viewer, "a person added in kam reads")
	members, err := s.Members(ctx, c.viewer, c.channel)
	must(err)
	at := slices.IndexFunc(members, func(m discussions.Member) bool { return m.Name == "Jordan" })
	if len(members) != 3 || at < 0 || members[at].FromProvider || members[at].AddedID == nil || members[at].AddedBy != "Morgan" {
		t.Fatalf("the member list says who was added in kam, and by whom: %+v", members)
	}
	// Someone who is a member at the provider and added in kam too shows once.
	must(s.AddMember(ctx, c.manager, c.channel, c.owner))
	members, _ = s.Members(ctx, c.viewer, c.channel)
	at = slices.IndexFunc(members, func(m discussions.Member) bool { return m.Name == "Casey" })
	if len(members) != 3 || !members[at].FromProvider || members[at].AddedID == nil {
		t.Fatalf("both ways in show as one member: %+v", members)
	}
	ownerAdded := *members[at].AddedID
	if err := s.RemoveMember(ctx, c.owner, c.channel, ownerAdded); !errors.Is(err, discussions.ErrNotFound) {
		t.Fatalf("a member may not remove: %v", err)
	}
	must(s.RemoveMember(ctx, c.manager, c.channel, ownerAdded))

	// A list the provider has not confirmed for a day closes the channel for its own members only, while connected.
	c.exec("UPDATE discussion_channels SET members_synced_at=now()-interval '25 hours' WHERE id=$1", c.channel)
	closed(c.owner, "a stale list of the provider counts as empty")
	open(c.viewer, "a person added in kam keeps reading")
	if details, _ := s.Channel(ctx, c.viewer, c.channel); !details.MembersStale {
		t.Fatal("the channel says that its list is stale")
	}
	syncFake.connected = false
	open(c.owner, "a disconnected provider leaves the last known members reading")
	syncFake.connected = true
	// A member event does not confirm the list; the full list does.
	must(c.links.AddMember(ctx, "C1", account("U1", "")))
	closed(c.owner, "one join does not confirm the list")
	must(c.links.SetMembers(ctx, "C1", []host.DiscussionPerson{account("U1", "Casey at the provider"), account("U9", "")}))
	open(c.owner, "the full list confirms it")

	// Leaving at the provider closes the channel; the account and its link stay, so the messages keep their author.
	must(c.links.RemoveMember(ctx, "C1", account("U1", "")))
	closed(c.owner, "leaving closes it")
	if c.count("SELECT count(*) FROM discussion_people WHERE key='U1' AND person_id=$1", c.owner) != 1 {
		t.Fatal("the account and its link stay after leaving")
	}
	must(c.links.AddMember(ctx, "C1", account("U1", "")))
	open(c.owner, "joining again opens it")
	// A full list without them closes it too, and keeps who was added in kam.
	must(c.links.SetMembers(ctx, "C1", []host.DiscussionPerson{account("U9", "")}))
	closed(c.owner, "the full list no longer has them")
	open(c.viewer, "the full list leaves people added in kam")

	// Removing in kam ends reading, and only what was added in kam can be removed.
	members, _ = s.Members(ctx, c.viewer, c.channel)
	at = slices.IndexFunc(members, func(m discussions.Member) bool { return m.Name == "Jordan" })
	must(s.RemoveMember(ctx, c.manager, c.channel, *members[at].AddedID))
	closed(c.viewer, "removing in kam closes it")
	var providerMember int64
	must(c.db.QueryRow(ctx, "SELECT id FROM discussion_members WHERE channel_id=$1 AND discussion_person_id IS NOT NULL", c.channel).Scan(&providerMember))
	if err := s.RemoveMember(ctx, c.manager, c.channel, providerMember); !errors.Is(err, discussions.ErrNotFound) {
		t.Fatalf("a member at the provider is not removed in kam: %v", err)
	}
	// The manager adds themself.
	must(s.AddMember(ctx, c.manager, c.channel, c.manager))
	open(c.manager, "a manager who added themself reads")
}

// Messages are stored scrubbed, edited in place and deleted, and an entry about a work item keeps its item.
func TestDiscussionMessages(t *testing.T) {
	c := newSyncTest(t, "DISCUSSION_MESSAGES")
	ctx := t.Context()
	s := c.service
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(c.links.SetPerson(ctx, account("U1", "casey.slack"), owned(c.owner)))
	must(c.links.SetMembers(ctx, "C1", []host.DiscussionPerson{account("U1", "")}))
	save := func(messages ...host.DiscussionMessage) {
		t.Helper()
		must(c.links.SaveMessages(ctx, "C1", messages))
	}

	// A secret never reaches the store.
	save(message("100.1", "", "U1", "use ghp_abcdefghijklmnopqrstuvwxyz0123456789 for the build", 1))
	if got := c.texts(c.owner); len(got) != 1 || strings.Contains(got[0], "ghp_") {
		t.Fatalf("a secret is scrubbed: %q", got)
	}
	// An edit replaces the text and says when; there is one row for one message.
	edit := message("100.1", "", "U1", "use the build token from the vault", 1)
	edit.EditedAt = edit.SentAt.Add(5 * 60e9)
	save(edit)
	threads, _, err := s.Messages(ctx, c.owner, c.channel, nil)
	must(err)
	if len(threads) != 1 || len(threads[0].Messages) != 1 || threads[0].Messages[0].Text != "use the build token from the vault" || threads[0].Messages[0].EditedAt == nil {
		t.Fatalf("an edit replaces the text: %+v", threads)
	}
	// A delete removes the row.
	must(c.links.DeleteMessage(ctx, "C1", "100.1"))
	if got := c.texts(c.owner); len(got) != 0 {
		t.Fatalf("a deleted message is gone: %q", got)
	}

	// kam's own entry and its echo from the provider meet in one row that keeps the item and kam's text, in both orders.
	entry := "INSERT INTO discussion_messages(channel_id,key,thread_key,item_id,text,sent_at) VALUES ($1,$2,$2,$3,'TST-1 Fix login',now()) ON CONFLICT(channel_id,key) DO UPDATE SET item_id=excluded.item_id,text=excluded.text"
	c.exec(entry, c.channel, "200.1", c.item)
	save(message("200.1", "", "B1", "the provider's own wording of the card", 3))
	save(message("300.1", "", "B1", "the provider's own wording of the card", 4))
	c.exec(entry, c.channel, "300.1", c.item)
	if c.count("SELECT count(*) FROM discussion_messages WHERE channel_id=$1 AND item_id=$2 AND text='TST-1 Fix login' AND author_id IS NOT NULL", c.channel, c.item) != 2 ||
		c.count("SELECT count(*) FROM discussion_messages WHERE channel_id=$1", c.channel) != 2 {
		t.Fatal("an entry about an item survives its echo, whichever comes first")
	}
	// The entry names its item only for someone who may read the item.
	must(s.AddMember(ctx, c.manager, c.channel, c.stranger))
	for person, names := range map[uuid.UUID]bool{c.owner: true, c.stranger: false} {
		threads, _, err := s.Messages(ctx, person, c.channel, nil)
		must(err)
		got := threads[0].Messages[0]
		if !got.AboutItem || (got.Item != nil) != names || names && (got.Item.ProjectKey != "TST" || got.Item.Number != 1) {
			t.Fatalf("an entry names its item for who may read it (%t): %+v %+v", names, got, got.Item)
		}
	}
	// Deleted at the provider, the entry goes too.
	must(c.links.DeleteMessage(ctx, "C1", "200.1"))
	must(c.links.DeleteMessage(ctx, "C1", "300.1"))

	// A long thread folds its middle: the first message, the first reply and the last two are given.
	var thread []host.DiscussionMessage
	for i, key := range []string{"400.0", "400.1", "400.2", "400.3", "400.4", "400.5", "400.6"} {
		thread = append(thread, message(key, "400.0", "U1", "reply "+key, 10+i))
	}
	save(thread...)
	save(message("500.0", "", "U1", "a later message", 30))
	threads, _, err = s.Messages(ctx, c.owner, c.channel, nil)
	must(err)
	if len(threads) != 2 || threads[0].Key != "400.0" || threads[0].Folded != 3 || len(threads[0].Messages) != 4 ||
		threads[0].Messages[1].Text != "reply 400.1" || threads[0].Messages[2].Text != "reply 400.5" || threads[1].Messages[0].Text != "a later message" {
		t.Fatalf("threads come oldest first, a long one folded: %+v", threads)
	}
	if whole, err := s.Thread(ctx, c.owner, c.channel, "400.0"); err != nil || len(whole.Messages) != 7 || whole.Folded != 0 {
		t.Fatalf("one thread is read whole: %v %+v", err, whole)
	}
	// Pages go back in time.
	for i := range 35 {
		save(message("600."+string(rune('A'+i)), "", "U1", "filler", 31))
	}
	page, next, err := s.Messages(ctx, c.owner, c.channel, nil)
	must(err)
	if len(page) != 30 || next == nil {
		t.Fatalf("a page has 30 threads and a way to the earlier ones: %d %v", len(page), next)
	}
	earlier, last, err := s.Messages(ctx, c.owner, c.channel, next)
	must(err)
	if len(earlier) != 7 || last != nil || earlier[0].Key != "400.0" {
		t.Fatalf("the page before has the rest: %d %v", len(earlier), last)
	}
	c.exec("DELETE FROM discussion_messages WHERE text='filler'")

	// Search by words, optionally of an author, a channel or a period.
	find := func(search discussions.Search) int {
		t.Helper()
		found, err := s.Search(ctx, c.owner, search)
		must(err)
		return len(found)
	}
	if find(discussions.Search{Words: "later message"}) != 1 || find(discussions.Search{Words: "later", Author: "nobody"}) != 0 ||
		find(discussions.Search{Words: "later", Author: "case", Channel: c.channel}) != 1 || find(discussions.Search{Words: "later", Channel: uuid.New()}) != 0 ||
		find(discussions.Search{Words: "later", From: thread[0].SentAt, To: thread[1].SentAt}) != 0 {
		t.Fatal("search narrows by author, channel and period")
	}

	// Changing sync keeps what is stored, and stores nothing new while it is off.
	must(s.SetSync(ctx, c.manager, c.channel, discussions.Settings{Sync: discussions.SyncOff}))
	save(message("700.0", "", "U1", "not stored", 40))
	if got := c.texts(c.owner); len(got) != 5 || slices.Contains(got, "not stored") {
		t.Fatalf("turning sync off keeps the stored messages and stores no new one: %q", got)
	}
	if synced, _ := c.links.Synced(ctx, "C1", "700.0"); synced {
		t.Fatal("nothing is synced while it is off")
	}
	if err := s.SetSync(ctx, c.owner, c.channel, discussions.Settings{Sync: discussions.SyncChannel}); !errors.Is(err, discussions.ErrNotFound) {
		t.Fatalf("only who manages discussions changes sync: %v", err)
	}

	syncFake.members = []host.DiscussionPerson{account("U1", "")}
	// A linked thread is synced at once: the channel that kept nothing keeps its linked threads, and the thread is
	// brought in.
	place := host.DiscussionPlace{Channel: "C1", Thread: "800.0"}
	if linked, err := c.as(c.viewer).Link(ctx, c.item, place, false); err != nil || linked {
		t.Fatalf("someone who may not edit the item links nothing: %v %v", linked, err)
	}
	if linked, err := c.as(c.owner).Link(ctx, c.item, place, false); err != nil || !linked {
		t.Fatalf("the owner links a thread: %v %v", linked, err)
	}
	if c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND sync='thread'", c.channel) != 1 ||
		c.count("SELECT count(*) FROM item_discussion_links WHERE import_due_at IS NOT NULL AND import_cursor IS NULL") != 1 {
		t.Fatal("linking a thread turns an off channel to thread and brings the thread in")
	}
	links, err := s.ItemLinks(ctx, c.owner, "TST", c.item)
	must(err)
	if len(links) != 1 || !links[0].Member || links[0].ChannelName != "planning" || !links[0].Synced || links[0].Thread != "800.0" {
		t.Fatalf("a member sees the link with its channel, and that it is synced: %+v", links)
	}
	// Who reads the item and is not in the channel sees the link without the channel's name.
	seen, err := s.ItemLinks(ctx, c.viewer, "TST", c.item)
	must(err)
	if len(seen) != 1 || seen[0].Member || seen[0].ChannelName != "" || seen[0].ChannelID != nil || seen[0].URL != "" || seen[0].Thread != "" || seen[0].Synced {
		t.Fatalf("someone outside the channel learns only that a link is there: %+v", seen)
	}
	if outside, _ := s.ItemLinks(ctx, c.stranger, "TST", c.item); len(outside) != 0 {
		t.Fatal("someone who may not read the item sees no link")
	}
	save(message("800.1", "800.0", "U1", "in the synced thread", 50), message("900.0", "", "U1", "outside it", 51))
	if got := c.texts(c.owner); !slices.Contains(got, "in the synced thread") || slices.Contains(got, "outside it") {
		t.Fatalf("only the linked thread is stored: %q", got)
	}
	if synced, _ := c.links.Synced(ctx, "C1", "800.0"); !synced {
		t.Fatal("the linked thread is synced")
	}
	if synced, _ := c.links.Synced(ctx, "C1", "900.0"); synced {
		t.Fatal("another thread is not")
	}
	// Linking it again changes nothing, also after who manages discussions turned the channel off: off stays off.
	must(s.SetSync(ctx, c.manager, c.channel, discussions.Settings{Sync: discussions.SyncOff}))
	c.exec("UPDATE item_discussion_links SET import_due_at=NULL")
	if _, err := c.as(c.owner).Link(ctx, c.item, place, false); err != nil {
		t.Fatal(err)
	}
	if synced, _ := c.links.Synced(ctx, "C1", "800.0"); synced || c.count("SELECT count(*) FROM item_discussion_links WHERE import_due_at IS NOT NULL") != 0 {
		t.Fatal("a link that exists stays as it is, and a channel that is off keeps nothing")
	}
	if off, err := s.ItemLinks(ctx, c.owner, "TST", c.item); err != nil || off[0].Synced {
		t.Fatalf("the link says that its thread is not synced now: %v %+v", err, off)
	}
	// A channel that stores every message is left as it is by a linked thread.
	must(s.SetSync(ctx, c.manager, c.channel, discussions.Settings{Sync: discussions.SyncChannel}))
	other := host.DiscussionPlace{Channel: "C1", Thread: "850.0"}
	if _, err := c.as(c.owner).Link(ctx, c.item, other, false); err != nil {
		t.Fatal(err)
	}
	if c.count("SELECT count(*) FROM discussion_channels WHERE id=$1 AND sync='channel'", c.channel) != 1 {
		t.Fatal("a whole channel stays whole")
	}
	if _, err := c.as(c.owner).Unlink(ctx, c.item, other); err != nil {
		t.Fatal(err)
	}
	// A channel made by linking a thread of it keeps its linked threads from the start.
	if _, err := c.as(c.owner).Link(ctx, c.item, host.DiscussionPlace{Channel: "C9", Thread: "1.0"}, false); err != nil {
		t.Fatal(err)
	}
	if c.count("SELECT count(*) FROM discussion_channels c JOIN item_discussion_links l ON l.channel_id=c.id WHERE c.key='C9' AND c.sync='thread' AND l.import_due_at IS NOT NULL") != 1 {
		t.Fatal("a new channel keeps the thread that was linked")
	}
	if _, err := c.as(c.owner).Unlink(ctx, c.item, host.DiscussionPlace{Channel: "C9", Thread: "1.0"}); err != nil {
		t.Fatal(err)
	}

	// Removing the link needs edit access.
	if err := s.RemoveItemLink(ctx, c.viewer, "TST", c.item, links[0].ID); !errors.Is(err, discussions.ErrNotFound) {
		t.Fatalf("a viewer may not unlink: %v", err)
	}
	must(s.RemoveItemLink(ctx, c.owner, "TST", c.item, links[0].ID))
	if left, _ := s.ItemLinks(ctx, c.owner, "TST", c.item); len(left) != 0 {
		t.Fatal("the link is gone")
	}
}
