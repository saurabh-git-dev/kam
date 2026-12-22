package database

import (
	"os"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/notify"
	"kam/internal/core/app"
	"kam/internal/core/notifications"
	projectsq "kam/internal/core/projects/queries"
	"kam/internal/database/migration"
	"kam/internal/platform/email"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// A digest goes at its next moment in the person's day, whatever their quiet hours, as one message of all it holds.
func TestNotificationDigests(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_DIGESTS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_DIGESTS_DATABASE_URL to an empty test database")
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
	text := func(sql string, args ...any) (got string) {
		t.Helper()
		if err := db.QueryRow(ctx, sql, args...).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}

	// The next moment of each digest, from fixed times of the person's day. The two functions that need it hold the
	// same words.
	src := text("SELECT prosrc FROM pg_proc WHERE proname='schedule_delivery'")
	_, rest, _ := strings.Cut(src, "SELECT (")
	next, _, found := strings.Cut(rest, ") AT TIME ZONE tz INTO NEW.due_at")
	if !found {
		t.Fatal("no digest moment in schedule_delivery")
	}
	_, rest, _ = strings.Cut(text("SELECT prosrc FROM pg_proc WHERE proname='rule_minutes'"), "ELSE (")
	picked, _, _ := strings.Cut(rest, ") AT TIME ZONE e.tz END")
	if strings.NewReplacer("r.schedule", "NEW.schedule", "r.day", "NEW.day", "r.at", "NEW.at").Replace(picked) != next {
		t.Fatalf("rule_minutes and schedule_delivery differ:\n%s\n%s", picked, next)
	}
	moment := strings.NewReplacer("l.local", "$1::timestamp", "NEW.schedule", "$2::text", "NEW.day", "$3::smallint", "NEW.at", "$4::time").Replace(next)
	for _, c := range []struct {
		from, schedule string
		day            *int
		at, want       string
	}{
		{"2027-02-10 07:59", "every_day", nil, "08:00", "2027-02-10 08:00"},
		{"2027-02-10 08:00", "every_day", nil, "08:00", "2027-02-11 08:00"},
		{"2027-02-10 10:00", "every_week", new(1), "09:00", "2027-02-15 09:00"},
		{"2027-02-15 08:59", "every_week", new(1), "09:00", "2027-02-15 09:00"},
		{"2027-02-13 23:00", "every_week", new(0), "06:30", "2027-02-14 06:30"},
		{"2027-02-10 10:00", "every_month", new(31), "08:00", "2027-02-28 08:00"},
		{"2027-02-28 09:00", "every_month", new(31), "08:00", "2027-03-31 08:00"},
		{"2027-01-31 08:00", "every_month", new(31), "08:00", "2027-02-28 08:00"},
		{"2028-02-01 00:00", "every_month", new(30), "08:00", "2028-02-29 08:00"},
		{"2027-12-20 10:00", "every_month", new(15), "08:00", "2028-01-15 08:00"},
	} {
		got := text("SELECT to_char(("+moment+"),'YYYY-MM-DD HH24:MI')", c.from, c.schedule, c.day, c.at)
		if got != c.want {
			t.Errorf("%s from %s at %s: %s, not %s", c.schedule, c.from, c.at, got, c.want)
		}
	}

	owner, worker := uuid.New(), uuid.New()
	exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,'owner@example.test','Casey','admin'),($2,'worker@example.test','Jordan','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO members(person_id,role) SELECT id,role FROM x", owner, worker)
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member') ON CONFLICT DO NOTHING", project.ID, worker)
	item := uuid.New()
	exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Item',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", item, project.ID, owner)
	exec("INSERT INTO item_assignees VALUES($1,$2)", item, worker)
	comment := func(words string) {
		t.Helper()
		exec(addComment, item, owner, words)
		exec("UPDATE inbox_queue SET ready_at=now()-interval '1 second'")
		if _, err := q.FillInbox(ctx); err != nil {
			t.Fatal(err)
		}
	}
	// rule makes the worker's email one digest rule of comments.
	rule := func(schedule string, day *int, at string) {
		t.Helper()
		exec("DELETE FROM notification_places WHERE person_id=$1", worker)
		exec("DELETE FROM notification_deliveries")
		exec(`WITH p AS (INSERT INTO notification_places(person_id,provider) VALUES($1,'email') RETURNING id)
 INSERT INTO notification_rules(place_id,position,schedule,minutes,day,at,events) SELECT id,0,$2,NULL,$3,$4::time,'{comment}' FROM p`, worker, schedule, day, at)
	}
	// expect is when a digest should go, worked out here in the person's time zone.
	expect := func(zone, schedule string, day int, at string) time.Time {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		now := time.Now().In(loc)
		clock, _ := time.Parse("15:04", at)
		for d := 0; d < 62; d++ {
			on := time.Date(now.Year(), now.Month(), now.Day()+d, clock.Hour(), clock.Minute(), 0, 0, loc)
			last := time.Date(on.Year(), on.Month()+1, 0, 0, 0, 0, 0, loc).Day()
			fits := schedule == "every_day" || schedule == "every_week" && int(on.Weekday()) == day ||
				schedule == "every_month" && on.Day() == min(day, last)
			if fits && on.After(now) {
				return on
			}
		}
		t.Fatal("no moment")
		return time.Time{}
	}
	due := func() time.Time {
		t.Helper()
		var at time.Time
		if err := db.QueryRow(ctx, "SELECT due_at FROM notification_deliveries WHERE person_id=$1 AND provider='email'", worker).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	soon := time.Now().Add(2 * time.Hour)
	for _, c := range []struct {
		zone, schedule string
		day            int
	}{
		{"America/New_York", "every_day", 0},
		{"Asia/Kolkata", "every_week", int(soon.In(mustZone(t, "Asia/Kolkata")).Weekday())},
		{"Australia/Adelaide", "every_month", 31},
	} {
		exec("UPDATE people SET time_zone=$2 WHERE id=$1", worker, c.zone)
		at := soon.In(mustZone(t, c.zone)).Format("15:04")
		var day *int
		if c.schedule != "every_day" {
			day = &c.day
		}
		rule(c.schedule, day, at)
		comment("For the digest")
		if want := expect(c.zone, c.schedule, c.day, at); !due().Equal(want) {
			t.Errorf("%s in %s at %s: due %s, not %s", c.schedule, c.zone, at, due(), want)
		}
	}

	// Quiet hours and a snooze hold a bundle, never a digest, also when they change.
	exec("UPDATE people SET time_zone='UTC' WHERE id=$1", worker)
	exec("INSERT INTO quiet_hours(person_id,enabled,start_time,end_time,urgent_through,snoozed_until) VALUES($1,true,'00:00','23:59',false,now()+interval '5 days')", worker)
	rule("every_day", nil, "08:00")
	comment("Quiet")
	want := expect("UTC", "every_day", 0, "08:00")
	if err := q.HoldNotifications(ctx, worker); err != nil {
		t.Fatal(err)
	}
	if !due().Equal(want) {
		t.Fatalf("quiet hours held the digest: %s, not %s", due(), want)
	}
	exec("DELETE FROM quiet_hours WHERE person_id=$1", worker)

	// When it is due, everything the digest holds goes as one message; with nothing in it nothing goes.
	var mails []string
	s := app.App{DB: db, Origin: "https://kam.example.test"}
	s.Email = testMailer(func(m email.Message) error { mails = append(mails, m.Text); return nil })
	send := func() {
		t.Helper()
		service := notifications.NewService(&s)
		channel, _ := notify.Lookup("email")
		if err := service.SendChannel(ctx, "email", channel); err != nil {
			t.Fatal(err)
		}
	}
	comment("Second")
	comment("Third")
	if got := text("SELECT count(DISTINCT due_at)||'/'||count(*) FROM notification_deliveries WHERE person_id=$1", worker); got != "1/3" {
		t.Fatal("a digest shares its time:", got)
	}
	send()
	if len(mails) != 0 {
		t.Fatal("a digest went early")
	}
	exec("UPDATE notification_deliveries SET due_at=now()")
	send()
	if len(mails) != 1 || strings.Count(mails[0], "Casey commented on TST-1") != 3 {
		t.Fatalf("one message of the digest: %q", mails)
	}
	send()
	if len(mails) != 1 {
		t.Fatal("an empty digest was sent")
	}

	// A summary once a day from before digests becomes a digest at 08:00, and back. Before digests the column was
	// every_minutes.
	for text("SELECT count(*)::text FROM schema_history WHERE owner='core' AND number=27") == "1" {
		if err := migration.Run(ctx, db, true); err != nil {
			t.Fatal(err)
		}
	}
	rows := `SELECT string_agg(x,' ') FROM (SELECT 'rule:'||every_minutes AS x FROM notification_rules r JOIN notification_places p ON p.id=r.place_id
 WHERE p.person_id IS NOT NULL UNION ALL SELECT 'waiting:'||every_minutes FROM notification_deliveries) y`
	exec("UPDATE notification_rules SET every_minutes=1440 WHERE place_id IN (SELECT id FROM notification_places WHERE person_id=$1)", worker)
	comment("Before")
	exec("UPDATE notification_deliveries SET every_minutes=1440")
	if got := text(rows); got != "rule:1440 waiting:1440" {
		t.Fatal("before:", got)
	}
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	digests := `SELECT string_agg(x,' ') FROM (SELECT 'rule:'||schedule||'@'||at||':'||coalesce(minutes::text,'-') AS x FROM notification_rules r
 JOIN notification_places p ON p.id=r.place_id WHERE p.person_id IS NOT NULL
 UNION ALL SELECT 'waiting:'||schedule||'@'||at||':'||coalesce(minutes::text,'-') FROM notification_deliveries) y`
	if got := text(digests); got != "rule:every_day@08:00:00:- waiting:every_day@08:00:00:-" {
		t.Fatal("up:", got)
	}
	exec("UPDATE notification_rules SET schedule='every_month',day=31 WHERE place_id IN (SELECT id FROM notification_places WHERE person_id=$1)", worker)
	for text("SELECT count(*)::text FROM schema_history WHERE owner='core' AND number=27") == "1" {
		if err := migration.Run(ctx, db, true); err != nil {
			t.Fatal(err)
		}
	}
	if got := text(rows); got != "rule:1440 waiting:1440" {
		t.Fatal("down:", got)
	}
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
}

func mustZone(t *testing.T, zone string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(zone)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}
