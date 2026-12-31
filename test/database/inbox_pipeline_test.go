package database

import (
	"os"
	"strings"
	"testing"

	itemsq "kam/internal/core/items/queries"
	"kam/internal/core/notifications"
	notificationsq "kam/internal/core/notifications/queries"
	projectsq "kam/internal/core/projects/queries"

	"kam/internal/core/inbox"
	inboxq "kam/internal/core/inbox/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestInboxPipeline(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_INBOX_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_INBOX_DATABASE_URL to an empty test database")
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
	owner, worker := uuid.New(), uuid.New()
	exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,'owner@example.test','Casey','admin'),($2,'worker@example.test','Jordan','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x", owner, worker)
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member') ON CONFLICT DO NOTHING", project.ID, worker)
	item := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'One',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", item, project.ID, owner)
	exec("INSERT INTO item_assignees VALUES($1,$2)", item, worker)
	by := func(actor uuid.UUID, field, old, next string) {
		t.Helper()
		if field == "comment" {
			exec(addComment, item, actor, next)
		} else {
			exec("INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) VALUES($1,$2,$3,$4,$5)", item, actor, field, old, next)
		}
		notifyNow(t, db)
	}
	change := func(field, old, next string) { t.Helper(); by(owner, field, old, next) }
	// The unread entries of the worker: "field:before>after".
	expect := func(why, want string) {
		t.Helper()
		var got string
		if err := db.QueryRow(ctx, `SELECT coalesce(string_agg(a.field||':'||coalesce(a.old_value,'')||'>'||coalesce((SELECT c.body FROM item_comments c WHERE c.id=a.comment_id),a.new_value),' ' ORDER BY a.id),'')
 FROM inbox_entries e JOIN item_activities a ON a.id=e.item_activity_id
 WHERE e.recipient_id=$1 AND e.read_at IS NULL`, worker).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", why, got, want)
		}
	}
	pass := func(wait string) {
		t.Helper()
		exec("UPDATE notification_queue SET ready_at=ready_at-$1::text::interval,started_at=started_at-$1::text::interval", wait)
	}
	fill := func() {
		t.Helper()
		notifyNow(t, db)
	}
	clear := func() { t.Helper(); exec("DELETE FROM notification_queue"); exec("DELETE FROM inbox_entries") }
	clear()

	change("comment", "", "Hi")
	expect("a comment is there at once", "comment:>Hi")
	clear()

	change("state", "todo", "doing")
	pass("15 seconds")
	fill()
	expect("a status waits", "")
	change("state", "doing", "done")
	pass("15 seconds")
	fill()
	expect("another change starts the quiet time again", "")
	pass("6 seconds")
	fill()
	expect("each change is an entry", "state:todo>doing state:doing>done")
	change("due date", "", "2030-01-01")
	change("state", "done", "review")
	pass("121 seconds")
	fill()
	expect("later changes are added", "state:todo>doing state:doing>done due date:>2030-01-01 state:done>review")
	change("state", "review", "todo")
	expect("set back to where the unread run started", "due date:>2030-01-01")
	clear()

	for range 7 {
		change("state", "a", "b")
		change("state", "b", "c")
		pass("15 seconds")
		fill()
		expect("still quiet", "")
	}
	change("state", "a", "b")
	change("state", "b", "c")
	pass("15 seconds")
	fill()
	expect("never longer than two minutes", "state:a>b state:b>c")
	clear()

	change("state", "todo", "done")
	by(worker, "state", "done", "todo")
	pass("121 seconds")
	fill()
	expect("someone who undid it themselves", "")

	change("label", "", "x")
	change("title", "One", "Two")
	pass("121 seconds")
	fill()
	expect("labels and titles are off at first", "")

	change("also assigned", "", worker.String())
	expect("an assignment is there at once", "also assigned:>"+worker.String())
	exec("DELETE FROM item_assignees")
	change("also assigned", worker.String(), "")
	expect("taken back", "")
	exec("INSERT INTO item_assignees VALUES($1,$2)", item, worker)
	clear()

	change("state", "todo", "done")
	pass("121 seconds")
	fill()
	change("comment", "", "Seen")
	change("due date", "", "2030-01-01")
	if err := q.MarkItemSeen(ctx, itemsq.MarkItemSeenParams{ItemID: item, Key: "TST", Actor: worker}); err != nil {
		t.Fatal(err)
	}
	pass("121 seconds")
	fill()
	expect("seen in the item, except the comment, which counts once it is read", "comment:>Seen")
	var waiting int
	if err := db.QueryRow(ctx, "SELECT (SELECT count(*) FROM notification_queue WHERE recipient_id=$1)+(SELECT count(*) FROM notification_deliveries d JOIN item_activities a ON a.id=d.activity_id WHERE d.person_id=$1 AND a.field<>'comment')", worker).Scan(&waiting); err != nil || waiting != 0 {
		t.Fatalf("%d still waiting %v", waiting, err)
	}
	clear()

	change("state", "todo", "done")
	pass("121 seconds")
	fill()
	exec("UPDATE inbox_entries SET read_at=now()")
	change("state", "done", "todo")
	pass("121 seconds")
	fill()
	expect("undone after it was read", "state:done>todo")
	clear()

	// An alert was sent about the change, so the way back is told too.
	// Email is an hourly summary by default, and status changes count.
	change("state", "todo", "done")
	pass("121 seconds")
	fill()
	exec("UPDATE notification_deliveries SET attempts=1") // As leasing the first attempt does.
	exec("UPDATE inbox_entries SET alerted=true")
	change("state", "done", "todo")
	pass("121 seconds")
	fill()
	expect("undone after an alert", "state:done>todo")
	clear()
	exec("DELETE FROM notification_deliveries")

	// A change set back removes the unread entries of its run only when whoever sets it back made all of it, within
	// ten minutes.
	third := uuid.New()
	exec("INSERT INTO people(id,email,name) VALUES($1,'third@example.test','Robin')", third)
	exec("INSERT INTO person_roles(person_id,role) VALUES($1,'member')", third)
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member')", project.ID, third)
	arrived := func(field, old, next string, ago string) {
		t.Helper()
		change(field, old, next)
		pass("121 seconds")
		fill()
		exec("UPDATE item_activities SET created_at=now()-$1::text::interval WHERE id=(SELECT max(id) FROM item_activities)", ago)
	}
	arrived("state", "todo", "done", "3 minutes")
	change("state", "done", "todo")
	expect("set back by the same person a few minutes later", "")
	clear()

	arrived("state", "todo", "done", "2 hours")
	change("state", "done", "todo")
	pass("121 seconds")
	fill()
	expect("set back hours later", "state:todo>done state:done>todo")
	clear()

	arrived("state", "todo", "doing", "30 minutes")
	arrived("state", "doing", "done", "2 minutes")
	change("state", "done", "doing")
	expect("only the change set back goes", "state:todo>doing")
	clear()

	arrived("state", "todo", "done", "3 minutes")
	by(third, "state", "done", "todo")
	pass("121 seconds")
	fill()
	expect("set back by someone else", "state:todo>done state:done>todo")
	clear()

	arrived("state", "todo", "doing", "4 minutes")
	arrived("state", "doing", "done", "3 minutes")
	exec("UPDATE inbox_entries SET read_at=now() WHERE item_activity_id=(SELECT max(id) FROM item_activities)")
	change("state", "done", "todo")
	pass("121 seconds")
	fill()
	expect("a change of the run was read", "state:todo>doing state:done>todo")
	clear()

	// Three changes are three unread entries, and the newest tells of the run from where it started.
	arrived("due date", "2030-01-01", "2030-01-02", "1 minute")
	arrived("due date", "2030-01-02", "2030-01-03", "1 minute")
	arrived("due date", "2030-01-03", "2030-01-04", "1 minute")
	listed, err := inbox.ListInbox(ctx, db, inbox.ListParams{Actor: worker, Unread: true})
	if err != nil || len(listed) != 3 {
		t.Fatalf("three changes listed as %d entries: %v", len(listed), err)
	}
	if n := listed[0]; n.OldValue != "2030-01-03" || n.NewValue != "2030-01-04" || n.RunOldValue != "2030-01-01" || listed[2].RunOldValue != "2030-01-01" {
		t.Fatalf("the newest entry tells of the run: %+v", n)
	}
	counts, err := q.UnreadProjectCounts(ctx, worker)
	if err != nil || len(counts) != 1 || counts[0].Unread != 3 {
		t.Fatalf("three changes count as three: %+v %v", counts, err)
	}
	exec("UPDATE inbox_entries SET read_at=now() WHERE item_activity_id=(SELECT max(id) FROM item_activities)")
	if listed, err = inbox.ListInbox(ctx, db, inbox.ListParams{Actor: worker}); err != nil || listed[0].RunOldValue != "2030-01-03" || listed[1].RunOldValue != "2030-01-01" {
		t.Fatalf("a read entry stands alone: %+v %v", listed, err)
	}
	clear()

	// An open board highlights, and the project number counts, the unread inbox entries and nothing else.
	exec("DELETE FROM seen_changes")
	unread := func(who uuid.UUID) string {
		t.Helper()
		rows, err := q.UnreadProjectChanges(ctx, projectsq.UnreadProjectChangesParams{Key: "TST", Actor: who})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, row := range rows {
			got = append(got, row.Field+" by "+row.ActorName)
		}
		counts, err := q.UnreadProjectCounts(ctx, who)
		if err != nil {
			t.Fatal(err)
		}
		counted := 0
		for _, row := range counts {
			counted += int(row.Unread)
		}
		inbox, err := q.ListInbox(ctx, inboxq.ListInboxParams{Actor: who})
		if err != nil {
			t.Fatal(err)
		}
		listed := 0
		for _, row := range inbox {
			if !row.Seen {
				listed++
			}
		}
		if counted != len(rows) || listed != len(rows) {
			t.Fatalf("the board has %d unread, the project number %d, the inbox %d", len(rows), counted, listed)
		}
		return strings.Join(got, ", ")
	}
	var start int64
	if err := db.QueryRow(ctx, "SELECT max(id) FROM item_activities").Scan(&start); err != nil {
		t.Fatal(err)
	}
	recent := func(who uuid.UUID) string {
		t.Helper()
		rows, err := q.RecentProjectChanges(ctx, projectsq.RecentProjectChangesParams{Key: "TST", Actor: who, After: start})
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, row := range rows {
			got = append(got, row.Field+" by "+row.ActorName)
		}
		return strings.Join(got, ", ")
	}
	other := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,2,'Two',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", other, project.ID, owner)
	exec("INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) VALUES($1,$2,'priority','low','high')", other, owner)
	by(worker, "priority", "low", "high")
	if got := unread(worker); got != "" {
		t.Fatalf("a change of an item the person does not follow notifies them: %q", got)
	}
	if got := recent(worker); got != "priority by Casey" {
		t.Fatalf("since the board was loaded, without the person's own: %q", got)
	}
	change("state", "todo", "done")
	change("comment", "", "Look")
	pass("121 seconds")
	fill()
	if got := unread(worker); got != "comment by Casey, state by Casey" {
		t.Fatalf("unread on the board, newest first: %q", got)
	}
	outsider := uuid.New()
	exec("INSERT INTO people(id,email,name) VALUES($1,'out@example.test','Out')", outsider)
	exec("INSERT INTO person_roles(person_id,role) VALUES($1,'member')", outsider)
	if unread(outsider)+recent(outsider) != "" {
		t.Fatalf("someone outside the project sees %q and %q", unread(outsider), recent(outsider))
	}
	// Someone who lost their access no longer sees or counts what they were told.
	exec("DELETE FROM project_members WHERE project_id=$1 AND person_id=$2", project.ID, worker)
	if got := unread(worker); got != "" {
		t.Fatalf("still there without access: %q", got)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member')", project.ID, worker)

	// Opening the item reads its changes but not its comments; each comment is read on its own.
	var stateID, commentID int64
	if err := db.QueryRow(ctx, "SELECT max(id) FILTER (WHERE field='state'),max(id) FILTER (WHERE field='comment') FROM item_activities").Scan(&stateID, &commentID); err != nil {
		t.Fatal(err)
	}
	exec("DELETE FROM notification_queue")
	exec("INSERT INTO notification_queue(item_activity_id,recipient_id,ready_at) VALUES($1,$3,now()+interval '1 hour'),($2,$3,now()+interval '1 hour')", stateID, commentID, worker)
	seen := func(why, want string) {
		t.Helper()
		var got string
		if err := db.QueryRow(ctx, "SELECT coalesce(string_agg(a.field,' ' ORDER BY a.id),'') FROM seen_changes s JOIN item_activities a ON a.id=s.activity_id WHERE a.id IN ($1,$2)", stateID, commentID).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: got %q, want %q", why, got, want)
		}
	}
	if err := q.MarkItemSeen(ctx, itemsq.MarkItemSeenParams{ItemID: item, Key: "TST", Actor: worker}); err != nil {
		t.Fatal(err)
	}
	if got := unread(worker); got != "comment by Casey" {
		t.Fatalf("after opening the item: %q", got)
	}
	read := func(who uuid.UUID, ids ...int64) {
		t.Helper()
		if err := q.MarkChangesRead(ctx, projectsq.MarkChangesReadParams{Key: "TST", Actor: who, Ids: ids}); err != nil {
			t.Fatal(err)
		}
	}
	read(outsider, commentID)
	if got := unread(worker); got != "comment by Casey" {
		t.Fatalf("someone else read it: %q", got)
	}
	if err := db.QueryRow(ctx, "SELECT count(*) FROM notification_queue WHERE recipient_id=$1", worker).Scan(&waiting); err != nil || waiting != 1 {
		t.Fatalf("%d waiting after opening, want the comment only %v", waiting, err)
	}
	read(worker, commentID)
	seen("opened, then the comment read", "state comment")
	if err := db.QueryRow(ctx, "SELECT count(*) FROM notification_queue WHERE recipient_id=$1", worker).Scan(&waiting); err != nil || waiting != 0 {
		t.Fatalf("%d waiting after reading %v", waiting, err)
	}

	// Read in the inbox counts everywhere; marked unread, it shows again.
	exec("DELETE FROM seen_changes")
	exec("DELETE FROM inbox_entries")
	if _, err := notifications.AddEntry(ctx, db, notifications.Entry{Recipient: worker, Activity: commentID}); err != nil {
		t.Fatal(err)
	}
	inbox := func(on bool) {
		t.Helper()
		if n, err := q.ReadInbox(ctx, inboxq.ReadInboxParams{Actor: worker, Ids: []int64{commentID}, Seen: on}); err != nil || n != 1 {
			t.Fatal(n, err)
		}
	}
	inbox(true)
	if got := unread(worker); got != "" {
		t.Fatalf("read in the inbox: %q", got)
	}
	inbox(false)
	if got := unread(worker); got != "comment by Casey" {
		t.Fatalf("marked unread in the inbox: %q", got)
	}
	// The entry of a comment that is deleted can't be read, so opening the item clears it.
	exec("UPDATE item_comments SET deleted_at=now(),deleted_by=author_id WHERE id=(SELECT comment_id FROM item_activities WHERE id=$1)", commentID)
	if err := q.MarkItemSeen(ctx, itemsq.MarkItemSeenParams{ItemID: item, Key: "TST", Actor: worker}); err != nil {
		t.Fatal(err)
	}
	if got := unread(worker); got != "" {
		t.Fatalf("a deleted comment stays unread: %q", got)
	}

	// Settings start at their defaults, and only allowed intervals are kept.
	settings, err := q.LiveChangeSettings(ctx, worker)
	if err != nil || !settings.ShowOnBoard || settings.Sound || settings.SoundMinutes != 5 {
		t.Fatalf("defaults %+v %v", settings, err)
	}
	if _, err := q.SetLiveChangeSettings(ctx, notificationsq.SetLiveChangeSettingsParams{PersonID: worker, ShowOnBoard: false, Sound: true, SoundMinutes: 3}); err == nil {
		t.Error("an interval of 3 minutes was kept")
	}
	if n, err := q.SetLiveChangeSettings(ctx, notificationsq.SetLiveChangeSettingsParams{PersonID: worker, ShowOnBoard: false, Sound: true, SoundMinutes: 15}); err != nil || n != 1 {
		t.Fatalf("saving settings: %d %v", n, err)
	}

	// Older entries are read page by page, unread ones on their own too, and all of them can be marked read at once.
	exec("DELETE FROM inbox_entries")
	exec("DELETE FROM seen_changes")
	exec(`WITH a AS (INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) SELECT $1,$2,'priority','low','high' FROM generate_series(1,150) RETURNING id)
		INSERT INTO inbox_entries(item_activity_id,recipient_id,at,read_at) SELECT id,$3,now(),CASE WHEN id%3=0 THEN now() END FROM a`, item, owner, worker)
	hidden, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "HID", Name: "Hidden", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	elsewhere := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Hidden',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", elsewhere, hidden.ID, owner)
	exec(`WITH a AS (INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) VALUES($1,$2,'priority','low','high') RETURNING id)
		INSERT INTO inbox_entries(item_activity_id,recipient_id,at) SELECT id,$3,now() FROM a`, elsewhere, owner, worker)
	pages := func(unreadOnly bool) (all, unseen int) {
		t.Helper()
		var before *int64
		for {
			rows, err := q.ListInbox(ctx, inboxq.ListInboxParams{Actor: worker, Before: before, Unread: unreadOnly})
			if err != nil {
				t.Fatal(err)
			}
			for _, row := range rows {
				all++
				if !row.Seen {
					unseen++
				}
				if before == nil || row.ActivityID < *before {
					before = &row.ActivityID
				}
			}
			if len(rows) < 100 {
				return all, unseen
			}
		}
	}
	if all, unseen := pages(false); all != 150 || unseen != 100 {
		t.Fatalf("every page: %d entries, %d unread, want 150 and 100", all, unseen)
	}
	if all, unseen := pages(true); all != 100 || unseen != 100 {
		t.Fatalf("unread pages: %d entries, %d unread, want 100 unread only", all, unseen)
	}
	if n, err := q.ReadAllInbox(ctx, worker); err != nil || n != 100 {
		t.Fatalf("marking all read: %d %v, want 100", n, err)
	}
	if all, _ := pages(true); all != 0 {
		t.Fatalf("%d entries unread after marking all read", all)
	}
	var left int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM inbox_entries WHERE recipient_id=$1 AND read_at IS NULL", worker).Scan(&left); err != nil || left != 1 {
		t.Fatalf("%d entries unread, want the one about a project the worker can't read %v", left, err)
	}
	if got := unread(worker); got != "" {
		t.Fatalf("marked all read, the board still has %q", got)
	}
}
