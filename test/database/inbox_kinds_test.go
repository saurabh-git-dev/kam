package database

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/inbox"
	projectsq "kam/internal/core/projects/queries"
	"kam/internal/core/reminders"
	remindersq "kam/internal/core/reminders/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// hidingKind is the reminder kind with some of its entries hidden, as if the person could no longer see them.
type hidingKind struct {
	inbox.Kind
	hidden func(id int64) bool
}

func (k hidingKind) Show(ctx context.Context, db inbox.DB, person uuid.UUID, ids []int64) (map[int64]inbox.Shown, error) {
	shown, err := k.Kind.Show(ctx, db, person, ids)
	for id := range shown {
		if k.hidden(id) {
			delete(shown, id)
		}
	}
	return shown, err
}

// One inbox lists item changes and reminder runs together, newest first, each kind showing only what the person may
// see, in pages that neither repeat nor skip an entry.
func TestInboxKinds(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_INBOX_KINDS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_INBOX_KINDS_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := upToDate(ctx, db); err != nil {
		t.Fatal(err)
	}
	q := newTestQueries(db)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	number := func(sql string, args ...any) int64 {
		t.Helper()
		var n int64
		if err := db.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	owner, me, other := uuid.New(), uuid.New(), uuid.New()
	exec(`WITH x(id,email,name,role) AS (VALUES ($1::uuid,'owner@example.test','Casey','admin'),($2,'me@example.test','Jordan','member'),($3,'other@example.test','Alex','member')),
		p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x`, owner, me, other)
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member')", project.ID, me)
	item := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'One',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", item, project.ID, owner)
	exec("DELETE FROM item_change_queue")

	// Four changes and three runs, four of the seven at the same time, and the run of another person that a broken
	// entry of mine points at.
	at := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	exec(`WITH a AS (INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) SELECT $1,$2,'priority','low',v::text FROM generate_series(1,4) v RETURNING id,new_value)
		INSERT INTO inbox_entries(item_activity_id,recipient_id,at) SELECT id,$3,CASE WHEN new_value='4' THEN $4::timestamptz-interval '1 hour' ELSE $4 END FROM a`, item, owner, me, at)
	exec("DELETE FROM item_change_queue")
	mine, theirs := uuid.New(), uuid.New()
	exec(`INSERT INTO reminders(id,person_id,kind,title,schedule) VALUES ($1,$2,'note','Stretch','{"kind":"day"}'),($3,$4,'note','Theirs','{"kind":"day"}')`, mine, me, theirs, other)
	reminderQ := remindersq.New(db)
	run := func(reminder, person uuid.UUID, due time.Time, status string) int64 {
		t.Helper()
		id, err := reminderQ.AddRun(ctx, remindersq.AddRunParams{Reminder: reminder, Person: person, DueAt: pgtype.Timestamptz{Time: due, Valid: true}, Status: status, Body: "Stand up", Pending: []string{}, AtOnce: true})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	runs := []int64{run(mine, me, at, "sent"), run(mine, me, at.Add(time.Minute), "sent"), run(mine, me, at.Add(2*time.Minute), "skipped")}
	running := run(mine, me, at.Add(3*time.Minute), "running")
	if n := number("SELECT count(*) FROM inbox_entries WHERE reminder_run_id=ANY($1)", runs); n != 3 {
		t.Fatalf("%d entries of runs made as sent or skipped, want 3", n)
	}
	if n := number("SELECT count(*) FROM inbox_entries WHERE reminder_run_id=$1", running); n != 0 {
		t.Fatal("a running Pilot run is in the inbox")
	}
	exec("UPDATE inbox_entries SET at=$2 WHERE reminder_run_id=ANY($1)", runs[:2], at)
	exec("UPDATE inbox_entries SET at=$2 WHERE reminder_run_id=$1", runs[2], at.Add(time.Hour))
	other1 := run(theirs, other, at, "sent")
	exec("INSERT INTO inbox_entries(recipient_id,kind,reminder_run_id,at) SELECT $1,'reminder',id,$3 FROM reminder_runs WHERE id=$2 ON CONFLICT DO NOTHING", me, other1, at)
	if n := number("SELECT count(*) FROM inbox_entries WHERE recipient_id=$1 AND reminder_run_id=$2", me, other1); n != 0 {
		t.Fatal("one run has two entries")
	}
	exec("UPDATE inbox_entries SET recipient_id=$1 WHERE reminder_run_id=$2", me, other1)

	service := inbox.NewService(&app.App{DB: db}, reminders.InboxKind())
	both := service.Kinds(false, nil)
	if !slices.Equal(both, []string{"item", "reminder"}) || !slices.Equal(service.Kinds(true, []string{"reminders.read"}), []string{"reminder"}) ||
		len(service.Kinds(true, nil)) != 0 {
		t.Fatal("kinds", both)
	}
	// pages reads the whole inbox, limit entries at a time.
	pages := func(s inbox.Service, kinds []string, unread bool, limit int) ([]inbox.Entry, int) {
		t.Helper()
		var all []inbox.Entry
		cursor, n := "", 0
		for {
			page, next, err := s.List(ctx, me, inbox.Page{Kinds: kinds, Cursor: cursor, Unread: unread, Limit: limit})
			if err != nil {
				t.Fatal(err)
			}
			all, n = append(all, page...), n+1
			if next == "" {
				return all, n
			}
			if n > 20 {
				t.Fatal("the pages do not end")
			}
			cursor = next
		}
	}
	all, n := pages(service, both, false, 2)
	var order []string
	ids := map[int64]bool{}
	for i, one := range all {
		order = append(order, one.Kind)
		if ids[one.ID] {
			t.Fatalf("entry %d twice", one.ID)
		}
		ids[one.ID] = true
		if i > 0 && (one.At.After(all[i-1].At) || one.At.Equal(all[i-1].At) && one.ID > all[i-1].ID) {
			t.Fatalf("not newest first at %d: %+v", i, all)
		}
	}
	// The run of another person never shows; ties in time come by id, newest first.
	if want := []string{"reminder", "reminder", "reminder", "item", "item", "item", "item"}; len(all) != 7 || n != 4 || order[0] != "reminder" {
		t.Fatalf("got %v in %d pages, want 7 entries with the newest run first: %v", order, n, want)
	}
	if detail, ok := all[0].Detail.(reminders.ReminderEntryDetail); !ok || detail.Status != "skipped" || all[0].Title != "Stretch" || all[0].Link != "/reminders" {
		t.Fatalf("the newest run: %+v", all[0])
	}
	if last := all[6]; last.Kind != "item" || last.Project != "TST" || last.Group != item.String() || last.Title != "TST-1 One" || last.Text != "Casey changed priority from low to 4" {
		t.Fatalf("the oldest change: %+v", last)
	}
	if count, err := service.Unread(ctx, me, both); err != nil || count != 7 {
		t.Fatalf("unread %d %v, want 7", count, err)
	}

	// Read and unread by entry id; another person's ids and kinds the caller may not have are not marked.
	if n, err := service.SetSeen(ctx, me, both, []int64{all[0].ID, all[6].ID}, true); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if n, err := service.SetSeen(ctx, other, both, []int64{all[1].ID}, true); err != nil || n != 0 {
		t.Fatal("another person's entry was marked", n, err)
	}
	if n, err := service.SetSeen(ctx, me, []string{"item"}, []int64{all[1].ID}, true); err != nil || n != 0 {
		t.Fatal("a kind the caller may not have was marked", n, err)
	}
	unread, _ := pages(service, both, true, 3)
	if len(unread) != 5 || slices.ContainsFunc(unread, func(e inbox.Entry) bool { return e.Seen }) {
		t.Fatalf("unread pages: %+v", unread)
	}
	if count, _ := service.Unread(ctx, me, both); count != 5 {
		t.Fatalf("unread %d, want 5", count)
	}
	if count, _ := service.Unread(ctx, me, []string{"reminder"}); count != 2 {
		t.Fatalf("unread runs %d, want 2", count)
	}
	// The history of a reminder reads the read state from its entry.
	history, err := reminderQ.ReminderRuns(ctx, remindersq.ReminderRunsParams{Reminder: mine, Person: me})
	if err != nil || len(history) != 4 || !history[1].ReadAt.Valid || history[2].ReadAt.Valid {
		t.Fatalf("history %+v %v", history, err)
	}

	// A kind with nothing gives an empty last page.
	if page, next, err := service.List(ctx, other, inbox.Page{Kinds: both, Limit: 10}); err != nil || len(page) != 0 || next != "" {
		t.Fatal(page, next, err)
	}
	if _, _, err := service.List(ctx, me, inbox.Page{Kinds: both, Cursor: "bm90IG91cnM", Limit: 10}); err != inbox.ErrBadCursor {
		t.Fatal("a cursor not ours:", err)
	}

	// Entries a kind leaves out are dropped, and the page is filled from older ones.
	hiding := inbox.NewService(&app.App{DB: db}, hidingKind{Kind: reminders.InboxKind(), hidden: func(int64) bool { return true }})
	page, next, err := hiding.List(ctx, me, inbox.Page{Kinds: both, Limit: 2})
	if err != nil || len(page) != 2 || page[0].Kind != "item" || page[1].Kind != "item" || next == "" {
		t.Fatalf("refilled page %+v %q %v", page, next, err)
	}
	rest, _ := pages(hiding, both, false, 2)
	if len(rest) != 4 {
		t.Fatalf("with runs hidden, %d entries, want the 4 changes", len(rest))
	}

	// A snooze takes the run out of the inbox, unread, until its time comes.
	if n, err := reminderQ.SnoozeRun(ctx, remindersq.SnoozeRunParams{ID: runs[0], Person: me, Until: pgtype.Timestamptz{Time: time.Now().Add(time.Hour), Valid: true}, Pending: []string{}}); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	entry := number("SELECT id FROM inbox_entries WHERE reminder_run_id=$1", runs[0])
	snoozed, _ := pages(service, both, false, 100)
	if len(snoozed) != 6 || slices.ContainsFunc(snoozed, func(e inbox.Entry) bool { return e.ID == entry }) {
		t.Fatalf("snoozed: %d entries", len(snoozed))
	}
	exec("UPDATE inbox_entries SET at=now()-interval '1 second' WHERE reminder_run_id=$1", runs[0])
	back, _ := pages(service, both, false, 100)
	if len(back) != 7 || back[0].Seen || back[0].Detail.(reminders.ReminderEntryDetail).RunID != runs[0] {
		t.Fatalf("back after the snooze: %+v", back[0])
	}

	// A role without reminders keeps its runs out of the inbox and its count; a project the person can no longer read
	// does the same for its changes.
	exec("UPDATE person_roles SET role='viewer' WHERE person_id=$1", me)
	if list, _ := pages(service, both, false, 100); len(list) != 4 || slices.ContainsFunc(list, func(e inbox.Entry) bool { return e.Kind != "item" }) {
		t.Fatalf("without reminders.read: %+v", list)
	}
	if count, _ := service.Unread(ctx, me, both); count != 3 {
		t.Fatalf("unread without reminders.read %d, want 3", count)
	}
	exec("UPDATE person_roles SET role='member' WHERE person_id=$1", me)
	exec("DELETE FROM project_members WHERE project_id=$1 AND person_id=$2", project.ID, me)
	if list, _ := pages(service, both, false, 100); len(list) != 3 || slices.ContainsFunc(list, func(e inbox.Entry) bool { return e.Kind != "reminder" }) {
		t.Fatalf("without the project: %+v", list)
	}
	if count, _ := service.Unread(ctx, me, both); count != 2 {
		t.Fatalf("unread without the project %d, want 2", count)
	}

	// Read all marks every unread entry of the kinds asked for.
	if err := service.ReadAll(ctx, me, []string{"reminder"}); err != nil {
		t.Fatal(err)
	}
	if n := number("SELECT count(*) FROM inbox_entries WHERE recipient_id=$1 AND read_at IS NULL AND kind='reminder'", me); n != 0 {
		t.Fatalf("%d runs unread after read all", n)
	}
	if n := number("SELECT count(*) FROM inbox_entries WHERE recipient_id=$1 AND read_at IS NULL AND kind='item'", me); n != 3 {
		t.Fatalf("read all of runs marked %d changes", 3-n)
	}

	// A Pilot run that ends enters the inbox at the time it is delivered; removing a run removes its entry.
	if err := reminderQ.FinishRun(ctx, remindersq.FinishRunParams{ID: running, Status: "sent", Body: "Done", Pending: []string{}, DeliverAt: pgtype.Timestamptz{Time: time.Now(), Valid: true}}); err != nil {
		t.Fatal(err)
	}
	if n := number("SELECT count(*) FROM inbox_entries WHERE reminder_run_id=$1 AND read_at IS NULL", running); n != 1 {
		t.Fatal("the ended Pilot run is not in the inbox")
	}
	exec("DELETE FROM reminder_runs WHERE id=$1", running)
	if n := number("SELECT count(*) FROM inbox_entries WHERE reminder_run_id=$1", running); n != 0 {
		t.Fatal("a removed run kept its entry")
	}
}
