package database

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	accountsq "kam/internal/core/accounts/queries"
	notificationsq "kam/internal/core/notifications/queries"
	projectsq "kam/internal/core/projects/queries"

	"kam/internal/contracts/points/notification"
	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core"
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/app"
	hostservice "kam/internal/core/host"
	itemsservice "kam/internal/core/items"
	"kam/internal/core/notifications"
	"kam/internal/core/notifications/channels/web"
	pilotservice "kam/internal/core/pilot"
	"kam/internal/integrations/all"
	slackprovider "kam/internal/integrations/slack"
	slackkit "kam/internal/libs/slack"
	"kam/internal/platform/email"
	"kam/internal/platform/support"
	"kam/test/fakes"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSlackNotifications(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_SLACK_NOTIFICATIONS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_SLACK_NOTIFICATIONS_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	var initialized bool
	if err := db.QueryRow(ctx, "SELECT to_regclass('people') IS NOT NULL").Scan(&initialized); err != nil || initialized {
		t.Fatalf("need an empty test database: %v", err)
	}
	if err := upToDate(ctx, db); err != nil {
		t.Fatal(err)
	}
	cipher := newSecretKey(t, fakeSecretKey)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	q := newTestQueries(db)
	owner, worker := uuid.New(), uuid.New()
	exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,'owner@example.test','Casey','admin'),($2,'worker@example.test','Jordan','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x", owner, worker)
	if err := startTestSession(ctx, q, "worker", worker); err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,sealed_token) VALUES ('T123','Test','B123',$1)",
		cipher.Seal(nil, nil, []byte("xoxb-fixture"), slackprovider.TokenScope(app.SealScope)))
	exec("WITH l AS (INSERT INTO slack_account_links(person_id,team_id,slack_user_id) VALUES ($1,'T123','U123'),($2,'T123','U456') RETURNING person_id) INSERT INTO notification_accounts(person_id,provider) SELECT person_id,'slack' FROM l", owner, worker)
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member')", project.ID, worker)
	items := make([]uuid.UUID, 12)
	for i := range items {
		items[i] = uuid.New()
		exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,$3,$4,id,$5 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1",
			items[i], project.ID, i+1, fmt.Sprintf("Item <%d>", i+1), owner)
		exec("INSERT INTO item_assignees VALUES ($1,$2)", items[i], worker)
	}
	change := func(item, actor uuid.UUID, field, value string) {
		if field == "comment" {
			exec(addComment, item, actor, value)
			return
		}
		exec("INSERT INTO item_activities(item_id,actor_id,field,new_value) VALUES ($1,$2,$3,$4)", item, actor, field, value)
	}
	arrive := func() { notifyNow(t, db); exec("UPDATE notification_queue SET ready_at=now()"); notifyNow(t, db) }
	due := func() { arrive(); exec("UPDATE notification_deliveries SET due_at=now() WHERE provider='slack'") }

	var messages, updates []string
	fail, editFail := "", ""
	track, limited, refuseBlocks, posts := false, false, false, 0
	oldClient := slackkit.Client
	t.Cleanup(func() { slackkit.Client = oldClient })
	slackkit.Client = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		payload, _ := io.ReadAll(req.Body)
		body := `{"ok":true}`
		if limited {
			return &http.Response{StatusCode: 429, Body: http.NoBody}, nil
		}
		switch {
		case fail != "":
			body = `{"ok":false,"error":"` + fail + `"}`
		case req.URL.Path == "/api/conversations.open":
			channel := map[bool]string{true: "D123", false: "D456"}[strings.Contains(string(payload), "U123")]
			body = `{"ok":true,"channel":{"id":"` + channel + `"}}`
		case req.URL.Path == "/api/chat.postMessage":
			messages = append(messages, string(payload))
			if refuseBlocks && strings.Contains(string(payload), `"blocks"`) {
				body = `{"ok":false,"error":"invalid_blocks"}`
			} else if track {
				posts++
				body = fmt.Sprintf(`{"ok":true,"ts":"1700000000.%06d"}`, posts)
			}
		case req.URL.Path == "/api/chat.update" && editFail != "":
			body = `{"ok":false,"error":"` + editFail + `"}`
		case req.URL.Path == "/api/chat.update":
			updates = append(updates, string(payload))
		default:
			t.Errorf("unexpected API call %s", req.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	s := app.App{DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	if err := all.Register(); err != nil {
		t.Fatal(err)
	}
	s.Cores = map[string]func(string) any{pilotpoint.Surfaces.Name: pilotservice.NewService(&s).Core}
	s.HostServices = hostservice.NewService(&s).Services
	defer allOpen(t, &s)
	run := func(want int) []string {
		t.Helper()
		messages = nil
		if err := notifications.NewService(&s).SendChannel(ctx, slackprovider.Kind, slackprovider.Channel); err != nil && fail == "" {
			t.Fatal(err)
		}
		if len(messages) != want {
			t.Fatalf("want %d messages, got %d: %s", want, len(messages), messages)
		}
		return messages
	}
	queued := func(want int) {
		t.Helper()
		notifyNow(t, db)
		var count int
		if err := db.QueryRow(ctx, "SELECT count(*) FROM notification_deliveries WHERE provider='slack'").Scan(&count); err != nil || count != want {
			t.Fatalf("want %d queued, got %d %v", want, count, err)
		}
	}
	contains := func(message string, parts ...string) {
		t.Helper()
		for _, part := range parts {
			if !strings.Contains(message, part) {
				t.Fatalf("message missing %q: %s", part, message)
			}
		}
	}

	short := func(message string, parts ...string) {
		t.Helper()
		for _, part := range parts {
			if strings.Contains(message, part) {
				t.Fatalf("message has %q: %s", part, message)
			}
		}
	}

	// Only changes worth interrupting for are queued, and never for the person who made them.
	var done string
	if err := db.QueryRow(ctx, "SELECT id::text FROM project_states WHERE project_id=$1 AND state_group='completed'", project.ID).Scan(&done); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO item_watchers(item_id,person_id,watching) SELECT id,created_by,true FROM work_items"); err != nil {
		t.Fatal(err)
	}
	// Web Push and email start as they were before places had rules: off. Email without rules sends nothing.
	exec(`INSERT INTO notification_channel_settings(person_id,provider)
 SELECT m.person_id,x.provider FROM person_roles m CROSS JOIN (VALUES('web'),('email')) x(provider)`)
	change(items[0], owner, "priority", "high")
	change(items[0], owner, "assignee", owner.String())
	queued(0)
	change(items[0], owner, "assignee", worker.String())
	change(items[0], owner, "state", done)
	change(items[0], owner, "comment", "Please check this")
	queued(2) // The status waits until the item is quiet.
	arrive()
	queued(3)
	run(0) // Still inside the grouping delay.
	due()
	contains(run(1)[0], `"channel":"D456"`, "*Casey* assigned this to you", "*Casey* changed the status to ✅ Completed", "*Casey* commented", "TST-1", "pilot_comment", "Open in kam")
	queued(0)
	run(0)

	change(items[0], worker, "comment", "Finished")
	due()
	contains(run(1)[0], `"channel":"D123"`, "*Jordan* commented")

	// While Slack is disconnected nothing waits for it, and people's settings stay: changes after it is connected
	// again reach Slack.
	change(items[0], owner, "comment", "Before disconnecting")
	queued(1)
	exec("UPDATE slack_workspace_connections SET sealed_token=NULL,sealed_signing_secret=NULL,disconnected_at=now()")
	run(0)
	queued(0)
	change(items[0], owner, "comment", "While disconnected")
	queued(0)
	exec("UPDATE slack_workspace_connections SET sealed_token=$1,disconnected_at=NULL",
		cipher.Seal(nil, nil, []byte("xoxb-fixture"), slackprovider.TokenScope(app.SealScope)))
	run(0)
	change(items[0], owner, "comment", "After connecting again")
	due()
	contains(run(1)[0], `"channel":"D456"`, "*Casey* commented")

	// A separate interactive message for each item.
	for _, item := range items {
		change(item, owner, "comment", "Bulk")
	}
	due()
	for _, message := range run(len(items)) {
		contains(message, "*Casey* commented", "pilot_comment", "Open in kam")
	}
	// Reading the inbox or losing access before delivery means no message.
	change(items[0], owner, "comment", "Already seen")
	notifyNow(t, db)
	exec("UPDATE inbox_entries SET read_at=now()")
	due()
	run(0)
	queued(0)
	change(items[0], owner, "comment", "Secret")
	exec("DELETE FROM project_members WHERE person_id=$1", worker)
	due()
	run(0)
	queued(0)
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member')", project.ID, worker)

	// Temporary failures retry and then give up; a missing Slack user gives up at once.
	change(items[0], owner, "comment", "Retry me")
	fail = "internal_error"
	due()
	run(0)
	queued(1)
	run(0)
	fail = ""
	due()
	contains(run(1)[0], "*Casey* commented")
	change(items[0], owner, "comment", "Give up")
	fail = "internal_error"
	for range slackprovider.NotificationAttempts {
		queued(1)
		due()
		run(0)
	}
	queued(0)
	change(items[0], owner, "comment", "Gone")
	fail = "user_not_found"
	due()
	run(0)
	queued(0)
	fail = ""

	// A rule's bundle goes in one message that lists every item.
	exec(`INSERT INTO notification_channel_settings(person_id,provider) VALUES ($1,'slack')`, worker)
	exec(`INSERT INTO notification_rules(place_id,position,minutes,events)
 SELECT id,0,30,'{comment}' FROM notification_channel_settings WHERE person_id=$1 AND provider='slack'`, worker)
	change(items[1], owner, "comment", "First of the bundle")
	change(items[2], owner, "comment", "Second of the bundle")
	due()
	bundle := run(1)[0]
	contains(bundle, "2 updates in kam", "TST-2", "TST-3", "Casey commented")
	if strings.Contains(bundle, "of the bundle") {
		t.Fatal("a bundle shows what a comment says:", bundle)
	}
	exec(`DELETE FROM notification_channel_settings WHERE person_id=$1 AND provider='slack'`, worker)

	var mails []string
	s.Email = testMailer(func(m email.Message) error { mails = append(mails, m.To+" "+m.Text); return nil })
	testCalls := 0
	s.PushTransport = fakes.PushTransport(func(req *http.Request) (*http.Response, error) {
		testCalls++
		if req.URL.Path != "/test" || req.Header.Get("Content-Encoding") != "aes128gcm" {
			t.Errorf("wrong test destination or encoding")
		}
		return &http.Response{StatusCode: 201, Body: http.NoBody}, nil
	})
	handler := core.Handler(s)
	preferences := func(method, path, body string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1/notifications"+path, strings.NewReader(body))
		req.Header.Set("Origin", s.Origin)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: "worker"})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("settings status %d: %s", res.Code, res.Body)
		}
		return res.Body.String()
	}
	place := func(provider, body string, want int) {
		t.Helper()
		preferences("PUT", "/places/"+provider, body, want)
	}
	webDue := func() {
		arrive()
		exec("UPDATE notification_deliveries SET due_at=now() WHERE provider='web'")
		exec("UPDATE browser_notification_windows SET next_at=now()")
	}
	contains(preferences("GET", "", "", 200), `"provider":"slack","customized":false`, `"provider":"web","customized":true`, `"mention unwatched"`)
	place("slack", `{}`, 204)
	place("unknown", `{"rules":[{"events":["comment"]}]}`, 400)
	contains(preferences("PUT", "/places/slack", `{"rules":[{"events":["invalid"]}]}`, 422), `"pointer":"#/rules/0/events"`)
	contains(preferences("PUT", "/places/slack", `{"rules":[{"events":["comment"]},{}]}`, 422), `"pointer":"#/rules/1/events"`)
	contains(preferences("PUT", "/places/slack", `{"rules":[{"minutes":7,"events":["comment"]}]}`, 422), `"pointer":"#/rules/0/minutes"`)
	place("email", `{"rules":[{"minutes":5,"events":["comment"]}]}`, 422)
	place("web", `{"rules":[{"schedule":"every_day","at":"08:00","events":["comment"]}]}`, 422)
	contains(preferences("PUT", "/places/email", `{"rules":[{"schedule":"every_day","at":"08:00","events":["comment"]},{"minutes":0,"events":["comment"]}]}`, 422), `"pointer":"#/rules/1/minutes"`)
	place("email", `{"rules":[{"schedule":"every_day","at":"08:00","events":["comment"]},{"minutes":15,"priorities":["urgent"],"events":["comment"]}]}`, 204)
	place("slack", `{"rules":[{"events":["state"]},{"minutes":60,"events":["comment","assignment"]}]}`, 204)
	contains(preferences("GET", "", "", 200), `"provider":"slack","customized":true,"rules":[{"scope":"all","events":["state"],`, `{"scope":"all","events":["comment","assignment"],`, `"minutes":60,`)
	preferences("POST", "/places/slack/reset", "{}", 204)
	place("email", `{"rules":[]}`, 204)
	preferences("POST", "/places/slack/reset", "{}", 204)
	place("web", `{"rules":[{"events":["state"]}]}`, 204)
	exec("INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) SELECT $1,$2,'state',id::text,$3 FROM project_states WHERE project_id=$4 AND state_group='unstarted'", items[0], owner, done, project.ID)
	webDue()
	contains(preferences("POST", "/web", "{}", 200), `"actorName":"Casey"`, `"field":"state"`)
	due()
	run(1)
	place("web", `{"rules":[{"events":["state","assignment"]}]}`, 204)
	change(items[0], owner, "assignee", worker.String())
	webDue()
	contains(preferences("POST", "/web", "{}", 200), `"field":"assignee"`, `"newValue":"you"`, `"actorName":"Casey"`)
	due()
	contains(run(1)[0], "assigned this to you")
	place("web", `{"rules":[{"events":["state","assignment","comment"]}]}`, 204)
	place("email", `{"rules":[{"minutes":60,"events":["comment"]}]}`, 204)
	delta := func(field, old, next string) {
		exec("INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) VALUES($1,$2,$3,$4,$5)", items[0], owner, field, old, next)
	}
	delta("assignee", "", worker.String())
	delta("assignee", worker.String(), "")
	delta("state", "todo", done)
	delta("state", done, "todo")
	arrive()
	queued(0)
	webDue()
	if preferences("POST", "/web", "{}", 200) != emptyList {
		t.Fatal("reverted alerts escaped")
	}
	delta("priority", "none", "low")
	arrive()
	webDue()
	if preferences("POST", "/web", "{}", 200) != emptyList {
		t.Fatal("no place counts priority yet")
	}
	place("web", `{"rules":[{"events":["state","assignment","comment","priority"]}]}`, 204)
	delta("priority", "low", "medium")
	delta("priority", "medium", "high")
	webDue()
	// Each change is an entry of its own; the newest tells of the run from where it started.
	contains(preferences("POST", "/web", "{}", 200), `"oldValue":"medium"`, `"newValue":"high"`, `"runOldValue":"low"`)
	var history int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM inbox_entries e JOIN item_activities a ON a.id=e.item_activity_id WHERE e.recipient_id=$1 AND a.field='priority' AND a.old_value IN ('low','medium')", worker).Scan(&history); err != nil || history != 2 {
		t.Fatalf("two changes are two entries: %d %v", history, err)
	}
	change(items[0], owner, "comment", "Mistake")
	exec("DELETE FROM item_comments WHERE body='Mistake'")
	queued(0)
	change(items[0], owner, "comment", "Draft")
	exec("UPDATE item_comments SET body='All channels' WHERE body='Draft'")
	change(items[1], owner, "comment", "Second item")
	queued(2)
	var valid bool
	if err := db.QueryRow(ctx, `SELECT bool_and(CASE WHEN provider='email' THEN due_at>now() AND due_at<=now()+interval '60 minutes'
 AND date_part('minute',due_at AT TIME ZONE 'UTC')::int%15=0 ELSE due_at-batch_started BETWEEN
 CASE provider WHEN 'web' THEN interval '10 seconds' ELSE interval '30 seconds' END AND interval '60 seconds' END)
 FROM notification_deliveries`).Scan(&valid); err != nil || !valid {
		t.Fatalf("unexpected provider delay: %v", err)
	}
	if preferences("POST", "/web", "{}", 200) != emptyList {
		t.Fatal("early browser alert")
	}
	emailChannel, _ := notification.Lookup("email")
	sendEmail := func() error { return notifications.NewService(&s).SendChannel(ctx, "email", emailChannel) }
	if err := sendEmail(); err != nil || len(mails) != 0 {
		t.Fatal("early email", err)
	}
	var found bool
	if err := db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM inbox_entries e JOIN notification_deliveries n ON n.person_id=e.recipient_id AND n.activity_id=e.item_activity_id AND n.provider='slack')").Scan(&found); err != nil || !found {
		t.Fatalf("missing inbox entry: %v", err)
	}
	webDue()
	contains(preferences("POST", "/web", "{}", 200), `"field":"comment"`, `"actorName":"Casey"`, `"newValue":"All channels"`)
	if preferences("POST", "/web", "{}", 200) != emptyList {
		t.Fatal("web alert was delivered twice")
	}
	exec("UPDATE notification_deliveries SET due_at=now() WHERE provider='email'")
	if err := sendEmail(); err != nil || len(mails) != 1 || !strings.HasPrefix(mails[0], "worker@example.test 2 updates\n2 updates on 2 items\n") || strings.Count(mails[0], "- Casey commented\n") != 2 ||
		!strings.Contains(mails[0], "TST-1 · Item <1>") || !strings.Contains(mails[0], "TST-2 · Item <2>") || !strings.Contains(mails[0], "Open your inbox: https://kam.example.test/inbox") {
		t.Fatalf("email: %v %v", mails, err)
	}
	due()
	run(2)
	change(items[0], owner, "comment", "Pending")
	exec("UPDATE notification_deliveries SET due_at=now() WHERE provider='web'")
	if preferences("POST", "/web", "{}", 200) != emptyList {
		t.Fatal("browser cooldown ignored")
	}
	place("slack", `{"rules":[{"events":["mention watched","mention unwatched","assignment","due_reminder","overdue_reminder","unblocked","state"]}]}`, 204)
	queued(0)
	webDue()
	contains(preferences("POST", "/web", "{}", 200), `"field":"comment"`)
	change(items[0], owner, "comment", "Muted on Slack")
	queued(0)
	if err := db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM inbox_entries e JOIN item_activities a ON e.item_activity_id=a.id WHERE e.recipient_id=$1 AND coalesce((SELECT c.body FROM item_comments c WHERE c.id=a.comment_id),a.new_value)='Muted on Slack')", worker).Scan(&found); err != nil || !found {
		t.Fatal("mute removed inbox notification")
	}
	change(items[0], worker, "comment", "Owner still receives this")
	due()
	contains(run(1)[0], `"channel":"D123"`)
	place("slack", `{"rules":[{"events":["mention watched","mention unwatched","assignment","due_reminder","overdue_reminder","unblocked","state","priority"]}]}`, 204)
	change(items[0], owner, "priority", "low")
	arrive()
	queued(1)
	for _, provider := range []string{"inbox", "slack", "email", "web"} {
		preferences("POST", "/places/"+provider+"/reset", "{}", 204)
	}
	queued(0)
	if strings.Contains(preferences("GET", "", "", 200), `"customized":true`) {
		t.Fatal("reset failed")
	}
	account := func(path, body string, status int) {
		t.Helper()
		req := httptest.NewRequest("POST", "/api/v1/integrations/slack/account/notifications"+path, strings.NewReader(body))
		req.Header.Set("Origin", s.Origin)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: "worker"})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("want %d, got %d %s", status, res.Code, res.Body)
		}
	}
	set := func(body string, status int) {
		t.Helper()
		account("", body, status)
	}
	test := func(status, sent int) {
		t.Helper()
		messages = nil
		account("/test", "{}", status)
		if len(messages) != sent {
			t.Fatalf("want %d test messages, got %s", sent, messages)
		}
	}
	change(items[0], owner, "comment", "Dropped")
	queued(1)
	test(204, 1)
	contains(messages[0], `"channel":"D456"`, "Test notification", "/settings/notifications")
	queued(1)
	for code, status := range map[string]int{"user_disabled": 410, "missing_scope": 424, "internal_error": 502} {
		fail = code
		test(status, 0)
	}
	fail = ""
	set(`{}`, 422)
	set(`{"enabled":false}`, 204)
	queued(0)
	test(409, 0)
	change(items[0], owner, "comment", "Muted")
	queued(0)
	set(`{"enabled":true}`, 204)
	change(items[0], owner, "comment", "Back")
	queued(1)
	unlink := httptest.NewRequest("POST", "/api/v1/integrations/slack/account/unlink", nil)
	unlink.Header.Set("Origin", s.Origin)
	unlink.AddCookie(&http.Cookie{Name: "kam_access", Value: "worker"})
	unlinked := httptest.NewRecorder()
	handler.ServeHTTP(unlinked, unlink)
	if unlinked.Code != 204 {
		t.Fatalf("unlink: want 204, got %d %s", unlinked.Code, unlinked.Body)
	}
	queued(0)
	test(409, 0)

	// One message per item: later changes edit it, and comments and mentions also reply in its thread.
	track = true
	change(items[3], worker, "comment", "First look")
	due()
	first := run(2)
	contains(first[0], `"channel":"D123"`, "*Jordan* commented", "pilot_comment")
	short(first[0], "First look", "thread_ts")
	contains(first[1], `"channel":"D123"`, `"thread_ts":"1700000000.000001"`, `"text":"*\u003c@U123\u003e Jordan commented*\nFirst look"`,
		`[{"style":{"bold":true},"type":"user","user_id":"U123"},{"text":" ","type":"text"},{"style":{"bold":true},"text":"Jordan commented","type":"text"}]`)
	change(items[3], worker, "state", done)
	due()
	run(0)
	if len(updates) != 1 {
		t.Fatalf("want one edit, got %s", updates)
	}
	contains(updates[0], `"ts":"1700000000.000001"`, `"channel":"D123"`, "*Jordan* commented", "changed the status to ✅ Completed")
	short(updates[0], "First look")
	change(items[3], worker, "comment", "Second look")
	due()
	contains(run(1)[0], `"thread_ts":"1700000000.000001"`, `*\u003c@U123\u003e Jordan commented*\nSecond look`)
	contains(updates[1], "changed the status to ✅ Completed")
	if strings.Count(updates[1], "*Jordan* commented") != 2 {
		t.Fatal("an edit shows every change:", updates[1])
	}
	short(updates[1], "First look", "Second look")
	// The reply keeps the formatting, and names people and items.
	change(items[3], worker, "comment", "**Bold** and `code`, [@Casey](person:"+owner.String()+") see [#TST-2](item:"+items[1].String()+")\n\n- one\n- two")
	change(items[3], worker, "comment", "Another one")
	due()
	reply := run(1)[0]
	contains(reply, `Jordan commented and mentioned you*\nBold and code, @Casey see #TST-2 one two\n*Jordan commented*\nAnother one"`)
	contains(reply, `"text":"Bold"`, `"style":{"code":true}`, `"text":"@Casey"`, `"text":"#TST-2"`, `"rich_text_list"`, `"text":"Another one"`)
	if strings.Count(reply, `{"style":{"bold":true},"text":"Jordan commented`) != 2 || strings.Contains(reply, "person:") || strings.Contains(reply, "Read the rest") {
		t.Fatal("two comments in one reply:", reply)
	}
	// Someone who is named reads that, and not only that there is a comment.
	change(items[3], worker, "comment", "Over to [@Casey](person:"+owner.String()+")")
	due()
	contains(run(1)[0], `{"style":{"bold":true},"text":"Jordan commented and mentioned you","type":"text"}`)
	contains(updates[len(updates)-1], "*Jordan* commented and mentioned you")
	// A long comment ends at a line, with a link to the rest.
	change(items[3], worker, "comment", strings.Repeat("A line of a long comment.\n", 100)+"The end")
	due()
	reply = run(1)[0]
	contains(reply, "A line of a long comment.", "|Read the rest in kam", "/projects/TST?item="+items[3].String())
	short(reply, "The end")
	exec("UPDATE people SET name='Jor*dan' WHERE id=$1", worker)
	change(items[3], worker, "comment", "Starred")
	due()
	contains(run(1)[0], `*\u003c@U123\u003e Jor∗dan commented*\nStarred`, `"text":"Jor*dan commented"`)
	exec("UPDATE people SET name='Jordan' WHERE id=$1", worker)
	// Slack may refuse the blocks. The start of the comment still arrives.
	refuseBlocks = true
	change(items[3], worker, "comment", "Refused look")
	due()
	refused := run(3)
	contains(refused[2], `Jordan commented*\nRefused look`)
	short(refused[2], `"blocks"`)
	refuseBlocks = false
	// A reaction to your comment also replies in the thread.
	exec(`INSERT INTO notification_channel_settings(person_id,provider) VALUES ($1,'slack')`, owner)
	exec(`INSERT INTO notification_rules(place_id,position,minutes,events)
 SELECT id,0,0,'{comment,reaction}' FROM notification_channel_settings WHERE person_id=$1 AND provider='slack'`, owner)
	var mine int64
	if err := db.QueryRow(ctx, addComment, items[3], owner, "Mine").Scan(&mine); err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := itemsservice.React(ctx, tx, itemsservice.Reaction{Actor: worker, Key: "TST", Item: items[3], Comment: mine, Emoji: "🎉", Added: true}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	due()
	contains(run(1)[0], `"thread_ts":"1700000000.000001"`, `*\u003c@U123\u003e Jordan reacted 🎉 to your comment*\nMine`, `{"text":"Mine","type":"text"}`)
	exec(`DELETE FROM notification_channel_settings WHERE person_id=$1 AND provider='slack'`, owner)
	// A week later the next change starts a new message, and so does one whose edit fails.
	exec("UPDATE slack_item_messages SET posted_at=now()-interval '8 days'")
	change(items[3], worker, "comment", "Next week")
	due()
	if m := run(2); strings.Contains(m[0], "thread_ts") || strings.Count(m[0], "*Jordan* commented") != 1 || !strings.Contains(m[1], "Next week") {
		t.Fatal("a new message after a week:", m)
	}
	editFail = "message_not_found"
	change(items[3], worker, "comment", "Lost")
	due()
	contains(run(2)[1], "Lost")
	editFail = ""
	tracked := func() string {
		t.Helper()
		var ts string
		if err := db.QueryRow(ctx, "SELECT ts||'/'||cardinality(activity_ids) FROM slack_item_messages WHERE person_id=$1 AND item_id=$2", owner, items[3]).Scan(&ts); err != nil {
			t.Fatal(err)
		}
		return ts
	}
	if got := tracked(); got != "1700000000.000012/1" {
		t.Fatal("the new message is tracked:", got)
	}
	// When Slack asks to slow down, the item waits a little and the attempt does not count.
	limited = true
	change(items[3], worker, "comment", "Slow")
	due()
	run(0)
	var waits string
	if err := db.QueryRow(ctx, "SELECT string_agg(attempts||':'||(due_at>now()),',') FROM notification_deliveries WHERE person_id=$1 AND provider='slack'", owner).Scan(&waits); err != nil || waits != "0:true" {
		t.Fatal("rate limited:", waits, err)
	}
	limited = false
	due()
	contains(run(1)[0], `"thread_ts":"1700000000.000012"`, "Slow")
	if got := tracked(); got != "1700000000.000012/2" {
		t.Fatal("edited again:", got)
	}
	track = false

	if err := startTestSession(ctx, q, "owner", owner); err != nil {
		t.Fatal(err)
	}
	configure := func(token string, status int) {
		req := httptest.NewRequest("POST", "/api/v1/integrations/delivery/push", strings.NewReader(`{"contact":"admin@example.test"}`))
		req.Header.Set("Origin", s.Origin)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: token})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("push config %d", res.Code)
		}
	}
	configure("worker", 403)
	configure("owner", 204)
	d, err := q.DeliveryStatus(ctx, uuid.Nil)
	if err != nil || !d.Push || d.PublicKey == "" {
		t.Fatal("missing push key", err)
	}
	peer, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	body := fmt.Sprintf(`{"publicKey":"%s","subscription":{"endpoint":"https://fcm.googleapis.com/test","keys":{"p256dh":"%s","auth":"BTBZMqHH6r4Tts7J_aSIgg"}}}`, d.PublicKey, notifications.Push64.EncodeToString(peer.PublicKey().Bytes()))
	preferences("POST", "/device/test", "{}", 409)
	preferences("POST", "/device", body, 204)
	if err := startTestSession(ctx, q, "other-browser", worker); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/v1/notifications/device/test", nil)
	req.Header.Set("Origin", s.Origin)
	req.AddCookie(&http.Cookie{Name: "kam_access", Value: "other-browser"})
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if res.Code != 409 || testCalls != 0 {
		t.Fatal("unregistered session could send a push")
	}
	preferences("POST", "/device/test", "{}", 204)
	if testCalls != 1 {
		t.Fatal("expected one test notification")
	}
	// Web Push tells of comments when a rule asks for them.
	place("web", `{"rules":[{"minutes":0,"events":["comment"],"priorities":[],"relations":[],"projects":[]}]}`, 204)
	change(items[0], owner, "comment", "Push check")
	webDue()
	groups, err := q.DuePush(ctx)
	if err != nil || len(groups) != 1 {
		t.Fatalf("expected push group %v %v", groups, err)
	}
	if preferences("POST", "/web", "{}", 200) != emptyList {
		t.Fatal("legacy client claimed push")
	}
	calls := 0
	client := &http.Client{Transport: fakes.PushTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls == 1 {
			return &http.Response{StatusCode: 503, Body: http.NoBody}, nil
		}
		return &http.Response{StatusCode: 410, Body: http.NoBody}, nil
	})}
	if err := notifications.NewService(&s).PushTo(ctx, client, groups[0].PersonID, web.Message); err != nil || calls != 1 {
		t.Fatal("delivery failed", err)
	}
	webDue()
	if err := notifications.NewService(&s).PushTo(ctx, client, groups[0].PersonID, web.Message); err != nil || calls != 2 {
		t.Fatal("retry failed", err)
	}
	noDevices := func() {
		devices, err := q.PushDevices(ctx, notificationsq.PushDevicesParams{PersonID: worker})
		if err != nil || len(devices) != 0 {
			t.Fatal("expected no devices", err)
		}
	}
	noDevices()
	preferences("POST", "/device", body, 204)
	if err := q.EndGrantOfToken(ctx, accountsq.EndGrantOfTokenParams{TokenHash: support.Digest("worker"), AppID: oauth.WebApp}); err != nil {
		t.Fatal(err)
	}
	noDevices()
}

type testMailer func(email.Message) error

func (f testMailer) Send(_ context.Context, m email.Message) error { return f(m) }

func (testMailer) About() email.About { return email.About{Provider: "Test"} }
