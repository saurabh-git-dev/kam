package database

import (
	"os"
	"testing"

	"kam/internal/core/notifications"
	projectsq "kam/internal/core/projects/queries"

	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestDueReminders checks that the people assigned, and only they, hear once that work is due soon or overdue.
func TestDueReminders(t *testing.T) {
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
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	q := newTestQueries(db)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	owner, doer, outsider := uuid.New(), uuid.New(), uuid.New()
	exec(`WITH x(id,email,name,role) AS (VALUES ($1::uuid,'rem-owner@example.test','Remi','admin'),($2,'rem-doer@example.test','Dana','member'),($3,'rem-out@example.test','Olli','member')),
 p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x`, owner, doer, outsider)
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "REM", Name: "Reminders", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member') ON CONFLICT DO NOTHING", project.ID, doer)
	number := 0
	add := func(title, due, group string, assigned ...uuid.UUID) uuid.UUID {
		t.Helper()
		number++
		id := uuid.New()
		exec(`INSERT INTO work_items(id,project_id,number,title,state_id,created_by,due_date)
 SELECT $1,$2,$3,$4,id,$5,current_date+$6::int FROM project_states WHERE project_id=$2 AND state_group=$7 ORDER BY position LIMIT 1`, id, project.ID, number, title, owner, due, group)
		for _, person := range assigned {
			exec("INSERT INTO item_assignees VALUES($1,$2)", id, person)
		}
		return id
	}
	send := func(want int) {
		t.Helper()
		got, err := notifications.SendReminders(ctx, db)
		if err != nil || got != want {
			t.Fatalf("sent %d, want %d: %v", got, want, err)
		}
	}
	// What a person has unread from reminders: "title:kind", in order. Like other changes they wait a little in the queue.
	inbox := func(person uuid.UUID) string {
		t.Helper()
		notifyNow(t, db)
		exec("UPDATE inbox_queue SET ready_at=now()-interval '1 second'")
		notifyNow(t, db)
		var got string
		if err := db.QueryRow(ctx, `SELECT coalesce(string_agg(w.title||':'||a.new_value,' ' ORDER BY w.title),'') FROM inbox_entries e
 JOIN item_activities a ON a.id=e.activity_id JOIN work_items w ON w.id=a.item_id WHERE e.recipient_id=$1 AND a.field='reminder' AND e.shown_at<=now()`, person).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}

	// A webhook for every change in the project: a reminder is not one.
	exec(`INSERT INTO webhooks(owner_id,name,url,sealed_secret,events,all_projects) VALUES($1,'All','https://hooks.example.test/x','\x00',ARRAY['item.changed'],true)`, owner)
	tomorrow := add("A tomorrow", "1", "started", doer)
	add("B yesterday", "-1", "unstarted", doer)
	add("C long ago", "-30", "started", doer)
	add("D next week", "7", "started", doer)
	add("E done", "0", "completed", doer)
	add("F nobody", "0", "started")
	snoozed := add("G snoozed", "0", "started", doer)
	exec("UPDATE work_items SET snoozed_until=now()+interval '1 day' WHERE id=$1", snoozed)
	// Assigned, but no longer in the project: not told.
	add("H outsider", "0", "started", outsider)
	exec(`UPDATE work_items SET updated_at=now()-interval '1 day' WHERE id=$1`, tomorrow)

	// One for each person told: the outsider is not.
	send(2)
	var calls int
	if got := inbox(doer); got != "A tomorrow:due soon B yesterday:overdue" {
		t.Fatal("assigned person:", got)
	}
	// kam reminds by a rule, without the AI: the history names the system account, never Pilot.
	var senders string
	if err := db.QueryRow(ctx, "SELECT coalesce(string_agg(DISTINCT u.name||':'||u.kind,' '),'') FROM item_activities a JOIN people u ON u.id=a.actor_id WHERE a.field='reminder' AND a.actor_id=$1", notifications.SystemSender).Scan(&senders); err != nil || senders != "kam:system" {
		t.Fatal("reminders are sent by:", senders, err)
	}
	if err := db.QueryRow(ctx, "SELECT count(*) FROM item_activities WHERE field='reminder' AND actor_id<>$1", notifications.SystemSender).Scan(&calls); err != nil || calls != 0 {
		t.Fatal("a reminder by someone else", calls, err)
	}
	// The creator follows every item, but only the people assigned are reminded.
	if got := inbox(owner); got != "" {
		t.Fatal("creator:", got)
	}
	if got := inbox(outsider); got != "" {
		t.Fatal("outside the project:", got)
	}
	if err := db.QueryRow(ctx, "SELECT count(*) FROM webhook_deliveries d JOIN item_activities a ON a.id=d.activity_id WHERE a.field='reminder'").Scan(&calls); err != nil || calls != 0 {
		t.Fatal("a reminder called a webhook", calls, err)
	}
	exec("DELETE FROM webhooks WHERE name='All' AND owner_id=$1", owner)
	var touched bool
	if err := db.QueryRow(ctx, "SELECT updated_at>now()-interval '1 hour' FROM work_items WHERE id=$1", tomorrow).Scan(&touched); err != nil || touched {
		t.Fatal("a reminder changed the updated time", err)
	}

	// Once each, also when it runs again.
	send(0)
	// A new due date is reminded again; the day it becomes overdue, that is told too.
	exec("UPDATE work_items SET due_date=current_date WHERE id=$1", tomorrow)
	send(1)
	exec("UPDATE work_items SET due_date=current_date-1 WHERE id=$1", tomorrow)
	send(1)

	// Each person on their own day: for someone where it is already tomorrow, work due tomorrow is due today, and
	// work due the day after tomorrow is due soon. Someone where it is still yesterday hears nothing of it yet.
	ahead, behind := uuid.New(), uuid.New()
	exec(`WITH x(id,email,name,tz) AS (VALUES ($1::uuid,'rem-ahead@example.test','Ahead',''),($2,'rem-behind@example.test','Behind',''))
 , p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,'member' FROM x`, ahead, behind)
	exec(`INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member'),($1,$3,'member')`, project.ID, ahead, behind)
	// Pick zones 13 hours apart from the server, so their day differs from the server's for most of each day.
	var server string
	if err := db.QueryRow(ctx, "SELECT current_setting('TimeZone')").Scan(&server); err != nil || server != "UTC" && server != "Etc/UTC" {
		t.Skip("the database does not run in UTC:", server, err)
	}
	exec(`UPDATE people SET time_zone='Pacific/Kiritimati' WHERE id=$1`, ahead)
	exec(`UPDATE people SET time_zone='Pacific/Pago_Pago' WHERE id=$1`, behind)
	var aheadDay, behindDay, serverDay string
	if err := db.QueryRow(ctx, "SELECT today($1)::text,today($2)::text,current_date::text", ahead, behind).Scan(&aheadDay, &behindDay, &serverDay); err != nil {
		t.Fatal(err)
	}
	if aheadDay == behindDay {
		t.Fatal("the zones should be on different days", aheadDay, behindDay)
	}
	add("J in two days, ahead", "2", "started", ahead)
	exec(`UPDATE work_items SET due_date=today($1)+1 WHERE title='J in two days, ahead'`, ahead)
	add("K behind", "0", "started", behind)
	exec(`UPDATE work_items SET due_date=today($1)+2 WHERE title='K behind'`, behind)
	send(1)
	if got := inbox(ahead); got != "J in two days, ahead:due soon" {
		t.Fatal("ahead:", got)
	}
	if got := inbox(behind); got != "" {
		t.Fatal("behind:", got)
	}

	// Someone who switched reminders off in the inbox hears nothing there.
	exec("WITH p AS (INSERT INTO notification_channel_settings(person_id,provider) VALUES($1,'inbox') RETURNING id) INSERT INTO notification_rules(place_id,position,minutes,events) SELECT id,0,0,'{state}' FROM p", doer)
	inbox(doer)
	exec("DELETE FROM inbox_entries WHERE recipient_id=$1", doer)
	add("I off", "1", "started", doer)
	send(1)
	if got := inbox(doer); got != "" {
		t.Fatal("switched off:", got)
	}
}
