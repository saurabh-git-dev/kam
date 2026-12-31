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
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"kam/internal/core"
	"kam/internal/core/app"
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
	var notices []string
	oldClient := slackkit.Client
	t.Cleanup(func() { slackkit.Client = oldClient })
	slackkit.Client = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		calls[req.URL.Path]++
		body := `{"ok":true}`
		switch req.URL.Path {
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
			t.Errorf("unexpected API call %s", req.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	s := app.App{DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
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
	if len(notices) != 1 || !strings.Contains(notices[0], `"channel":"C777"`) || !strings.Contains(notices[0], "Casey turned sync on") {
		t.Fatalf("the channel is told that it is synced: %v", notices)
	}

	// A message of the synced channel is stored as plain text, with its author by Slack's name.
	send(message("C777", "1700000000.000100", map[string]any{"text": "*Deploy* on Friday <@U0002>", "files": []map[string]any{{"id": "F1", "name": "plan.pdf"}}}))
	count(1, stored+" AND m.key='1700000000.000100' AND m.thread_key=m.key AND m.text=E'Deploy on Friday @Jordan at Slack\\nFile: plan.pdf' AND m.edited_at IS NULL", "C777")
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

	// An edit replaces the text; a delete removes the row.
	send(map[string]any{"type": "message", "subtype": "message_changed", "channel": "C777", "channel_type": "channel", "ts": "1700000100.000000",
		"message": map[string]any{"user": "U0009", "ts": "1700000000.000100", "text": "Deploy on Monday", "edited": map[string]any{"user": "U0009", "ts": "1700000090.000000"}}})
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

	// Joining opens the channel, and leaving closes it.
	send(map[string]any{"type": "member_joined_channel", "user": "U0002", "channel": "C777", "channel_type": "C", "team": "T123"})
	call("member", "GET", at+"/messages", "", 200)
	if members := call("member", "GET", at+"/members", "", 200); !strings.Contains(members, `"name":"Jordan"`) || !strings.Contains(members, `"name":"Sam Guest"`) {
		t.Fatalf("the members read %s", members)
	}
	send(map[string]any{"type": "member_left_channel", "user": "U0002", "channel": "C777", "channel_type": "C", "team": "T123"})
	call("member", "GET", at+"/messages", "", 404)
	count(1, "SELECT count(*) FROM discussion_people WHERE key='U0002' AND person_id=$1", member)
	// Someone joining a channel kam does not know leaves nothing behind.
	send(map[string]any{"type": "member_joined_channel", "user": "U0002", "channel": "C0NONE", "channel_type": "C", "team": "T123"})
	count(0, "SELECT count(*) FROM discussion_members m JOIN discussion_people p ON p.id=m.discussion_person_id WHERE p.key='U0002'")

	// With sync off nothing more is stored, an edit and a delete included; what is stored stays.
	call("admin", "POST", at+"/sync", `{"sync":"off"}`, 204)
	send(message("C777", "1700000300.000000", nil))
	send(map[string]any{"type": "message", "subtype": "message_deleted", "channel": "C777", "channel_type": "channel", "ts": "1700000400.000000",
		"deleted_ts": "1700000000.000100", "previous_message": map[string]any{"ts": "1700000000.000100"}})
	count(3, stored, "C777")

	// Only a thread that a link asks to sync is stored in a channel that keeps linked threads.
	exec("UPDATE discussion_channels SET sync='thread' WHERE key='C777'")
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: admin})
	if err != nil {
		t.Fatal(err)
	}
	exec(`WITH item AS (INSERT INTO work_items(project_id,number,title,state_id,created_by)
  SELECT $1,1,'Fix login',id,$2 FROM project_states WHERE project_id=$1 ORDER BY position LIMIT 1 RETURNING id)
 INSERT INTO item_discussion_links(item_id,channel_id,thread_key,synced) SELECT item.id,c.id,'1700000500.000000',true FROM item,discussion_channels c WHERE c.key='C777'`, project.ID, admin)
	send(message("C777", "1700000500.000100", map[string]any{"thread_ts": "1700000500.000000", "text": "in the synced thread"}))
	send(message("C777", "1700000600.000000", map[string]any{"text": "outside it"}))
	count(1, stored+" AND m.text='in the synced thread'", "C777")
	count(4, stored, "C777")
}
