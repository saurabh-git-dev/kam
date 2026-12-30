package database

import (
	"fmt"
	"kam/internal/contracts/points/notification"
	"kam/internal/integrations/all"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	itemsq "kam/internal/core/items/queries"
	notificationsq "kam/internal/core/notifications/queries"
	projectsq "kam/internal/core/projects/queries"

	inboxq "kam/internal/core/inbox/queries"

	"kam/internal/core/app"
	"kam/internal/core/notifications"
	"kam/internal/core/notifications/decide"
	"kam/internal/database/migration"
	"kam/internal/platform/email"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Rules decide which places tell someone of a change and how soon; what they saw in kam is never sent.
func TestNotificationRules(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_RULES_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_RULES_DATABASE_URL to an empty test database")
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
	owner, worker := uuid.New(), uuid.New()
	exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,'owner@example.test','Casey','admin'),($2,'worker@example.test','Jordan','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x", owner, worker)
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member') ON CONFLICT DO NOTHING", project.ID, worker)
	mine, other := uuid.New(), uuid.New()
	for i, id := range []uuid.UUID{mine, other} {
		exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,$3,'Item',id,$4 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1", id, project.ID, i+1, owner)
	}
	exec("INSERT INTO item_assignees VALUES($1,$2)", mine, worker)
	change := func(item uuid.UUID, field, next string, mentions ...uuid.UUID) {
		t.Helper()
		for _, who := range mentions {
			next += " [@Jordan](person:" + who.String() + ")"
		}
		if field == "comment" {
			exec(addComment, item, owner, next)
		} else {
			exec("INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) VALUES($1,$2,$3,'',$4)", item, owner, field, next)
		}
		notifyNow(t, db)
		exec("UPDATE inbox_queue SET ready_at=now()-interval '1 second'")
		notifyNow(t, db)
	}
	waiting := func() string {
		t.Helper()
		notifyNow(t, db)
		return text(`SELECT coalesce(string_agg(n.provider||':'||a.field||'@'||coalesce(n.minutes::text,n.schedule),' ' ORDER BY n.provider,a.id),'')
 FROM notification_deliveries n JOIN item_activities a ON a.id=n.activity_id WHERE n.person_id=$1`, worker)
	}
	clear := func() {
		exec("DELETE FROM inbox_queue")
		exec("DELETE FROM inbox_entries")
	}
	// set replaces one place of the worker with rules as "timing|priorities|relations|events|projects". Timing is the
	// minutes, or a digest as "day@08:00", "week:1@08:00" or "month:31@08:00". A rule that lists no events gets the
	// given ones.
	set := func(provider string, events string, rules ...string) {
		t.Helper()
		exec("DELETE FROM notification_channel_settings WHERE person_id=$1 AND provider=$2", worker, provider)
		exec("INSERT INTO notification_channel_settings(person_id,provider) VALUES($1,$2)", worker, provider)
		for i, r := range rules {
			f := append(strings.Split(r, "|"), "", "", "", "")
			schedule, minutes, day, at := digestOf(f[0])
			exec(`INSERT INTO notification_rules(place_id,position,schedule,minutes,day,at,priorities,relations,events,projects,scope)
 SELECT id,$3,$10,$4,$11,$12::time,('{'||$5||'}')::text[],('{'||$6||'}')::text[],CASE WHEN $7='' THEN $9::text[] ELSE ('{'||$7||'}')::text[] END,('{'||$8||'}')::uuid[],
  CASE WHEN $8='' THEN 'all' ELSE 'chosen' END
 FROM notification_channel_settings WHERE person_id=$1 AND provider=$2`, worker, provider, i, minutes, f[1], f[2], f[3], f[4], events, schedule, day, at)
		}
	}
	reset := func() { exec("DELETE FROM notification_channel_settings WHERE person_id=$1", worker); clear() }

	// Defaults: a comment on assigned work reaches the inbox at once, and email in the hourly summary.
	change(mine, "comment", "Hi")
	if got := waiting(); got != "email:comment@60" {
		t.Fatal("defaults:", got)
	}
	shown := text("SELECT (shown_at<=now())::text FROM inbox_entries WHERE recipient_id=$1", worker)
	due := text("SELECT (due_at>now() AND due_at<=now()+interval '1 hour' AND date_part('minute',due_at)::int=0 AND date_part('second',due_at)=0)::text FROM notification_deliveries WHERE person_id=$1 AND provider='email'", worker)
	if shown != "true" || due != "true" {
		t.Fatal("inbox shown", shown, "email at the next hour", due)
	}
	clear()

	change(other, "comment", "Hey", worker)
	set("web", "{mention watched}", "0")
	set("email", "{state}")
	set("inbox", "{state}", "0")
	clear()
	change(other, "comment", "Not watched", worker)
	if got := waiting(); got != "" {
		t.Fatal("a mention on an item not watched:", got)
	}
	if got := text("SELECT count(*)::text FROM inbox_entries"); got != "0" {
		t.Fatal("no place wanted it, so nothing waits:", got)
	}

	set("web", "{comment,state}", "0|urgent")
	change(mine, "comment", "Plain")
	exec("UPDATE work_items SET priority='urgent' WHERE id=$1", mine)
	change(mine, "comment", "Urgent")
	set("web", "{comment,state}", "0||created")
	change(mine, "comment", "Not mine")
	set("web", "{comment,state}", "0||assigned")
	change(mine, "comment", "Assigned")
	set("web", "{comment,state}", "0||||"+uuid.NewString())
	change(mine, "comment", "Other project")
	set("web", "{comment,state}", "0|||state")
	change(mine, "comment", "Not this event")
	if got := text("SELECT coalesce(string_agg(coalesce((SELECT c.body FROM item_comments c WHERE c.id=a.comment_id),a.new_value),',' ORDER BY a.id),'') FROM notification_deliveries n JOIN item_activities a ON a.id=n.activity_id WHERE n.person_id=$1", worker); got != "Urgent,Assigned" {
		t.Fatal("filters:", got)
	}
	// What only other places wanted never shows in the inbox.
	if got := text("SELECT count(*)::text FROM inbox_entries WHERE recipient_id=$1 AND shown_at IS NULL", worker); got != "2" {
		t.Fatal("hidden entries:", got)
	}
	inbox, err := q.ListInbox(ctx, inboxq.ListInboxParams{Actor: worker, Ids: []int64{}})
	if err != nil || len(inbox) != 0 {
		t.Fatal("the inbox does not count comments", len(inbox), err)
	}
	reset()

	// Each rule has its own events: a change matches only the rules that list its event.
	set("email", "{}")
	set("web", "{}", "0|||state", "30|||comment,assignment")
	change(mine, "comment", "Comment")
	change(mine, "state", "doing")
	if got := waiting(); got != "web:comment@30 web:state@0" {
		t.Fatal("events of each rule:", got)
	}
	reset()

	// Bundles: everything in one goes out at the same fixed time; the quickest matching rule wins.
	set("web", "{comment,state}", "30", "0|urgent")
	set("inbox", "{comment}", "60")
	exec("UPDATE work_items SET priority='low' WHERE id=$1", mine)
	change(mine, "comment", "One")
	exec("INSERT INTO item_watchers(item_id,person_id,watching) VALUES($1,$2,true)", other, worker)
	change(other, "comment", "Two")
	exec("UPDATE work_items SET priority='urgent' WHERE id=$1", mine)
	change(mine, "comment", "Now")
	if got := waiting(); got != "email:comment@60 email:comment@60 web:comment@30 web:comment@30 web:comment@0" {
		t.Fatal("bundles:", got)
	}
	if got := text("SELECT count(DISTINCT due_at)::text||'/'||bool_and(due_at>now() AND due_at<=now()+interval '30 minutes' AND date_part('minute',due_at)::int%30=0)::text FROM notification_deliveries WHERE person_id=$1 AND provider='web' AND minutes=30", worker); got != "1/true" {
		t.Fatal("one bundle:", got)
	}
	inbox, err = q.ListInbox(ctx, inboxq.ListInboxParams{Actor: worker, Ids: []int64{}})
	if err != nil || len(inbox) != 0 {
		t.Fatal("the inbox bundle waits", len(inbox), err)
	}
	exec("UPDATE inbox_entries SET shown_at=now()")
	inbox, err = q.ListInbox(ctx, inboxq.ListInboxParams{Actor: worker, Ids: []int64{}})
	if err != nil || len(inbox) != 3 {
		t.Fatal("the inbox bundle arrived", len(inbox), err)
	}
	exec("UPDATE people SET time_zone='Asia/Kolkata' WHERE id=$1", worker)
	// Changing a place moves what waits for it to the new rules, and drops what no longer matches.
	set("web", "{comment}", "0")
	if err := notifications.Reschedule(ctx, db, worker, "web"); err != nil {
		t.Fatal(err)
	}
	if got := text("SELECT string_agg(minutes||':'||(due_at<=now()+interval '20 seconds'),',') FROM notification_deliveries WHERE person_id=$1 AND provider='web'", worker); got != "0:true,0:true,0:true" {
		t.Fatal("rescheduled:", got)
	}
	set("web", "{state}", "0")
	if err := notifications.Reschedule(ctx, db, worker, "web"); err != nil {
		t.Fatal(err)
	}
	if got := text("SELECT count(*)::text FROM notification_deliveries WHERE person_id=$1 AND provider='web'", worker); got != "0" {
		t.Fatal("dropped:", got)
	}
	exec("DELETE FROM item_watchers WHERE item_id=$1", other)
	reset()
	// Email takes several rules, each a summary. A change that matches more than one goes once, in the earliest: the
	// daily digest at 08:00 can come before the next three-hour bundle. Only urgent work matches the 15-minute rule.
	exec("DELETE FROM notification_deliveries")
	set("web", "{}")
	set("email", "{comment}", "180", "day@08:00", "15|urgent")
	exec("UPDATE work_items SET priority='low' WHERE id=$1", mine)
	change(mine, "comment", "Low")
	exec("UPDATE work_items SET priority='urgent' WHERE id=$1", mine)
	change(mine, "comment", "Urgent")
	if got, same := emailRules(t, db, worker); got != "180:true,15:true" && got != "every_day:true,15:true" &&
		// When the next three-hour mark is the next quarter hour too, either rule sends at that moment.
		(got != "180:true,180:true" || !same) {
		t.Fatal("email rules:", got)
	}
	exec("UPDATE work_items SET priority='low' WHERE id=$1", mine)
	reset()

	// Seen: a board in front shows a status change, but a mention or a comment counts only once the item is opened.
	set("web", "{state,comment,mention watched}", "0")
	first := text("SELECT coalesce(max(id),0)::text FROM item_activities")
	change(mine, "state", "doing")
	change(mine, "comment", "Read me")
	change(mine, "description", "Look", worker)
	exec("INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) VALUES($1,$2,'state','','waiting')", mine, owner)
	var seenIDs []int64
	rows, err := db.Query(ctx, "SELECT id FROM item_activities WHERE id>$1::bigint ORDER BY id", first)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		seenIDs = append(seenIDs, id)
	}
	// Reading the status changes in another workspace changes nothing; reading them here does.
	var states []int64
	for _, id := range seenIDs {
		if text("SELECT field FROM item_activities WHERE id=$1::bigint", strconv.FormatInt(id, 10)) == "state" {
			states = append(states, id)
		}
	}
	if err := q.MarkChangesRead(ctx, projectsq.MarkChangesReadParams{Key: "TST", Actor: worker, Ids: states}); err != nil {
		t.Fatal(err)
	}
	if got := text("SELECT count(*)::text FROM inbox_queue WHERE recipient_id=$1", worker); got != "0" {
		t.Fatal("a change in the quiet time that was read still waits")
	}
	if got := text(`SELECT string_agg(a.field||':'||(e.read_at IS NOT NULL),',' ORDER BY a.id) FROM inbox_entries e JOIN item_activities a ON a.id=e.activity_id WHERE e.recipient_id=$1`, worker); got != "state:true,comment:false,description:false" {
		t.Fatal("read:", got)
	}
	if got := waiting(); got != "email:comment@60 email:description@60 web:comment@0 web:description@0" {
		t.Fatal("seen changes are not sent:", got)
	}
	// A change that was seen before it reaches the inbox arrives read, and no place sends it.
	change(mine, "state", "done")
	last := text("SELECT max(id)::text FROM item_activities")
	exec("DELETE FROM inbox_entries WHERE activity_id=$1::bigint", last)
	exec("INSERT INTO seen_changes(person_id,activity_id) VALUES($1,$2::bigint)", worker, last)
	if _, err := notifications.AddEntry(ctx, db, notifications.Entry{Recipient: worker, Activity: mustInt(t, last)}); err != nil {
		t.Fatal(err)
	}
	if got := text("SELECT (read_at IS NOT NULL)::text FROM inbox_entries WHERE activity_id=$1::bigint", last); got != "true" {
		t.Fatal("arrives read:", got)
	}
	if got := waiting(); got != "email:comment@60 email:description@60 web:comment@0 web:description@0" {
		t.Fatal("seen before it arrived:", got)
	}
	if err := q.MarkItemSeen(ctx, itemsq.MarkItemSeenParams{ItemID: mine, Key: "TST", Actor: worker}); err != nil {
		t.Fatal(err)
	}
	// Opening the item reads all but its comments, which count once each is read.
	if got := waiting(); got != "email:comment@60 web:comment@0" {
		t.Fatal("opening the item:", got)
	}
	reset()

	// An email with nothing left unseen is not sent, and one with something is.
	var mails []string
	s := app.App{DB: db, Origin: "https://kam.example.test"}
	s.Email = testMailer(func(m email.Message) error { mails = append(mails, m.Text); return nil })
	set("email", "{comment}", "15")
	set("web", "{}")
	change(mine, "comment", "Seen")
	exec("UPDATE inbox_entries SET read_at=now()")
	exec("UPDATE notification_deliveries SET due_at=now() WHERE provider='email'")
	sendEmail := func() error {
		service := notifications.NewService(&s)
		channel, _ := notification.Lookup("email")
		return service.SendChannel(ctx, "email", channel)
	}
	if err := sendEmail(); err != nil || len(mails) != 0 {
		t.Fatal("an email with nothing left", err, mails)
	}
	change(mine, "comment", "Unseen")
	exec("UPDATE notification_deliveries SET due_at=now() WHERE provider='email'")
	if err := sendEmail(); err != nil || len(mails) != 1 || !strings.Contains(mails[0], "Casey commented on TST-1") || !strings.Contains(mails[0], "> Unseen") || strings.Contains(mails[0], "> Seen") {
		t.Fatal("the summary", err, mails)
	}
	if got := waiting(); got != "" {
		t.Fatal("sent:", got)
	}

	// Quiet hours: 22:00 to 08:00 in the person's time zone, past midnight. 2026-12-15 is a Tuesday.
	exec("UPDATE people SET time_zone='Asia/Kolkata' WHERE id=$1", worker)
	exec("INSERT INTO quiet_hours(person_id,enabled) VALUES($1,true)", worker)
	kolkata := mustZone(t, "Asia/Kolkata")
	quiet := decide.Quiet{Enabled: true, Days: []int{0, 1, 2, 3, 4, 5, 6}, Start: 22 * time.Hour, End: 8 * time.Hour, UrgentThrough: true}
	until := func(priority, at string) string {
		t.Helper()
		moment, err := time.Parse("2006-01-02 15:04-07:00", at)
		if err != nil {
			t.Fatal(err)
		}
		end, ok := decide.QuietUntil(&quiet, priority, moment, kolkata)
		if !ok {
			return "-"
		}
		return end.In(kolkata).Format("01-02 15:04")
	}
	for _, c := range [][3]string{
		{"", "2026-12-15 23:00+05:30", "12-16 08:00"},
		{"", "2026-12-16 07:59+05:30", "12-16 08:00"},
		{"", "2026-12-16 08:00+05:30", "-"},
		{"", "2026-12-16 12:00+05:30", "-"},
		{"urgent", "2026-12-15 23:00+05:30", "-"},
		{"high", "2026-12-15 23:00+05:30", "12-16 08:00"},
	} {
		if got := until(c[0], c[1]); got != c[2] {
			t.Errorf("quiet at %s for %q: got %s, want %s", c[1], c[0], got, c[2])
		}
	}
	// Only on the days picked: Wednesday nights, so Tuesday night is not quiet, nor its morning after.
	exec("UPDATE quiet_hours SET days='{3}',urgent_through=false WHERE person_id=$1", worker)
	quiet.Days, quiet.UrgentThrough = []int{3}, false
	if got := until("", "2026-12-15 23:00+05:30") + " " + until("", "2026-12-16 07:00+05:30") + " " + until("urgent", "2026-12-16 23:00+05:30"); got != "- - 12-17 08:00" {
		t.Fatal("days:", got)
	}
	exec("UPDATE quiet_hours SET days='{0,1,2,3,4,5,6}',urgent_through=true WHERE person_id=$1", worker)

	// What arrives in quiet hours is held until they end; urgent items come through; turning them off lets it go.
	set("web", "{comment}", "0")
	set("email", "{comment}")
	exec(`UPDATE quiet_hours SET start_time=((now() AT TIME ZONE 'Asia/Kolkata')-interval '1 hour')::time,
 end_time=((now() AT TIME ZONE 'Asia/Kolkata')+interval '1 hour')::time WHERE person_id=$1`, worker)
	exec("UPDATE work_items SET priority='low' WHERE id=$1", mine)
	change(mine, "comment", "Quiet")
	held := func() string {
		t.Helper()
		return text("SELECT coalesce(string_agg(CASE WHEN due_at>now()+interval '50 minutes' THEN 'held' ELSE 'soon' END,',' ORDER BY activity_id),'') FROM notification_deliveries WHERE person_id=$1", worker)
	}
	if got := held(); got != "held" {
		t.Fatal("quiet hours:", got)
	}
	if got := text("SELECT count(*)::text FROM inbox_entries WHERE recipient_id=$1 AND shown_at<=now() AND activity_id=(SELECT max(id) FROM item_activities)", worker); got != "1" {
		t.Fatal("the inbox still fills:", got)
	}
	exec("UPDATE work_items SET priority='urgent' WHERE id=$1", mine)
	change(mine, "comment", "Urgent anyway")
	if got := held(); got != "held,soon" {
		t.Fatal("urgent through:", got)
	}
	hold := func() {
		t.Helper()
		if err := notifications.RescheduleForQuietHours(ctx, db, worker); err != nil {
			t.Fatal(err)
		}
	}
	// Quiet hours made shorter while inside them let what is held go at their new end; made longer, they hold it longer.
	heldOne := func() string {
		t.Helper()
		return text(`SELECT CASE WHEN due_at<=now()+interval '3 minutes' THEN 'soon' WHEN due_at>now()+interval '170 minutes' THEN 'late'
 ELSE 'held' END FROM notification_deliveries WHERE person_id=$1 ORDER BY activity_id LIMIT 1`, worker)
	}
	ends := func(by string) {
		t.Helper()
		exec("UPDATE quiet_hours SET end_time=((now() AT TIME ZONE 'Asia/Kolkata')+$2::interval)::time WHERE person_id=$1", worker, by)
		hold()
	}
	exec("UPDATE work_items SET priority='low' WHERE id=$1", mine)
	ends("2 minutes")
	if got := heldOne(); got != "soon" {
		t.Fatal("quiet hours shortened:", got)
	}
	ends("3 hours")
	if got := heldOne(); got != "late" {
		t.Fatal("quiet hours lengthened:", got)
	}
	exec("UPDATE quiet_hours SET enabled=false WHERE person_id=$1", worker)
	hold()
	if got := held(); got != "soon,soon" {
		t.Fatal("quiet hours off:", got)
	}
	// Snoozing holds everything too (the item is no longer urgent), until the snooze ends.
	exec("UPDATE work_items SET priority='low' WHERE id=$1", mine)
	snooze := func(until string) {
		t.Helper()
		if n, err := q.SnoozeNotifications(ctx, notificationsq.SnoozeNotificationsParams{PersonID: worker, Until: until}); err != nil || n != 1 {
			t.Fatal(n, err)
		}
		hold()
	}
	snooze("hour")
	if got := held(); got != "held,held" {
		t.Fatal("snoozed:", got)
	}
	snooze("off")
	if got := held(); got != "soon,soon" {
		t.Fatal("snooze off:", got)
	}
	snooze("monday")
	if got := text("SELECT to_char(snoozed_until AT TIME ZONE 'Asia/Kolkata','ID HH24:MI')||' '||(snoozed_until>now() AND snoozed_until<=now()+interval '7 days')::text FROM quiet_hours WHERE person_id=$1", worker); got != "1 08:00 true" {
		t.Fatal("until Monday:", got)
	}
	if n, err := q.SnoozeNotifications(ctx, notificationsq.SnoozeNotificationsParams{PersonID: worker, Until: "forever"}); err != nil || n != 0 {
		t.Fatal("an unknown snooze", n, err)
	}

	// Channels and rules have switches, and a rule of chosen projects that lost them all sends nothing.
	reset()
	set("email", "{}")
	set("web", "{comment}", "0")
	webRules := "FROM notification_channel_settings pl WHERE pl.id=r.place_id AND pl.person_id=$1 AND pl.provider='web'"
	for _, off := range []string{
		"UPDATE notification_rules r SET scope='chosen' " + webRules,
		"UPDATE notification_rules r SET enabled=false " + webRules,
		"UPDATE notification_channels SET enabled=false WHERE provider='web' AND $1::uuid IS NOT NULL",
		"UPDATE notification_channels SET hidden=true WHERE provider='web' AND $1::uuid IS NOT NULL",
	} {
		exec(off, worker)
		change(mine, "comment", "Off")
		if got := waiting(); got != "" {
			t.Fatal(off, got)
		}
		exec("UPDATE notification_channels SET enabled=true,hidden=false")
		set("web", "{comment}", "0")
		clear()
	}
	change(mine, "comment", "On")
	if got := waiting(); got != "web:comment@0" {
		t.Fatal("back on:", got)
	}

	// A reply in a thread where the person wrote is a reply, whether or not they watch the item.
	reset()
	set("email", "{}")
	set("web", "{reply}", "0")
	exec("UPDATE item_watchers SET watching=false WHERE item_id=$1 AND person_id=$2", other, worker)
	exec(addComment, other, worker, "Mine")
	exec(`WITH n AS (SELECT nextval(pg_get_serial_sequence('item_activities','id')) AS id),
 c AS (INSERT INTO item_comments(id,item_id,author_id,body,reply_to) SELECT n.id,$1,$2,'Reply',x.id FROM n,
  (SELECT max(id) AS id FROM item_comments WHERE author_id=$3) x)
INSERT INTO item_activities(id,item_id,actor_id,field,new_value,comment_id) OVERRIDING SYSTEM VALUE SELECT id,$1,$2,'comment','',id FROM n`, other, owner, worker)
	if got := waiting(); got != "web:comment@0" {
		t.Fatal("reply:", got)
	}

	// Leaving a project takes it out of the person's rules; a rule of chosen projects left without any matches nothing,
	// also after they join again.
	reset()
	set("email", "{}")
	set("web", "{comment}", "0||||"+project.ID.String())
	if _, err := q.RemoveProjectMember(ctx, projectsq.RemoveProjectMemberParams{Key: "TST", Email: "worker@example.test", Actor: owner}); err != nil {
		t.Fatal(err)
	}
	if got := text("SELECT r.scope||':'||cardinality(r.projects) FROM notification_rules r JOIN notification_channel_settings pl ON pl.id=r.place_id WHERE pl.person_id=$1 AND pl.provider='web'", worker); got != "chosen:0" {
		t.Fatal("left the project:", got)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member')", project.ID, worker)
	change(mine, "comment", "Back")
	if got := waiting(); got != "" {
		t.Fatal("chosen without projects:", got)
	}

	// Slack's migration makes its channel. At start-up a channel whose provider is gone is hidden and what waited in it
	// is dropped; one that comes back is shown again with what people had set, and gets no second set of defaults.
	if got := text("SELECT bundle||gather_seconds||needs_account::text FROM notification_channels WHERE provider='slack'"); got != "item30true" {
		t.Fatal("Slack's channel:", got)
	}
	if err := all.Register(); err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO notification_channels(provider) VALUES ('gone')")
	exec("INSERT INTO notification_deliveries(person_id,activity_id,provider,due_at) SELECT $1,max(id),'gone',now() FROM item_activities", worker)
	exec("UPDATE notification_channels SET hidden=true WHERE provider='slack'")
	exec("INSERT INTO notification_channel_settings(person_id,provider) VALUES ($1,'slack')", worker)
	if err := notifications.NewService(&s).SyncChannels(ctx); err != nil {
		t.Fatal(err)
	}
	if got := text("SELECT count(*) FROM notification_deliveries WHERE provider='gone'"); got != "0" {
		t.Fatal("waiting in a hidden channel:", got)
	}
	if got := text(`SELECT string_agg(c.provider||':'||c.hidden::text||':'||(SELECT count(*) FROM notification_channel_settings pl JOIN notification_rules r ON r.place_id=pl.id
 WHERE pl.provider=c.provider AND pl.person_id IS NULL),' ' ORDER BY c.provider)||' '||(SELECT count(*) FROM notification_channel_settings WHERE person_id IS NOT NULL AND provider='slack')
 FROM notification_channels c`); got != "email:false:2 gone:true:0 inbox:false:1 slack:false:1 web:false:1 1" {
		t.Fatal("start-up:", got)
	}

	// The list of channels leaves out hidden ones and has the inbox first. Root switches a channel off, and what
	// waits in it goes; the inbox has no switch.
	list, err := notifications.NewService(&s).ChannelList(ctx)
	if err != nil || len(list) != 4 || list[0].Key != "inbox" || !list[0].AlwaysOn || !list[0].Ready {
		t.Fatalf("channels: %+v %v", list, err)
	}
	exec("INSERT INTO notification_deliveries(person_id,activity_id,provider,due_at) SELECT $1,max(id),'email',now() FROM item_activities", worker)
	if n, err := q.SwitchChannel(ctx, notificationsq.SwitchChannelParams{Provider: "email", Enabled: false}); err != nil || n != 1 {
		t.Fatal("switch email:", n, err)
	}
	if got := text("SELECT count(*)||(SELECT enabled::text FROM notification_channels WHERE provider='email') FROM notification_deliveries WHERE provider='email'"); got != "0false" {
		t.Fatal("email off:", got)
	}

	// Each channel says why it can't reach the person: core's reasons first, then the channel's own. What only an
	// admin can change is just not available.
	service := notifications.NewService(&s)
	for kind, want := range map[string]string{
		"email": "Email is currently not available.",
		"web":   "Web push is currently not available.",
		"slack": "Slack is currently not available.",
		"gone":  "Reminders can't be sent by gone.",
	} {
		if why, err := service.Reach(ctx, kind, worker); err != nil || why != want {
			t.Errorf("%s: %q %v", kind, why, err)
		}
	}
	if n, err := q.SwitchChannel(ctx, notificationsq.SwitchChannelParams{Provider: "inbox", Enabled: false}); err != nil || n != 0 {
		t.Fatal("switch inbox:", n, err)
	}
}

// digestOf reads the timing of a test rule: minutes, or a digest as "day@08:00", "week:1@08:00" or "month:31@08:00".
func digestOf(timing string) (schedule string, minutes, day *int, at *string) {
	when, clock, digest := strings.Cut(timing, "@")
	if !digest {
		m, _ := strconv.Atoi(timing)
		return "every_minute", &m, nil, nil
	}
	every, d, hasDay := strings.Cut(when, ":")
	if hasDay {
		n, _ := strconv.Atoi(d)
		day = &n
	}
	return "every_" + every, nil, day, &clock
}

// emailRules are the worker's email deliveries by rule, each with whether it is due when its rule says in their time
// zone, and whether the next three-hour mark is the next quarter hour too.
func emailRules(t *testing.T, db *pgxpool.Pool, worker uuid.UUID) (string, bool) {
	t.Helper()
	var zone string
	var now time.Time
	if err := db.QueryRow(t.Context(), "SELECT coalesce(time_zone,''),now() FROM people WHERE id=$1", worker).Scan(&zone, &now); err != nil {
		t.Fatal(err)
	}
	loc := decide.Zone(zone)
	eight := 8 * time.Hour
	daily, _ := decide.NextDigest(now, loc, "every_day", nil, &eight)
	rows, err := db.Query(t.Context(), "SELECT coalesce(minutes::text,schedule),minutes,due_at FROM notification_deliveries WHERE person_id=$1 AND provider='email' ORDER BY activity_id", worker)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var rule string
		var minutes *int
		var due time.Time
		if err := rows.Scan(&rule, &minutes, &due); err != nil {
			t.Fatal(err)
		}
		want := decide.NextBundle(now, loc, 180)
		if daily.Before(want) {
			want = daily
		}
		if minutes != nil && *minutes == 15 {
			want = decide.NextBundle(now, loc, 15)
		}
		got = append(got, fmt.Sprintf("%s:%t", rule, due.Equal(want)))
	}
	return strings.Join(got, ","), decide.NextBundle(now, loc, 180).Equal(decide.NextBundle(now, loc, 15))
}

func mustInt(t *testing.T, s string) int64 {
	t.Helper()
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	return n
}
