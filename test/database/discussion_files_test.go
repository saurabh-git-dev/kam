package database

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/contracts/points/discussion"
	"kam/internal/core/discussions"
	"kam/internal/core/files"
	"kam/internal/core/notifications"

	"github.com/google/uuid"
)

type endless struct{}

func (endless) Read(p []byte) (int, error) { return len(p), nil }

func contentOf(body string) func() (discussion.File, error) {
	return func() (discussion.File, error) {
		return discussion.File{Content: io.NopCloser(strings.NewReader(body))}, nil
	}
}

func file(key, name string, size int64) host.DiscussionFile {
	return host.DiscussionFile{Key: key, Name: name, Size: size, MediaType: "application/pdf"}
}

func withFiles(message host.DiscussionMessage, files ...host.DiscussionFile) host.DiscussionMessage {
	message.Files = files
	return message
}

// The files of messages are fetched in the background and stored once, only members open them, and a stored file goes
// with the last message that has it.
func TestDiscussionFiles(t *testing.T) {
	c := newSyncTest(t, "DISCUSSION_FILES")
	ctx := t.Context()
	s := c.service
	storage, stored := newTestStorage(t)
	c.s.Attachments = storage
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	save := func(messages ...host.DiscussionMessage) {
		t.Helper()
		must(c.links.SaveMessages(ctx, "C1", messages))
	}
	fetch := func() bool {
		t.Helper()
		worked, err := s.FetchFile(ctx)
		must(err)
		return worked
	}
	// shown are the files of a message as the person reads them in its thread.
	shown := func(person uuid.UUID, key string) []discussions.MessageFile {
		t.Helper()
		thread, err := s.Thread(ctx, person, c.channel, key)
		must(err)
		if len(thread.Messages) == 0 {
			return nil
		}
		return thread.Messages[0].Files
	}
	states := func(key string) string {
		t.Helper()
		var all []string
		for _, one := range shown(c.owner, key) {
			all = append(all, one.Name+":"+one.State)
		}
		return strings.Join(all, " ")
	}
	want := func(key, wanted string) {
		t.Helper()
		if got := states(key); got != wanted {
			t.Fatalf("the files of %s: %q, want %q", key, got, wanted)
		}
	}
	due := func() {
		c.exec("UPDATE discussion_message_files SET due_at=now() WHERE due_at IS NOT NULL")
	}
	// clean lets a day pass and the jobs remove what nothing keeps.
	clean := func() {
		t.Helper()
		c.exec("UPDATE files SET created_at=now()-interval '25 hours'")
		service := files.NewService(c.s)
		_, err := service.DiscardDrafts(ctx)
		must(err)
		for more := true; more; {
			more, err = service.ClearDiscardedFile(ctx)
			must(err)
		}
	}
	must(c.links.SetPerson(ctx, account("U1", "casey.slack"), owned(c.owner)))
	must(c.links.SetMembers(ctx, "C1", []host.DiscussionPerson{account("U1", "")}))

	// A new message has its files at once, in order, and they wait.
	syncFake.files["F1"], syncFake.files["F2"] = contentOf("%PDF-1.7 plan"), contentOf("the notes")
	first := withFiles(message("100.1", "", "U1", "see the plan", 1), file("F1", "deploy/plan.pdf", 13), file("F2", "release-notes.txt", 9))
	save(first)
	want("100.1", "deploy-plan.pdf:waiting release-notes.txt:waiting")
	if !fetch() || !fetch() || fetch() {
		t.Fatal("a round fetches one file, until none waits")
	}
	want("100.1", "deploy-plan.pdf:stored release-notes.txt:stored")
	if len(stored.all()) != 2 || strings.Join(syncFake.filesAsked, " ") != "C1/100.1/F1 C1/100.1/F2" {
		t.Fatalf("stored %v, asked %v", stored.all(), syncFake.filesAsked)
	}
	if c.count("SELECT count(*) FROM files WHERE uploaded_by=$1", notifications.SystemSender) != 2 {
		t.Fatal("kam itself is who uploaded them")
	}
	plan := shown(c.owner, "100.1")[0]
	if plan.MediaType != "application/pdf" || plan.Size != 13 {
		t.Fatalf("a stored file has its real size and type: %+v", plan)
	}

	// A repeated event adds nothing and fetches nothing again.
	save(first)
	if fetch() || c.count("SELECT count(*) FROM discussion_message_files") != 2 || len(stored.all()) != 2 {
		t.Fatal("a repeated event changes nothing")
	}

	// Only a member opens a stored file, by its own channel.
	id := uuid.MustParse(plan.URL[strings.LastIndex(plan.URL, "/")+1:])
	opens := func(person uuid.UUID) bool {
		t.Helper()
		got, err := s.StoredFile(ctx, person, c.channel, id)
		if err != nil && !errors.Is(err, discussions.ErrNotFound) {
			t.Fatal(err)
		}
		return err == nil && got.Name == "deploy-plan.pdf"
	}
	if !opens(c.owner) || opens(c.viewer) || opens(c.manager) || opens(uuid.Nil) {
		t.Fatal("a member opens the file, and nobody else, who manages discussions included")
	}
	if _, err := s.StoredFile(ctx, c.owner, uuid.New(), id); !errors.Is(err, discussions.ErrNotFound) {
		t.Fatalf("a file is found in its own channel only: %v", err)
	}
	must(s.AddMember(ctx, c.manager, c.channel, c.viewer))
	if !opens(c.viewer) {
		t.Fatal("a person added in kam opens it")
	}
	c.exec("DELETE FROM discussion_members WHERE person_id=$1", c.viewer)
	if opens(c.viewer) || shown(c.viewer, "100.1") != nil {
		t.Fatal("a person removed from the channel does not")
	}
	c.exec("UPDATE discussion_channels SET members_synced_at=now()-interval '25 hours'")
	if opens(c.owner) {
		t.Fatal("a member list that is not confirmed opens nothing")
	}
	c.exec("UPDATE discussion_channels SET members_synced_at=now()")

	// Names are found by search, whole or in part, together with the text, and handed on.
	for words, hits := range map[string]int{"release notes": 1, "release-notes.txt": 1, "plan notes": 1, "see": 1, "budget": 0} {
		found, err := s.Search(ctx, c.owner, discussions.Search{Words: words})
		must(err)
		if len(found) != hits || hits == 1 && strings.Join(found[0].FileNames, ",") != "deploy-plan.pdf,release-notes.txt" {
			t.Fatalf("search for %q: %+v", words, found)
		}
	}
	if found, _ := s.Search(ctx, c.viewer, discussions.Search{Words: "notes"}); len(found) != 0 {
		t.Fatal("a file name is found only by a member")
	}
	if read, _, err := s.Read(ctx, c.owner, discussions.Reading{Channel: c.channel}); err != nil || len(read) != 1 || len(read[0].FileNames) != 2 {
		t.Fatalf("reading hands the names on: %v %+v", err, read)
	}

	// An edit that drops a file drops it from kam.
	save(withFiles(message("100.1", "", "U1", "see the plan", 1), file("F1", "deploy/plan.pdf", 13)))
	want("100.1", "deploy-plan.pdf:stored")
	clean()
	if len(stored.all()) != 1 || !opens(c.owner) {
		t.Fatalf("the dropped file is gone, and only that one: %v", stored.all())
	}

	// Over the limit by its size, and while it is downloaded.
	syncFake.files["F4"] = func() (discussion.File, error) {
		return discussion.File{Content: io.NopCloser(endless{})}, nil
	}
	syncFake.filesAsked = nil
	save(withFiles(message("200.1", "", "U1", "", 2), file("F3", "huge.zip", files.AttachmentLimit+1), file("F4", "unknown.zip", 0)))
	want("200.1", "huge.zip:too_large unknown.zip:waiting")
	fetch()
	want("200.1", "huge.zip:too_large unknown.zip:too_large")
	if len(syncFake.filesAsked) != 1 || len(stored.all()) != 1 {
		t.Fatalf("a file known to be too large is not asked for: %v", syncFake.filesAsked)
	}

	// Gone when the message came, and when it is asked for; a secret is never stored, and neither is one in a name.
	syncFake.files["F6"] = func() (discussion.File, error) { return discussion.File{Gone: true}, nil }
	syncFake.files["F7"] = contentOf("token = ghp_abcdefghijklmnopqrstuvwxyz0123456789")
	gone := file("F5", "", 0)
	gone.Gone = true
	save(withFiles(message("300.1", "", "U1", "", 3), gone, file("F6", "later.txt", 1), file("F7", "env.txt", 1)))
	fetch()
	fetch()
	want("300.1", "File:gone later.txt:gone env.txt:secret")
	save(withFiles(message("310.1", "", "U1", "", 3), host.DiscussionFile{Key: "F8", Name: "ghp_abcdefghijklmnopqrstuvwxyz0123456789.txt", Gone: true}))
	if got := states("310.1"); strings.Contains(got, "ghp_") || !strings.HasSuffix(got, ":gone") {
		t.Fatalf("a secret in a name is left out: %q", got)
	}

	// The provider asks to wait: nothing is tried until then, and it is no attempt.
	syncFake.files["F9"] = func() (discussion.File, error) { return discussion.File{Wait: time.Minute}, nil }
	save(withFiles(message("400.1", "", "U1", "", 4), file("F9", "slow.txt", 1), file("F9b", "next.txt", 1)))
	if !fetch() || fetch() || c.count("SELECT count(*) FROM discussion_message_files WHERE attempts=0 AND due_at>now()+interval '50 seconds' AND due_at<now()+interval '70 seconds'") != 2 {
		t.Fatal("every file of the provider waits as long as it asked")
	}
	c.exec("DELETE FROM discussion_messages WHERE key='400.1'")

	// Failing again and again: a growing wait, and then kam gives up.
	syncFake.files["FA"] = func() (discussion.File, error) { return discussion.File{}, errors.New("the provider is down") }
	failing := withFiles(message("500.1", "", "U1", "", 5), file("FA", "flaky.txt", 9))
	save(failing)
	for attempt := 1; attempt <= 5; attempt++ {
		_, err := s.FetchFile(ctx)
		if (err == nil) != (attempt == 5) {
			t.Fatalf("attempt %d: %v", attempt, err)
		}
		if attempt < 5 {
			if c.count("SELECT count(*) FROM discussion_message_files WHERE key='FA' AND due_at>now()+$1*interval '55 seconds' AND due_at<=now()+$1*interval '60 seconds'", attempt*attempt) != 1 {
				t.Fatalf("attempt %d waits longer than the one before", attempt)
			}
			save(failing) // A repeated event does not start it over.
			if fetch() {
				t.Fatal("it is not asked for before its time")
			}
			due()
		}
	}
	want("500.1", "flaky.txt:failed")

	// Brought in again, a message gets the files that kam does not have; a stored one stays as it is.
	syncFake.files["FA"] = contentOf("it works now")
	syncFake.filesAsked = nil
	again := func(messages ...host.DiscussionMessage) {
		t.Helper()
		syncFake.pages = map[string]discussion.Page{"|": {Messages: messages}}
		must(s.SetSync(ctx, c.manager, c.channel, discussions.Settings{Sync: discussions.SyncChannel, ImportDays: 30}))
		if _, err := s.Import(ctx); err != nil {
			t.Fatal(err)
		}
	}
	old := withFiles(message("50.1", "", "U1", "brought in", 0), file("F2", "release-notes.txt", 9))
	again(withFiles(message("100.1", "", "U1", "see the plan", 1), file("F1", "deploy/plan.pdf", 13)), failing, old)
	want("100.1", "deploy-plan.pdf:stored")
	want("500.1", "flaky.txt:waiting")
	// The newest message comes first.
	fetch()
	want("500.1", "flaky.txt:stored")
	want("50.1", "release-notes.txt:waiting")
	if !fetch() || fetch() || strings.Join(syncFake.filesAsked, " ") != "C1/500.1/FA C1/50.1/F2" || !opens(c.owner) {
		t.Fatalf("only the missing files are asked for: %v", syncFake.filesAsked)
	}

	// The channel keeps no files: new ones and those that wait are left out, and stored ones stay.
	off, on := false, true
	save(withFiles(message("600.1", "", "U1", "", 6), file("F1", "waits.pdf", 1)))
	must(s.SetSync(ctx, c.manager, c.channel, discussions.Settings{Sync: discussions.SyncChannel, KeepFiles: &off}))
	save(withFiles(message("600.2", "", "U1", "", 7), file("F1", "new.pdf", 1)))
	want("600.1", "waits.pdf:off")
	want("600.2", "new.pdf:off")
	want("100.1", "deploy-plan.pdf:stored")
	if fetch() {
		t.Fatal("nothing is fetched while the channel keeps no files")
	}
	// Settings that do not name it leave it as it is.
	must(s.SetSync(ctx, c.manager, c.channel, discussions.Settings{Sync: discussions.SyncChannel}))
	if details, err := s.Channel(ctx, c.owner, c.channel); err != nil || details.KeepFiles {
		t.Fatalf("the channel goes on keeping no files: %v %+v", err, details)
	}
	must(s.SetSync(ctx, c.manager, c.channel, discussions.Settings{Sync: discussions.SyncChannel, KeepFiles: &on}))
	save(withFiles(message("600.3", "", "U1", "", 8), file("F1", "kept.pdf", 1)))
	want("600.3", "kept.pdf:waiting")

	// A file that stops waiting while it is fetched is not stored.
	before := len(stored.all())
	syncFake.files["F1"] = func() (discussion.File, error) {
		must(c.links.DeleteMessage(ctx, "C1", "600.3"))
		return contentOf("%PDF-1.7 plan")()
	}
	if !fetch() || len(stored.all()) != before || c.count("SELECT count(*) FROM files WHERE file_name='kept.pdf'") != 0 {
		t.Fatal("the bytes of a file nobody waits for go at once")
	}

	// A kam that stores no files says so, and asks for none.
	c.s.Attachments = nil
	save(withFiles(message("700.1", "", "U1", "no storage", 9), file("F1", "none.pdf", 1)))
	want("700.1", "none.pdf:off")
	c.s.Attachments = storage

	// A deleted message, the age a channel keeps messages for, and a removed channel each let the stored file go.
	files := func(where string) int {
		return c.count("SELECT count(*) FROM files f JOIN discussion_message_files d ON d.file_id=f.id JOIN discussion_messages m ON m.id=d.message_id WHERE " + where)
	}
	if files("m.key IN ('100.1','500.1','50.1')") != 3 || len(stored.all()) != 3 {
		t.Fatalf("three files are stored: %v", stored.all())
	}
	clean()
	if len(stored.all()) != 3 {
		t.Fatal("a file of a message stays, however old")
	}
	must(c.links.DeleteMessage(ctx, "C1", "100.1"))
	if opens(c.owner) {
		t.Fatal("the file of a deleted message opens no more")
	}
	clean()
	if len(stored.all()) != 2 {
		t.Fatalf("a deleted message takes its file along: %v", stored.all())
	}
	c.exec("UPDATE discussion_messages SET sent_at=now()-interval '31 days' WHERE key='500.1'")
	c.exec("UPDATE discussion_messages SET sent_at=now() WHERE key='50.1'")
	c.exec("UPDATE discussion_channels SET keep_days=30")
	syncFake.members = []host.DiscussionPerson{account("U1", "")}
	must(s.Upkeep(ctx))
	clean()
	if len(stored.all()) != 1 || files("m.key='50.1'") != 1 {
		t.Fatalf("messages past their time take their files along: %v", stored.all())
	}
	// Archived, the channel's files open for its members, and nothing waits for the provider.
	save(withFiles(message("800.1", "", "U1", "", 10), file("F2", "late.txt", 9)))
	must(s.Archive(ctx, c.manager, c.channel))
	if fetch() {
		t.Fatal("an archived channel fetches nothing")
	}
	want("800.1", "late.txt:off")
	want("50.1", "release-notes.txt:stored")
	c.exec("DELETE FROM discussion_channels WHERE id=$1", c.channel)
	clean()
	if len(stored.all()) != 0 || c.count("SELECT count(*) FROM discussion_message_files") != 0 || c.count("SELECT count(*) FROM files") != 0 {
		t.Fatalf("a removed channel leaves no file: %v", stored.all())
	}
}
