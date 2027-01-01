package database

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/core/discussions"
	hostservice "kam/internal/core/host"
	projectsq "kam/internal/core/projects/queries"
	slackprovider "kam/internal/integrations/slack"
	slackkit "kam/internal/libs/slack"
	"kam/test/fakes"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Slack's events of a synced channel become stored messages and members, and nothing else is stored. Someone who
// manages discussions adds a channel that kam's app is in, and its members read it.
func TestSlackDiscussions(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_SLACK_DISCUSSIONS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_SLACK_DISCUSSIONS_DATABASE_URL to an empty test database")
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
	count := func(want int, sql string, args ...any) {
		t.Helper()
		var got int
		if err := db.QueryRow(ctx, sql, args...).Scan(&got); err != nil || got != want {
			t.Fatalf("%s: want %d, got %d %v", sql, want, got, err)
		}
	}
	admin, member := uuid.New(), uuid.New()
	exec(`WITH x(id,email,name,role) AS (VALUES ($1::uuid,'admin@example.test','Casey','admin'),($2,'member@example.test','Jordan','member')),
 p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x`, admin, member)
	q := newTestQueries(db)
	for token, person := range map[string]uuid.UUID{"admin": admin, "member": member} {
		if err := startTestSession(ctx, q, token, person); err != nil {
			t.Fatal(err)
		}
	}
	secret := []byte("signing")
	exec("INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,sealed_token,sealed_signing_secret) VALUES ('T123','Acme','B123',$1,$2)",
		cipher.Seal(nil, nil, []byte("xoxb-fixture"), slackprovider.TokenScope(app.SealScope)), cipher.Seal(nil, nil, secret, slackprovider.SigningScope(app.SealScope)))
	// Linked before core kept whose an account is: the hourly job tells it.
	exec("INSERT INTO slack_account_links(person_id,team_id,slack_user_id) VALUES ($1,'T123','U0001'),($2,'T123','U0002')", admin, member)

	calls := map[string]int{}
	plan := fakes.SlackFile{ID: "F0001", Name: "plan.pdf", MimeType: "application/pdf", Content: "%PDF-1.7 the plan"}
	workspace := &fakes.Slack{Files: []fakes.SlackFile{plan}}
	// notices are the messages kam posts, changed the notices it changes in place, and answers what a press of a
	// button is answered with.
	var notices, changed, answers []string
	oldClient := slackkit.Client
	t.Cleanup(func() { slackkit.Client = oldClient })
	slackkit.Client = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		calls[req.URL.Path]++
		body := `{"ok":true}`
		if req.URL.Host == "hooks.slack.com" {
			payload, _ := io.ReadAll(req.Body)
			answers = append(answers, string(payload))
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("ok"))}, nil
		}
		switch req.URL.Path {
		case "/api/chat.update":
			payload, _ := io.ReadAll(req.Body)
			changed = append(changed, string(payload))
		case "/api/users.info":
			names := map[string]string{"U0001": "Casey at Slack", "U0002": "Jordan at Slack", "U0009": "Sam Guest"}
			body = `{"ok":true,"user":{"id":"` + req.URL.Query().Get("user") + `","real_name":"` + names[req.URL.Query().Get("user")] + `"}}`
		case "/api/users.list":
			body = `{"ok":true,"members":[{"id":"U0001","real_name":"Casey at Slack"},{"id":"U0009","real_name":"Sam Guest"}]}`
		case "/api/conversations.info":
			body = `{"ok":true,"channel":{"id":"C777","name":"design","is_member":true}}`
		case "/api/conversations.members":
			body = `{"ok":true,"members":["U0001","U0009"]}`
		case "/api/chat.postMessage":
			payload, _ := io.ReadAll(req.Body)
			notices = append(notices, string(payload))
		default:
			if req.URL.Host != "files.slack.com" && req.URL.Path != "/api/files.info" {
				t.Errorf("unexpected API call %s", req.URL.Path)
			}
			return workspace.RoundTrip(req)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	storage, _ := newTestStorage(t)
	s := app.App{DB: db, Attachments: storage, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	s.HostServices = hostservice.NewService(&s).Services
	defer allOpen(t, &s)
	handler := core.Handler(s)
	events := 0
	send := func(event map[string]any) {
		t.Helper()
		events++
		body, _ := json.Marshal(map[string]any{"type": "event_callback", "team_id": "T123", "event_id": fmt.Sprintf("Ev%04d", events), "event": event})
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/slack/events", strings.NewReader(string(body)))
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		mac := hmac.New(sha256.New, secret)
		mac.Write([]byte("v0:" + timestamp + ":" + string(body)))
		req.Header.Set("X-Slack-Request-Timestamp", timestamp)
		req.Header.Set("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil)))
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != 200 {
			t.Fatalf("the event %v answered %d %s", event, res.Code, res.Body)
		}
	}
	message := func(channel, ts string, more map[string]any) map[string]any {
		event := map[string]any{"type": "message", "channel": channel, "channel_type": "channel", "user": "U0009", "ts": ts, "text": "Deploy on Friday"}
		for name, value := range more {
			event[name] = value
		}
		return event
	}
	call := func(who, method, path, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Origin", s.Origin)
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: who})
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != status {
			t.Fatalf("%s %s as %s: want %d, got %d %s", method, path, who, status, res.Code, res.Body)
		}
		return res.Body.String()
	}
	stored := "SELECT count(*) FROM discussion_messages m JOIN discussion_channels c ON c.id=m.channel_id WHERE c.key=$1"

	// A channel kam does not sync: the event is answered, nothing is stored, and Slack is asked nothing.
	exec("INSERT INTO discussion_channels(kind,source,key,name) VALUES ('external','slack','C0OFF','random')")
	send(message("C0OFF", "1700000000.000100", nil))
	send(message("C0NONE", "1700000000.000100", nil))
	count(0, "SELECT count(*) FROM discussion_messages")
	if len(calls) != 0 {
		t.Fatalf("an event that is not synced asks Slack nothing: %v", calls)
	}

	// Who manages discussions adds a channel kam's app is in: its members are read, and Slack posts the notice.
	call("member", "POST", "/api/v1/discussions/channels", `{"source":"slack","key":"C777","sync":"channel"}`, 403)
	added := call("admin", "POST", "/api/v1/discussions/channels", `{"source":"slack","key":"C777","sync":"channel"}`, 201)
	var channel struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal([]byte(added), &channel); err != nil {
		t.Fatal(err)
	}
	count(1, "SELECT count(*) FROM discussion_channels WHERE key='C777' AND workspace='T123' AND name='design' AND sync='channel' AND members_synced_at IS NOT NULL")
	count(2, "SELECT count(*) FROM discussion_members m JOIN discussion_channels c ON c.id=m.channel_id WHERE c.key='C777'")
	if len(notices) != 1 || !strings.Contains(notices[0], `"channel":"C777"`) || !strings.Contains(notices[0], "Sync on, by Casey.") || !strings.Contains(notices[0], `"action_id":"sync:off"`) || !strings.Contains(notices[0], "Turn off") {
		t.Fatalf("the channel is told that it is synced: %v", notices)
	}

	// A message of the synced channel is stored as Markdown, with its author by Slack's name and its file.
	send(message("C777", "1700000000.000100", map[string]any{"text": "*Deploy* on Friday <@U0002>", "files": []map[string]any{plan.Shared()}}))
	count(1, stored+" AND m.key='1700000000.000100' AND m.thread_key=m.key AND m.text='**Deploy** on Friday @Jordan at Slack' AND m.edited_at IS NULL", "C777")
	count(1, "SELECT count(*) FROM discussion_messages m JOIN discussion_people p ON p.id=m.author_id WHERE p.key='U0009' AND p.workspace='T123' AND p.kind='person' AND p.name='Sam Guest' AND p.person_id IS NULL")
	// A secret never reaches the store.
	send(message("C777", "1700000000.000200", map[string]any{"thread_ts": "1700000000.000100", "text": "the token is xoxb-1234567890-abcdefghij"}))
	count(1, stored+" AND m.key='1700000000.000200' AND m.thread_key='1700000000.000100' AND m.text NOT LIKE '%xoxb%'", "C777")
	// Slack sending an event twice changes nothing.
	send(message("C777", "1700000000.000200", map[string]any{"thread_ts": "1700000000.000100", "text": "the token is xoxb-1234567890-abcdefghij"}))
	count(2, stored, "C777")
	// kam's own app and another app are told apart; Slack's own notices are left out.
	send(message("C777", "1700000000.000300", map[string]any{"subtype": "bot_message", "bot_id": "B123", "username": "kam", "user": nil}))
	send(message("C777", "1700000000.000400", map[string]any{"bot_id": "B999", "bot_profile": map[string]any{"name": "Deploy Bot"}, "user": nil}))
	send(message("C777", "1700000000.000500", map[string]any{"subtype": "channel_join", "text": "joined"}))
	count(1, "SELECT count(*) FROM discussion_messages m JOIN discussion_people p ON p.id=m.author_id WHERE m.key='1700000000.000300' AND p.key='B123' AND p.kind='self'")
	count(1, "SELECT count(*) FROM discussion_messages m JOIN discussion_people p ON p.id=m.author_id WHERE m.key='1700000000.000400' AND p.key='B999' AND p.kind='app' AND p.name='Deploy Bot'")
	count(4, stored, "C777")

	// The fetch round gets the file from Slack with the bot token.
	if worked, err := discussions.NewService(&s).FetchFile(ctx); err != nil || !worked {
		t.Fatalf("the file is fetched: %t %v", worked, err)
	}
	var file string
	if err := db.QueryRow(ctx, "SELECT file_id::text FROM discussion_message_files WHERE key='F0001' AND due_at IS NULL").Scan(&file); err != nil {
		t.Fatal(err)
	}

	// An edit replaces the text; a delete removes the row.
	send(map[string]any{"type": "message", "subtype": "message_changed", "channel": "C777", "channel_type": "channel", "ts": "1700000100.000000",
		"message": map[string]any{"user": "U0009", "ts": "1700000000.000100", "text": "Deploy on Monday", "files": []map[string]any{plan.Shared()}, "edited": map[string]any{"user": "U0009", "ts": "1700000090.000000"}}})
	count(1, stored+" AND m.key='1700000000.000100' AND m.text='Deploy on Monday' AND m.edited_at IS NOT NULL", "C777")
	send(map[string]any{"type": "message", "subtype": "message_deleted", "channel": "C777", "channel_type": "channel", "ts": "1700000200.000000",
		"deleted_ts": "1700000000.000400", "previous_message": map[string]any{"ts": "1700000000.000400"}})
	count(0, stored+" AND m.key='1700000000.000400'", "C777")
	count(3, stored, "C777")

	// Its members read it once core knows whose their Slack accounts are: the job tells it for accounts linked before.
	at := "/api/v1/discussions/channels/" + channel.ID
	call("admin", "GET", at+"/messages", "", 200)
	if body := call("admin", "GET", at+"/messages", "", 200); strings.Contains(body, "Deploy on Monday") {
		t.Fatalf("an account core does not know the owner of reads nothing: %s", body)
	}
	plug := s.Plug(slackprovider.New())
	plug.Worked = func(_ context.Context, _, doing string, err error) {
		if err != nil {
			t.Fatalf("%s: %v", doing, err)
		}
	}
	for _, job := range slackprovider.New().Jobs(plug) {
		if job.Name == "slack account owners" {
			job.Round(ctx)
		}
	}
	count(2, "SELECT count(*) FROM discussion_people WHERE source='slack' AND workspace='T123' AND person_id IS NOT NULL")
	body := call("admin", "GET", at+"/messages", "", 200)
	for _, want := range []string{"Deploy on Monday", `"name":"Sam Guest"`, `"kind":"self"`, `"url":"https://app.slack.com/archives/C777/p1700000000000100"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("the member reads %q: %s", want, body)
		}
	}
	call("member", "GET", at+"/messages", "", 404)
	if !strings.Contains(body, `"state":"stored"`) || !strings.Contains(body, at+"/files/"+file) {
		t.Fatalf("the member reads the message's file: %s", body)
	}
	// A member opens the file, and nobody else.
	if got := call("admin", "GET", at+"/files/"+file, "", 200); got != plan.Content {
		t.Fatalf("the file holds %q", got)
	}
	call("member", "GET", at+"/files/"+file, "", 404)

	// Joining opens the channel, and leaving closes it.
	send(map[string]any{"type": "member_joined_channel", "user": "U0002", "channel": "C777", "channel_type": "C", "team": "T123"})
	call("member", "GET", at+"/messages", "", 200)
	call("member", "GET", at+"/files/"+file, "", 200)
	if members := call("member", "GET", at+"/members", "", 200); !strings.Contains(members, `"name":"Jordan"`) || !strings.Contains(members, `"name":"Sam Guest"`) {
		t.Fatalf("the members read %s", members)
	}
	send(map[string]any{"type": "member_left_channel", "user": "U0002", "channel": "C777", "channel_type": "C", "team": "T123"})
	call("member", "GET", at+"/messages", "", 404)
	call("member", "GET", at+"/files/"+file, "", 404)
	count(1, "SELECT count(*) FROM discussion_people WHERE key='U0002' AND person_id=$1", member)
	// Someone joining a channel kam does not know leaves nothing behind.
	send(map[string]any{"type": "member_joined_channel", "user": "U0002", "channel": "C0NONE", "channel_type": "C", "team": "T123"})
	count(0, "SELECT count(*) FROM discussion_members m JOIN discussion_people p ON p.id=m.discussion_person_id WHERE p.key='U0002'")

	// The notice is a message of the channel too. Turning sync off in kam changes that message: it says who turned it
	// off, and has no button.
	send(message("C777", "1700000250.000000", map[string]any{"subtype": "bot_message", "bot_id": "B123", "username": "kam", "user": nil, "text": "Sync on, by Casey."}))
	// With sync off nothing more is stored, an edit and a delete included; what is stored stays.
	call("admin", "POST", at+"/sync", `{"sync":"off"}`, 204)
	if len(notices) != 1 || len(changed) != 1 || !strings.Contains(changed[0], `"ts":"1700000250.000000"`) || !strings.Contains(changed[0], "Sync off, by Casey.") || strings.Contains(changed[0], "Turn off") {
		t.Fatalf("the notice says that sync is off, in place: %v %v", changed, notices)
	}
	send(message("C777", "1700000300.000000", nil))
	send(map[string]any{"type": "message", "subtype": "message_deleted", "channel": "C777", "channel_type": "channel", "ts": "1700000400.000000",
		"deleted_ts": "1700000000.000100", "previous_message": map[string]any{"ts": "1700000000.000100"}})
	count(4, stored, "C777")

	// Only a thread that is linked to a work item is stored in a channel that keeps linked threads.
	exec("UPDATE discussion_channels SET sync='thread' WHERE key='C777'")
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: admin})
	if err != nil {
		t.Fatal(err)
	}
	exec(`WITH item AS (INSERT INTO work_items(project_id,number,title,state_id,created_by)
  SELECT $1,1,'Fix login',id,$2 FROM project_states WHERE project_id=$1 ORDER BY position LIMIT 1 RETURNING id)
 INSERT INTO item_discussion_links(item_id,channel_id,thread_key) SELECT item.id,c.id,'1700000500.000000' FROM item,discussion_channels c WHERE c.key='C777'`, project.ID, admin)
	send(message("C777", "1700000500.000100", map[string]any{"thread_ts": "1700000500.000000", "text": "in the synced thread"}))
	send(message("C777", "1700000600.000000", map[string]any{"text": "outside it"}))
	count(1, stored+" AND m.text='in the synced thread'", "C777")
	count(5, stored, "C777")

	// Turning sync on again posts a new notice. Its button turns sync off for who manages discussions, and the notice
	// becomes the line that says so; anyone else is told alone, and nothing changes.
	call("admin", "POST", at+"/sync", `{"sync":"channel"}`, 204)
	if len(notices) != 2 || !strings.Contains(notices[1], "Sync on, by Casey.") {
		t.Fatalf("sync on again is a new notice: %v", notices)
	}
	press := func(member, value, thread string) string {
		t.Helper()
		payload, _ := json.Marshal(map[string]any{"type": "block_actions", "team": map[string]any{"id": "T123"}, "user": map[string]any{"id": member}, "channel": map[string]any{"id": "C777"},
			"container": map[string]any{"type": "message"}, "message": map[string]any{"ts": "1700000700.000000", "thread_ts": thread, "blocks": []map[string]any{{"type": "section"}, {"type": "actions"}}},
			"response_url": "https://hooks.slack.com/actions/T123/123/fixture", "actions": []map[string]any{{"action_id": "sync:off", "value": value}}})
		form := url.Values{"payload": {string(payload)}}.Encode()
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/slack/interactions", strings.NewReader(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		mac := hmac.New(sha256.New, secret)
		mac.Write([]byte("v0:" + timestamp + ":" + form))
		req.Header.Set("X-Slack-Request-Timestamp", timestamp)
		req.Header.Set("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil)))
		res := httptest.NewRecorder()
		answers = nil
		handler.ServeHTTP(res, req)
		if res.Code != 200 || len(answers) != 1 {
			t.Fatalf("Turn off by %s answered %d %s, and Slack %v", member, res.Code, res.Body, answers)
		}
		return answers[0]
	}
	works := fmt.Sprintf(`{"u":%d}`, time.Now().Add(time.Hour).Unix())
	if answer := press("U0002", works, ""); !strings.Contains(answer, `"response_type":"ephemeral"`) || !strings.Contains(answer, "manages discussions") || strings.Contains(answer, `"replace_original":true`) {
		t.Fatalf("someone who does not manage discussions is told so alone: %s", answer)
	}
	if answer := press("U0009", works, ""); !strings.Contains(answer, `"response_type":"ephemeral"`) || !strings.Contains(answer, "Link your Slack account") {
		t.Fatalf("someone without an account of kam is told so alone: %s", answer)
	}
	count(1, "SELECT count(*) FROM discussion_channels WHERE key='C777' AND sync='channel'")
	if answer := press("U0001", fmt.Sprintf(`{"u":%d}`, time.Now().Add(-time.Hour).Unix()), ""); !strings.Contains(answer, "expired") || strings.Contains(answer, `"type":"actions"`) {
		t.Fatalf("a button that stopped working only loses its place: %s", answer)
	}
	count(1, "SELECT count(*) FROM discussion_channels WHERE key='C777' AND sync='channel'")
	if answer := press("U0001", works, ""); !strings.Contains(answer, `"replace_original":true`) || !strings.Contains(answer, "Sync off, by Casey.") || strings.Contains(answer, "sync:off") {
		t.Fatalf("the notice becomes the line that sync is off: %s", answer)
	}
	// The channel keeps its linked threads.
	count(1, "SELECT count(*) FROM discussion_channels WHERE key='C777' AND sync='thread' AND import_due_at IS NULL")

	// Under the notice of a thread, the button stops the thread's sync to its work item for who may edit the item.
	synced := fmt.Sprintf(`{"i":"TST-1","u":%d}`, time.Now().Add(time.Hour).Unix())
	if answer := press("U0009", synced, "1700000500.000000"); !strings.Contains(answer, `"response_type":"ephemeral"`) {
		t.Fatalf("someone without an account of kam is told so alone: %s", answer)
	}
	count(1, "SELECT count(*) FROM item_discussion_links")
	if answer := press("U0001", synced, "1700000500.000000"); !strings.Contains(answer, `"replace_original":true`) || !strings.Contains(answer, "Sync off, by Casey.") {
		t.Fatalf("the thread's notice becomes the line that sync is off: %s", answer)
	}
	count(0, "SELECT count(*) FROM item_discussion_links")

	// Removing the thread from the item in kam changes the thread's notice in place.
	exec("INSERT INTO item_discussion_links(item_id,channel_id,thread_key,linked_by) SELECT w.id,c.id,'1700000500.000000',$1 FROM work_items w,discussion_channels c WHERE c.key='C777'", admin)
	send(message("C777", "1700000550.000000", map[string]any{"thread_ts": "1700000500.000000", "subtype": "bot_message", "bot_id": "B123", "username": "kam", "user": nil, "text": "Synced to TST-1 by Casey."}))
	var item, link string
	if err := db.QueryRow(ctx, "SELECT item_id::text,id::text FROM item_discussion_links").Scan(&item, &link); err != nil {
		t.Fatal(err)
	}
	call("admin", "POST", "/api/v1/projects/TST/items/"+item+"/discussion-links/"+link+"/remove", "", 204)
	if len(changed) != 2 || !strings.Contains(changed[1], `"ts":"1700000550.000000"`) || !strings.Contains(changed[1], "Sync off, by Casey.") {
		t.Fatalf("the thread's notice says that sync is off, in place: %v", changed)
	}
	count(0, "SELECT count(*) FROM item_discussion_links")
}
