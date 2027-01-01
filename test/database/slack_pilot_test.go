package database

import (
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
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	itemsq "kam/internal/core/items/queries"
	projectsq "kam/internal/core/projects/queries"

	"kam/internal/contracts/points/discussion"
	"kam/internal/core/ai"

	"kam/internal/core"
	"kam/internal/core/app"
	fileservice "kam/internal/core/files"
	hostservice "kam/internal/core/host"
	"kam/internal/core/reminders"
	"kam/internal/core/services"
	slackprovider "kam/internal/integrations/slack"
	slackkit "kam/internal/libs/slack"
	"kam/test/fakes"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSlackPilotMessages(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_SLACK_PILOT_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_SLACK_PILOT_DATABASE_URL to an empty test database")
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
	query := func(sql string, args ...any) string {
		t.Helper()
		var value string
		if err := db.QueryRow(ctx, sql, args...).Scan(&value); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return value
	}
	q := newTestQueries(db)
	owner, viewer, outsider := uuid.New(), uuid.New(), uuid.New()
	exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,'owner@example.test','Casey Roe','member'),($2,'viewer@example.test','Jordan','member'),($3,'outsider@example.test','Robin','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x", owner, viewer, outsider)
	secret := []byte("slack-signing-fixture")
	exec("INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,sealed_token,sealed_signing_secret) VALUES ('T123','Test','B123',$1,$2)",
		cipher.Seal(nil, nil, []byte("xoxb-fixture"), slackprovider.TokenScope(app.SealScope)), cipher.Seal(nil, nil, secret, slackprovider.SigningScope(app.SealScope)))
	exec("WITH l AS (INSERT INTO slack_account_links(person_id,team_id,slack_user_id) VALUES ($1,'T123','UOWNER'),($2,'T123','UVIEWER'),($3,'T123','UOUTSIDER') RETURNING person_id) INSERT INTO notification_accounts(person_id,provider) SELECT person_id,'slack' FROM l", owner, viewer, outsider)
	project, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'viewer')", project.ID, viewer)
	exec(`INSERT INTO work_items(project_id,number,title,state_id,created_by)
 SELECT s.project_id,n,title,s.id,$2 FROM project_states s CROSS JOIN (VALUES (1,'Login page'),(2,'Export button crashes on Safari'),(3,'Release notes')) v(n,title) WHERE s.project_id=$1 AND s.state_group='unstarted'`, project.ID, viewer)
	exec("INSERT INTO project_counters VALUES ($1,3) ON CONFLICT DO NOTHING", project.ID)

	type call struct {
		path string
		body map[string]any
		raw  string
	}
	var calls []call
	var callsLock sync.Mutex // Pilot AI answers from its own goroutine.
	postFails, thread, sent, replies := false, "", "1700000000.000001", `{"ok":false,"error":"missing_scope"}`
	threadGone := false
	oldClient := slackkit.Client
	t.Cleanup(func() { slackkit.Client = oldClient })
	var files []map[string]any
	fileInfo, content := `{"ok":false,"error":"missing_scope"}`, "picture"
	slackkit.Client = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		response := `{"ok":true}`
		if req.URL.Host == "files.slack.com" {
			if !strings.HasPrefix(req.Header.Get("Authorization"), "Bearer ") {
				t.Error("a file was requested without the bot token")
			}
			return &http.Response{StatusCode: 200, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(content))}, nil
		}
		switch req.URL.Path {
		case "/api/files.info":
			response = fileInfo
		case "/api/conversations.open":
			response = `{"ok":true,"channel":{"id":"D999"}}`
		case "/api/conversations.info":
			channel := req.URL.Query().Get("channel")
			response = fmt.Sprintf(`{"ok":true,"channel":{"id":%q,"is_channel":true,"is_private":%t}}`, channel, channel == "CPRIVATE")
		case "/api/conversations.replies":
			if query := req.URL.Query(); query.Get("ts") != thread || query.Get("latest") != "1700000000.000001" && query.Get("latest") != "1700009999.000001" {
				t.Errorf("unexpected thread request %s", req.URL.RawQuery)
			}
			response = replies
		case "/api/users.info":
			response = `{"ok":true,"user":{"real_name":"Alex Guest","tz_offset":50400}}`
		default:
			payload, _ := io.ReadAll(req.Body)
			var body map[string]any
			if err := json.Unmarshal(payload, &body); err != nil {
				t.Fatal(err)
			}
			raw := strings.NewReplacer(`<`, "<", `>`, ">", `&`, "&").Replace(string(payload))
			callsLock.Lock()
			calls = append(calls, call{req.URL.Path, body, raw})
			callsLock.Unlock()
			// Slack answers invalid_blocks to what a message can't hold, and the person sees nothing: a section with no
			// text, and in a message (not a modal) an input block or a multiple-choice menu.
			blocks, _ := body["blocks"].([]any)
			message := req.URL.Path != "/api/views.open" && req.URL.Path != "/api/views.update" && req.URL.Path != "/api/views.push"
			for _, block := range blocks {
				block := block.(map[string]any)
				if block["type"] == "section" {
					if text, _ := block["text"].(map[string]any); text != nil && text["text"] == "" {
						t.Errorf("%s sends an empty section, which Slack refuses: %s", req.URL.Path, raw)
					}
				}
				if message && block["type"] == "input" {
					t.Errorf("%s sends an input block in a message, which Slack refuses: %s", req.URL.Path, raw)
				}
				elements, _ := block["elements"].([]any)
				actions := map[string]bool{}
				if accessory, ok := block["accessory"]; ok {
					elements = append(elements, accessory)
				}
				for _, element := range elements {
					element := element.(map[string]any)
					if kind, _ := element["type"].(string); message && strings.HasPrefix(kind, "multi_") {
						t.Errorf("%s sends a %s in a message, which Slack refuses: %s", req.URL.Path, kind, raw)
					}
					// Slack refuses a message in which elements of one block share an action ID, or a menu value is too long.
					if id, _ := element["action_id"].(string); id != "" {
						if actions[id] {
							t.Errorf("%s sends two elements with the action ID %s, which Slack refuses: %s", req.URL.Path, id, raw)
						}
						actions[id] = true
					}
					options, _ := element["options"].([]any)
					for _, option := range options {
						if value, _ := option.(map[string]any)["value"].(string); len(value) > 150 {
							t.Errorf("%s sends a menu value of %d characters, which Slack refuses: %s", req.URL.Path, len(value), raw)
						}
					}
				}
			}
			if req.URL.Path == "/api/chat.postMessage" {
				response = `{"ok":true,"ts":"1700000002.000001"}`
				if threadGone && body["channel"] == "C123" {
					response = `{"ok":false,"error":"not_in_channel"}`
				}
			}
			if postFails {
				response = `{"ok":false,"error":"internal_error"}`
			}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(response))}, nil
	})}
	bucket, stored := newTestStorage(t)
	s := app.App{Attachments: bucket, DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	s.HostServices = hostservice.NewService(&s).Services
	defer allOpen(t, &s)
	var modelCalls int
	modelFails, remindHere, offered, silent := false, "", "", false
	// hold, when set, keeps the model's answers until it is closed; search, when set, makes the next one search the
	// person's sessions for it.
	var hold chan struct{}
	var search, discussed string
	var lastModelBody string
	s.AIHTTP = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		body, kind := `{"id":"claude-opus-5-5","type":"model"}`, "application/json"
		if req.Method == http.MethodPost {
			callsLock.Lock()
			modelCalls++
			fails, tool, choices, quiet, held, looks, channels := modelFails, remindHere, offered, silent, hold, search, discussed
			remindHere, offered, silent, search, discussed = "", "", choices != "", "", ""
			raw, _ := io.ReadAll(req.Body)
			lastModelBody = string(raw)
			callsLock.Unlock()
			if held != nil {
				<-held
			}
			if quiet {
				body = scripted("end_turn")
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			}
			if looks != "" {
				body = scripted("tool_use", block{"tool", "search_sessions", `{"query":"` + looks + `"}`})
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			}
			if channels != "" {
				body = scripted("tool_use", block{"tool", "search_discussions", `{"query":"` + channels + `"}`})
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			}
			if choices != "" {
				// The question comes with the choices, and nothing follows them.
				body = scripted("tool_use", block{"text", "Which way should it reach you?", ""}, block{"tool", "offer_choices", choices})
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			}
			if tool != "" {
				body = scripted("tool_use", block{"tool", "create_reminder", tool})
				return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
			}
			if fails {
				return &http.Response{StatusCode: 400, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"type":"error","error":{"type":"invalid_request_error","message":"no"}}`)), Request: req}, nil
			}
			body, kind = scripted("end_turn", block{"text", "Releases go out on Thursdays after review.", ""}), "text/event-stream"
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {kind}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})}
	handler := core.Handler(s)
	request := func(path, body string) int {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/slack/"+path, strings.NewReader(body))
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		mac := hmac.New(sha256.New, secret)
		mac.Write([]byte("v0:" + timestamp + ":" + body))
		req.Header.Set("X-Slack-Request-Timestamp", timestamp)
		req.Header.Set("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil)))
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		return res.Code
	}
	events, channel := 0, "C123"
	send := func(user, text string) int {
		t.Helper()
		events++
		event := map[string]any{"type": "app_mention", "user": user, "channel": channel, "text": "<@UPILOT> " + text, "ts": sent, "files": files}
		if thread != "" {
			event["thread_ts"] = thread
		}
		if strings.HasPrefix(channel, "D") {
			event["type"], event["channel_type"], event["text"] = "message", "im", text
		}
		body, _ := json.Marshal(map[string]any{"type": "event_callback", "team_id": "T123", "event_id": fmt.Sprintf("Ev%04d", events),
			"authorizations": []map[string]any{{"user_id": "UPILOT", "is_bot": true}}, "event": event})
		return request("events", string(body))
	}
	// followed are the notices that a thread is synced, which the last message or click posted beside its answer.
	var followed []call
	apart := func() {
		followed = nil
		calls = slices.DeleteFunc(calls, func(sent call) bool {
			notice := sent.path == "/api/chat.postMessage" && strings.Contains(sent.raw, `"action_id":"sync:off"`)
			if notice {
				followed = append(followed, sent)
			}
			return notice
		})
	}
	// say sends one message and returns Pilot's only reply.
	say := func(user, text string, fragments ...string) call {
		t.Helper()
		calls = nil
		code := send(user, text)
		if apart(); code != 200 || len(calls) != 1 {
			t.Fatalf("%q: status %d, replies %v", text, code, calls)
		}
		for _, fragment := range fragments {
			if !strings.Contains(calls[0].raw, fragment) {
				t.Fatalf("%q: reply misses %q: %s", text, fragment, calls[0].raw)
			}
		}
		return calls[0]
	}
	clicks, clickCalls := 0, 1   // clickCalls is how many calls to Slack a click makes.
	var cardState map[string]any // What the person chose in a card's menus, which Slack sends with the click.
	// withBlock sends the block of the pressed button too.
	var withBlock bool
	click := func(user string, reply call, label string, fragments ...string) call {
		t.Helper()
		for _, block := range reply.body["blocks"].([]any) {
			elements, _ := block.(map[string]any)["elements"].([]any)
			for _, element := range elements {
				button := element.(map[string]any)
				text, _ := button["text"].(map[string]any)
				if text["text"] != label {
					continue
				}
				clicks++
				payload, _ := json.Marshal(map[string]any{"type": "block_actions", "trigger_id": "trigger", "team": map[string]any{"id": "T123"}, "user": map[string]any{"id": user}, "channel": map[string]any{"id": channel},
					"container": map[string]any{"type": "message", "is_ephemeral": true}, "response_url": "https://hooks.slack.com/actions/T123/123/fixture", "state": map[string]any{"values": cardState},
					"actions": []map[string]any{{"action_id": button["action_id"], "value": button["value"], "action_ts": fmt.Sprintf("1700000001.%06d", clicks)}}})
				if withBlock {
					// Slack names the block of the button, which a press that draws the answer again needs.
					var sent map[string]any
					_ = json.Unmarshal(payload, &sent)
					sent["actions"].([]any)[0].(map[string]any)["block_id"] = block.(map[string]any)["block_id"]
					payload, _ = json.Marshal(sent)
				}
				calls = nil
				form := url.Values{"payload": {string(payload)}}.Encode()
				code := request("interactions", form)
				if apart(); code != 200 || len(calls) != clickCalls {
					t.Fatalf("click %q: status %d, calls %v", label, code, calls)
				}
				for _, fragment := range fragments {
					if !strings.Contains(calls[0].raw, fragment) {
						t.Fatalf("click %q: misses %q: %s", label, fragment, calls[0].raw)
					}
				}
				shown, told := calls[0], followed
				// Slack repeats a click it got no answer for. That must not run twice.
				if strings.HasPrefix(button["action_id"].(string), slackprovider.BotActionPrefix) && shown.path != "/api/views.open" && !strings.Contains(shown.raw, "nothing was created") {
					calls = nil
					if code := request("interactions", form); code != 200 || len(calls) != 0 {
						t.Fatalf("repeated click %q: status %d, calls %v", label, code, calls)
					}
				}
				followed = told
				return shown
			}
		}
		t.Fatalf("no button %q in %s", label, reply.raw)
		return call{}
	}
	status := func(number int) string {
		return query("SELECT s.name FROM work_items w JOIN project_states s ON s.id=w.state_id WHERE w.number=$1", number)
	}
	comments := func() string { return query("SELECT count(*)::text FROM item_comments WHERE deleted_at IS NULL") }
	history := func() string { return query("SELECT count(*)::text FROM item_activities") }

	query("WITH x AS (INSERT INTO item_watchers(item_id,person_id,watching) SELECT id,created_by,true FROM work_items RETURNING 1) SELECT count(*)::text FROM x")
	done := say("UOWNER", "mark TST-1 as done", "Status: Todo → Completed", "Undo")
	if done.path != "/api/chat.postEphemeral" || done.body["user"] != "UOWNER" || status(1) != "Completed" {
		t.Fatalf("change was not saved privately: %s %s", status(1), done.raw)
	}
	waiting := func() string {
		return query("SELECT count(*)::text FROM notification_deliveries WHERE provider='slack'")
	}
	notifyNow(t, db)
	query("WITH x AS (UPDATE notification_queue SET ready_at=now() RETURNING 1) SELECT count(*)::text FROM x")
	notifyNow(t, db)
	if waiting() != "1" {
		t.Fatal("the creator, who watches it, should hear about the change")
	}
	undone := click("UOWNER", done, "Undo", "Status: Completed → Todo", `"replace_original":true`)
	if status(1) != "Todo" || strings.Contains(undone.raw, `"Undo"`) {
		t.Fatalf("undo failed: %s", undone.raw)
	}
	if waiting() != "0" {
		t.Fatal("a quick undo must cancel both messages")
	}
	if query("SELECT count(*)::text FROM item_activities WHERE field='state'") != "2" {
		t.Fatal("both changes belong in the history")
	}

	// Someone else's newer change is never overwritten.
	done = say("UOWNER", "can you move TST-1 to in progress, high priority?", "Status: Todo → In Progress", "Priority: No priority → High priority")
	exec("UPDATE work_items SET priority='low' WHERE number=1")
	click("UOWNER", done, "Undo", "has changed since then")
	if status(1) != "In Progress" || query("SELECT priority FROM work_items WHERE number=1") != "low" {
		t.Fatal("undo overwrote a newer change")
	}
	say("UOWNER", "move TST-1 to in progress", "already up to date")

	done = say("UOWNER", "make TST-1 a bug", "Label: None → Bug")
	click("UVIEWER", done, "Undo", "unavailable")
	click("UOWNER", done, "Undo", "Label: Bug → None")
	done = say("UOWNER", "assign TST-1 to <@UVIEWER>", "Assignee: Unassigned → Jordan")
	click("UOWNER", done, "Undo", "Assignee: Jordan → Unassigned")
	// Undo works for five minutes. A later press changes nothing and takes the button away.
	clock := func(ahead time.Duration) {
		slackprovider.Now = func() time.Time { return time.Now().Add(ahead) }
	}
	t.Cleanup(func() { slackprovider.Now = time.Now })
	stays := func(reply call, answer string) {
		t.Helper()
		before := query("SELECT count(*)::text FROM item_activities")
		refused := click("UOWNER", reply, "Undo", answer, `"replace_original":true`)
		if strings.Contains(refused.raw, `"Undo"`) || strings.Contains(refused.raw, "Undo is available") {
			t.Fatalf("a refused undo keeps its button: %s", refused.raw)
		}
		if query("SELECT count(*)::text FROM item_activities") != before {
			t.Fatal("a refused undo changed something")
		}
	}
	done = say("UOWNER", "make TST-1 a bug", "Label: None → Bug", "Undo is available for 5 minutes.")
	clock(6 * time.Minute)
	stays(done, "This can no longer be undone. Edit the item instead.")
	clock(4 * time.Minute)
	click("UOWNER", done, "Undo", "Label: Bug → None")
	clock(0)
	// Neither does it undo once anyone changed another field. A comment is no such change.
	done = say("UOWNER", "make TST-1 a bug", "Label: None → Bug")
	exec(addComments("SELECT id AS item_id,$1::uuid AS author,'seen' AS body,now() AS at FROM work_items WHERE number=1"), viewer)
	click("UOWNER", done, "Undo", "Label: Bug → None")
	exec("DELETE FROM item_activities WHERE field='comment'")
	exec("DELETE FROM item_comments")
	done = say("UOWNER", "make TST-1 a bug", "Label: None → Bug")
	newer := say("UOWNER", "TST-1 due tomorrow", "Due date: None → ")
	stays(done, "has changed since then, so this can no longer be undone")
	click("UOWNER", newer, "Undo", "→ None")
	say("UOWNER", "assign TST-1 to me", "Unassigned → Casey Roe")
	// Due dates follow the sender's own clock, which is 14 hours ahead here.
	tomorrow := time.Now().UTC().Add(38 * time.Hour)
	due := func(number int) string {
		return query("SELECT coalesce(due_date::text,'none') FROM work_items WHERE number=$1", number)
	}
	done = say("UOWNER", "TST-3 due tomorrow", "Due date: None → "+slackprovider.Day(tomorrow.Format(time.DateOnly)), "Undo")
	if due(3) != tomorrow.Format(time.DateOnly) {
		t.Fatalf("got due date %s", due(3))
	}
	click("UOWNER", done, "Undo", "→ None")
	if due(3) != "none" {
		t.Fatal("undo must clear the due date")
	}
	exec("UPDATE work_items SET start_date='2030-01-01' WHERE number=3")
	say("UOWNER", "set TST-3 due 2029-12-01", "can't be before the start date")
	exec("UPDATE work_items SET start_date=NULL WHERE number=3")
	say("UOWNER", "assign TST-1 to <@UUNLINKED>", "hasn't connected Slack")
	// A person outside the project is refused, and the status sent with them is not half saved.
	say("UOWNER", "mark TST-1 as done and assign it to <@UOUTSIDER>", "no longer assignable", "Nothing was changed")
	if status(1) != "In Progress" {
		t.Fatal("a refused message was partly saved")
	}
	// A label the project no longer has fails the change inside the message's unit of work, after its status: no part
	// of the change is saved, and the message stays claimed, so Slack sending it again does nothing.
	exec("UPDATE labels SET default_key='bug-gone' WHERE default_key='bug'")
	say("UOWNER", "mark TST-1 as a bug and done", "That label is unavailable in this project. Nothing was changed")
	if status(1) != "In Progress" {
		t.Fatal("a change that failed inside its message was partly saved")
	}
	if got := query("SELECT count(*)::text FROM slack_item_action_receipts WHERE team_id='T123' AND view_id=$1", fmt.Sprintf("Ev%04d", events)); got != "1" {
		t.Fatalf("a message whose change failed inside is no longer claimed: %s", got)
	}
	exec("UPDATE labels SET default_key='bug' WHERE default_key='bug-gone'")

	// Remarks and ambiguous instructions only offer a change.
	before := history()
	say("UOWNER", "1", "TST-1")
	say("UOWNER", "TST--1", "TST-1")
	offer := say("UOWNER", "TST-1 is done", "Change TST-1 to Completed?", "Apply", "Add as comment")
	choose := say("UOWNER", "close TST-1", "Which status", "Cancelled")
	say("UOWNER", "don't mark TST-1 as done", "not sure what to do")
	say("UOWNER", "mark TST-1 and TST-2 as done", "more than one work item")
	say("UOWNER", "mark TST-99 as done", "I can't find TST-99")
	say("UOWNER", "is TST-1 done?", "pilot_details")
	if history() != before {
		t.Fatal("an unclear message changed something")
	}
	click("UOWNER", offer, "Apply", "Status: In Progress → Completed")
	click("UOWNER", choose, "Cancelled", "Status: Completed → Cancelled")

	comment := say("UOWNER", "TST-2 the fix works, thanks <@UVIEWER> &amp; <@UGUEST>", "Added your comment to TST-2", "Undo")
	if text := query("SELECT body FROM item_comments"); text != "the fix works, thanks [@Jordan](person:"+viewer.String()+") & @Alex Guest" {
		t.Fatalf("unexpected comment %q", text)
	}
	click("UOWNER", comment, "Undo", "Removed your comment")
	click("UOWNER", comment, "Undo", "already undone")
	if comments() != "0" {
		t.Fatal("undo must remove the comment")
	}
	var ownComment call
	for range 2 {
		ownComment = say("UOWNER", "https://kam.example.test/projects/TST?item="+query("SELECT id::text FROM work_items WHERE number=3")+" the draft is ready", "Added your comment to TST-3")
	}
	// Edit under the saved comment opens a form with that comment's text, not the item's form, and saves it as the
	// comment's next text. Someone else's press finds no comment of theirs.
	form := click("UOWNER", ownComment, "Edit", `"callback_id":"pilot_edit_comment"`, "the draft is ready")
	if form.path != "/api/views.open" || strings.Contains(form.raw, "Edit work item") {
		t.Fatalf("Edit did not open the comment's form: %s", form.raw)
	}
	click("UVIEWER", ownComment, "Edit", "you can no longer edit it")
	edited := func(view, text string) string {
		t.Helper()
		submission, _ := json.Marshal(map[string]any{"type": "view_submission", "team": map[string]any{"id": "T123"}, "user": map[string]any{"id": "UOWNER"},
			"view": map[string]any{"id": view, "callback_id": "pilot_edit_comment", "private_metadata": form.body["view"].(map[string]any)["private_metadata"],
				"state": map[string]any{"values": map[string]any{"comment": map[string]any{"comment": map[string]any{"rich_text_value": map[string]any{"type": "rich_text",
					"elements": []any{map[string]any{"type": "rich_text_section", "elements": []any{map[string]any{"type": "text", "text": text}}}}}}}}}}})
		if code := request("interactions", url.Values{"payload": {string(submission)}}.Encode()); code != 200 {
			t.Fatalf("the edited comment was refused: %d", code)
		}
		return query("SELECT body FROM item_comments ORDER BY id DESC LIMIT 1")
	}
	if body := edited("V900", "the draft is ready for review"); body != "the draft is ready for review" {
		t.Fatalf("the comment was not edited: %q", body)
	}
	if versions := query("SELECT count(*)::text FROM item_text_versions WHERE comment_id=(SELECT max(id) FROM item_comments)"); versions != "2" {
		t.Fatalf("the edit is not the comment's next version: %s", versions)
	}
	say("UOWNER", "TST-2 the password is hunter22", "password or key")
	if comments() != "2" {
		t.Fatal("a credential was saved")
	}

	// A private channel is asked first, because the project can read comments.
	channel = "CPRIVATE"
	ask := say("UOWNER", "TST-2 the client agreed to the price", "private channel")
	if comments() != "2" {
		t.Fatal("a private message was saved without asking")
	}
	click("UOWNER", ask, "Add as comment", "Added your comment to TST-2")
	say("UOWNER", "TST-2 "+strings.Repeat("long text ", 198)+"ends", "private channel")
	if form := click("UOWNER", calls[0], "Add as comment"); form.path != "/api/views.open" || strings.Contains(form.raw, "long text") {
		t.Fatalf("text that does not fit must open a form, not save part of it: %s", form.raw)
	}
	channel = "C123"

	// People see and change only what kam allows them.
	before = history()
	say("UVIEWER", "mark TST-1 as done", "don't have permission to change it")
	denied := say("UOUTSIDER", "mark TST-1 as done", "I can't find TST-1")
	if strings.Contains(denied.raw, "Login page") {
		t.Fatal("an outsider saw the title")
	}
	if found := say("UOUTSIDER", "search export button", "No work items match"); strings.Contains(found.raw, "Safari") {
		t.Fatal("an outsider found private work")
	}
	// The prompt to connect says it once: the message, and one button under it.
	if prompt := say("UNOBODY", "mark TST-1 as done", "Connect your kam account", `"Connect account"`); strings.Contains(prompt.raw, "Connect kam account") || strings.Count(prompt.raw, `"type":"button"`) != 1 || !strings.Contains(prompt.raw, "pilot_connect") {
		t.Fatalf("the connect prompt says it twice: %s", prompt.raw)
	}
	click("UVIEWER", offer, "Apply", "unavailable")
	if history() != before {
		t.Fatal("someone without access changed a work item")
	}

	// Problems suggest similar work before creating more.
	thread = "1700000000.000009"
	report := say("UOWNER", "the export button keeps crashing in Safari", "Is this about one of these?", "TST-2", "Create bug")
	if strings.Contains(report.raw, "TST-3") {
		t.Fatalf("unrelated work was suggested: %s", report.raw)
	}
	if report.body["thread_ts"] != thread {
		t.Fatal("the reply belongs in the thread")
	}
	// Syncing a thread answers the person, and then says so in the thread, with a button that turns it off.
	linked := click("UOWNER", report, "Sync thread", "Synced this thread to TST-2")
	if len(followed) != 1 || followed[0].body["thread_ts"] != thread || !strings.Contains(followed[0].raw, "Synced to TST-2 by Casey Roe.") || !strings.Contains(followed[0].raw, "Turn off") {
		t.Fatalf("the thread is told that it is synced: %+v", followed)
	}
	threads := func() string { return query("SELECT count(*)::text FROM item_discussion_links") }
	again := click("UOWNER", linked, "Stop syncing", "Stopped syncing this thread to TST-2")
	if threads() != "0" {
		t.Fatal("the thread is still linked")
	}
	click("UOWNER", again, "Sync again", "Synced this thread to TST-2")
	say("UOWNER", "unlink this", "Stopped syncing this thread to TST-2")
	say("UOWNER", "unsync TST-2", "isn't synced to TST-2")
	click("UOWNER", again, "Sync again", "Synced this thread to TST-2")
	if len(followed) != 1 {
		t.Fatalf("a thread that is synced again is told so: %+v", followed)
	}
	say("UOWNER", "mark this as done", "Updated TST-2", "Status: Todo → Completed")
	say("UOWNER", "mark TST-99 as done", "This thread is linked to TST-2")
	if form := click("UOWNER", report, "Create bug"); form.path != "/api/views.open" || !strings.Contains(form.raw, `"initial_value":"The export button keeps crashing in Safari"`) || !strings.Contains(form.raw, `"initial_options":[{"text":{"text":"Bug"`) {
		t.Fatalf("the form should start with the message: %s", form.raw)
	}

	thread = ""
	dated := say("UOWNER", "create a task to tidy the docs by tomorrow", "Tidy the docs", "Due "+slackprovider.Day(tomorrow.Format(time.DateOnly)))
	if form := click("UOWNER", dated, "Edit first"); !strings.Contains(form.raw, `"initial_date":"`+tomorrow.Format(time.DateOnly)+`"`) {
		t.Fatalf("the form lost the due date: %s", form.raw)
	}
	create := say("UOWNER", "create a high priority bug: search is slow\nSteps: open search", "Create this bug?", "Search is slow", "Edit first")
	if query("SELECT count(*)::text FROM work_items") != "3" {
		t.Fatal("nothing should be created before the click")
	}
	click("UOWNER", create, "Create", "Created TST-4")
	if got := query(`SELECT w.title||'|'||w.description||'|'||w.priority||'|'||(SELECT b.default_key FROM item_labels x JOIN labels b ON b.id=x.label_id WHERE x.item_id=w.id AND b.default_key='bug')||'|'||l.thread_key FROM work_items w JOIN item_discussion_links l ON l.item_id=w.id WHERE number=4`); got != "Search is slow|Steps: open search|high|bug|1700000000.000001" {
		t.Fatalf("unexpected item %s", got)
	}

	thread = "1700000000.000077"
	urgent := say("UOWNER", "There is one issue with Golf touchscreen in newer versions we need to fix that urgently",
		"Create this bug?", "*Issue with Golf touchscreen in newer versions*", "⚪ Todo  ·  🔥 Urgent", "full message goes in the description")
	if form := click("UOWNER", urgent, "Edit first"); !strings.Contains(form.raw, `"initial_option":{"text":{"text":"Todo"`) || !strings.Contains(form.raw, `"initial_option":{"text":{"text":"Urgent"`) {
		t.Fatalf("the form should keep the suggestions: %s", form.raw)
	}
	click("UOWNER", urgent, "Create", "Created TST-5")
	if got := query(`SELECT w.title||'|'||w.description||'|'||w.priority||'|'||(SELECT b.default_key FROM item_labels x JOIN labels b ON b.id=x.label_id WHERE x.item_id=w.id AND b.default_key='bug')||'|'||s.name FROM work_items w JOIN project_states s ON s.id=w.state_id WHERE number=5`); got != "Issue with Golf touchscreen in newer versions|There is one issue with Golf touchscreen in newer versions we need to fix that urgently|urgent|bug|Todo" {
		t.Fatalf("unexpected item %s", got)
	}
	exec("DELETE FROM work_items WHERE number=5")
	thread = ""

	// A discussion becomes a draft. Its messages are read again on the click and only then stored.
	thread, sent = "1700000100.000001", "1700009999.000001"
	say("UOWNER", "create a task from this discussion", "not allowed to read threads", "Reinstall", "Create task")
	threadReplies := func(fix string) string {
		return `{"ok":true,"messages":[
 {"ts":"1700000100.000001","user":"UOWNER","text":"Lane tablet is not responding on <https://example.test/lane|lane 4>, urgent"},
 {"ts":"1700000200.000001","user":"UALEX","text":"Does it affect every lane?"},
 {"ts":"1700000250.000001","user":"UPILOT","bot_id":"B123","text":"Status changed"},
 {"ts":"1700000260.000001","user":"UALEX","text":"<@UPILOT> mark TST-1 as done"},
 {"ts":"1700000300.000001","user":"UVIEWER","text":"` + fix + `"},
 {"ts":"1700000400.000001","user":"UVIEWER","text":"the api key is abc12345678"},
 {"ts":"1700010000.000001","user":"UOWNER","text":"written later"}]}`
	}
	replies = threadReplies("We decided to restart it with <@UOWNER>")
	before = history()
	draft := say("UOWNER", "create a task from this discussion", "Create this bug?", "*Lane tablet is not responding on https://example.test/lane*", "🔥 Urgent", "*Key points*", "*Jordan*  We decided to restart it with @Casey Roe", "4 messages go in the description")
	if strings.Contains(draft.raw, "abc12345678") || strings.Contains(draft.raw, "private channel") || history() != before {
		t.Fatalf("unexpected draft: %s", draft.raw)
	}
	if form := click("UOWNER", draft, "Edit first"); form.path != "/api/views.open" || !strings.Contains(form.raw, "Alex Guest, 14 Nov 22:16: Does it affect every lane?") {
		t.Fatalf("the form misses the discussion: %s", form.raw)
	}
	replies = threadReplies("We decided to replace it")
	click("UOWNER", draft, "Create", "Someone changed the discussion", "Review and create")
	replies = threadReplies("We decided to restart it with <@UOWNER>")
	click("UOWNER", draft, "Create", "Created TST-6")
	text := query("SELECT description FROM work_items WHERE number=6")
	for _, part := range []string{"Key points\n- Jordan: We decided to restart it with [@Casey Roe](person:" + owner.String() + ")", "Casey Roe, 14 Nov 22:15: Lane tablet", "Left out: this looked like"} {
		if !strings.Contains(text, part) {
			t.Fatalf("description misses %q: %s", part, text)
		}
	}
	for _, part := range []string{"abc12345678", "written later", "Status changed", "mark TST-1"} {
		if strings.Contains(text, part) {
			t.Fatalf("description should not have %q: %s", part, text)
		}
	}
	if query("SELECT l.thread_key FROM item_discussion_links l JOIN work_items w ON w.id=l.item_id WHERE number=6") != thread {
		t.Fatal("the thread should be linked")
	}
	exec("DELETE FROM work_items WHERE number=6")
	channel = "CPRIVATE"
	say("UOWNER", "turn this thread into a task", "This is a private channel", "Create this bug?")
	channel, thread, sent = "C123", "", "1700000000.000001"
	say("UOWNER", "create a task from this discussion", "no discussion here yet")

	// A message too long for a button opens a form with a short title, and never saves part of it.
	sent = "1700000500.000001"
	lengthy := say("UOWNER", "The tablet flow moved to the web. "+strings.Repeat("You may need to look for things in new places. ", 60), "*The tablet flow moved to the web*")
	if form := click("UOWNER", lengthy, "Create"); form.path != "/api/views.open" || !strings.Contains(form.raw, `"initial_value":"The tablet flow moved to the web"`) || !strings.Contains(form.raw, "new places") {
		t.Fatalf("the form should have a title and a description: %s", form.raw)
	}

	sent = "1700000000.000001"

	// Everything so far was saved from Slack, and changes made elsewhere are not marked.
	if got := query("SELECT count(*)::text FROM item_activities WHERE via<>'conversation:slack'"); got != "0" {
		t.Fatalf("%s changes miss their source", got)
	}
	exec("INSERT INTO item_activities(item_id,actor_id,field,new_value) SELECT id,$1,'title','x' FROM work_items WHERE number=1", owner)
	if got := query("SELECT via FROM item_activities WHERE field='title'"); got != "" {
		t.Fatalf("a web change is marked %q", got)
	}

	// The history shown in kam has names, not the stored IDs.
	exec("INSERT INTO item_activities(item_id,actor_id,field,old_value,new_value) SELECT id,$1,'state',gen_random_uuid()::text,state_id::text FROM work_items WHERE number=1", owner)
	rows, err := q.ItemHistory(ctx, itemsq.ItemHistoryParams{Key: "TST", ItemID: uuid.MustParse(query("SELECT id::text FROM work_items WHERE number=1")), Actor: owner})
	if err != nil {
		t.Fatal(err)
	}
	seen := ""
	for _, row := range rows {
		if _, err := uuid.Parse(row.NewValue); err == nil {
			t.Fatalf("the history shows an ID: %+v", row)
		}
		seen += row.Field + ":" + row.OldValue + ">" + row.NewValue + "\n"
	}
	for _, part := range []string{"state:Todo>Completed", "state:Deleted status>", "assignee:>Jordan"} {
		if !strings.Contains(seen, part) {
			t.Fatalf("history misses %q: %s", part, seen)
		}
	}

	sent = "1700000600.000001"
	other := say("UOWNER", "we reviewing #tst1 the last changes done in the ui", "Added your comment to TST-1", "“we reviewing the last changes done in the ui”")
	click("UOWNER", other, "Undo", "Removed your comment")
	sent = "1700000000.000001"

	// Slack repeats an event it got no answer for. A saved comment is neither repeated nor lost.
	postFails, calls = true, nil
	if code := send("UOWNER", "TST-3 sent the notes for review"); code != 200 || comments() != "4" {
		t.Fatalf("a saved comment must stay saved when Slack is down: %d %s", code, comments())
	}
	events--
	if code := send("UOWNER", "TST-3 sent the notes for review"); code != 200 || comments() != "4" {
		t.Fatalf("a repeated event saved twice: %d %s", code, comments())
	}
	if code := send("UOWNER", "create a task to retry"); code != 503 {
		t.Fatalf("an unseen question should be retried, got %d", code)
	}
	postFails = false
	events--
	say("UOWNER", "create a task to retry", "Create this task?")
	// A reply that was sent is recorded with it: Slack's retry of the same event gets no second answer.
	events--
	calls = nil
	if code := send("UOWNER", "create a task to retry"); code != 200 || len(calls) != 0 {
		t.Fatalf("one message was answered twice: %d %v", code, calls)
	}

	calls = nil
	// Thanks needs no reply, only a reaction on the message, which the rules pick without AI.
	if code := send("UOWNER", "thanks!"); code != 200 || len(calls) != 1 || calls[0].path != "/api/reactions.add" || calls[0].body["timestamp"] != sent || modelCalls != 0 {
		t.Fatalf("thanks should get a reaction alone: %d %v", code, calls)
	}
	calls = nil
	if code := send("UOWNER", "ok"); code != 200 || len(calls) != 0 {
		t.Fatalf("ok needs nothing: %d %v", code, calls)
	}
	channel = "D123"
	direct := say("UOWNER", "mark TST-3 as done", "Status: Todo → Completed")
	if direct.path != "/api/chat.postMessage" {
		t.Fatalf("a direct message needs a lasting reply, got %s", direct.path)
	}
	say("UOWNER", "connect", "already connected")
	say("UOWNER", "help", "Mention me in plain words")
	say("UOWNER", "link this to TST-3", "Only threads in a channel")

	// Files come along only with a message someone saves, and the comment remembers that message.
	channel, thread, sent = "C123", "1700000700.000001", "1700000700.000009"
	files = []map[string]any{{"id": "F0001", "mode": "hosted"}, {"id": "F0002", "mode": "external"}, {"id": "bad id"}}
	work := func() {
		t.Helper()
		for {
			found, err := slackprovider.NewService(s.PlugOn(discussion.Drivers.Name, slackprovider.Kind, nil)).FetchFile(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !found {
				return
			}
		}
	}
	saved := func() string {
		return query("SELECT coalesce(string_agg(f.file_name||':'||(a.comment_id IS NOT NULL)||':'||u.name,',' ORDER BY a.created_at),'') FROM item_attachments a JOIN files f ON f.id=a.id JOIN people u ON u.id=a.uploaded_by WHERE a.deleted_at IS NULL")
	}
	queued := func() string { return query("SELECT count(*)::text FROM slack_files") }
	say("UOWNER", "TST-1 here is the screenshot", "Added your comment to TST-1", "Attaching 1 file.")
	if got := query("SELECT channel_id||message_ts||thread_ts FROM slack_comment_messages ORDER BY comment_id DESC LIMIT 1"); got != "C1231700000700.0000091700000700.000001" {
		t.Fatalf("wrong message: %s", got)
	}
	if queued() != "1" {
		t.Fatal("the file should wait for the worker")
	}
	calls = nil
	work()
	if len(calls) != 1 || !strings.Contains(calls[0].raw, "TST-1 was saved without 1 file. I'm not allowed to read files yet.") || queued() != "0" {
		t.Fatalf("a missing permission must be reported once: %v", calls)
	}
	fileInfo = `{"ok":true,"file":{"name":"a/b.png","size":7,"url_private_download":"https://files.slack.com/files-pri/T123-F0001/download/b.png"}}`
	sent = "1700000700.000010"
	withFile := say("UOWNER", "TST-1 here is another screenshot", "Attaching 1 file.")
	calls = nil
	work()
	if saved() != "a-b.png:true:Casey Roe" || len(stored.all()) != 1 || len(calls) != 0 {
		t.Fatalf("file not saved: %s %v %v", saved(), stored.all(), calls)
	}
	click("UOWNER", withFile, "Undo", "Removed your comment")
	if saved() != "" {
		t.Fatal("the file outlived its comment")
	}
	// It is marked deleted with the comment, and stays stored so both can be restored.
	if found, err := fileservice.NewService(&s).ClearDiscardedFile(ctx); err != nil || found || len(stored.all()) != 1 {
		t.Fatalf("the stored file of a deleted comment was cleared: %t %v", found, err)
	}
	// A credential never reaches the store, and neither does the token leave Slack. The one stored file is the deleted
	// comment's.
	content = strings.Repeat("log line\n", 200000) + "password = hunter2hunter2"
	sent = "1700000700.000011"
	say("UOWNER", "TST-1 here is the log", "Attaching 1 file.")
	calls = nil
	work()
	if saved() != "" || len(stored.all()) != 1 || len(calls) != 1 || !strings.Contains(calls[0].raw, "seems to contain a password or key") {
		t.Fatalf("secret was stored: %v", calls)
	}
	if _, err := slackprovider.NewService(s.PlugOn(discussion.Drivers.Name, slackprovider.Kind, nil)).DownloadFile(ctx, "token", "https://files.slack.com.example.test/x", ""); err == nil {
		t.Fatal("downloaded from another site")
	}
	// Losing access before the file arrives drops it.
	content, sent = "picture", "1700000700.000012"
	say("UOWNER", "TST-1 here is the last one", "Attaching 1 file.")
	exec("UPDATE project_members SET role='viewer' WHERE person_id=(SELECT person_id FROM slack_account_links WHERE slack_user_id='UOWNER')")
	work()
	if saved() != "" || len(stored.all()) != 1 || queued() != "0" {
		t.Fatal("a file was saved without access")
	}
	exec("UPDATE project_members SET role='admin' WHERE person_id=(SELECT person_id FROM slack_account_links WHERE slack_user_id='UOWNER')")

	sent, thread = "1700000800.000001", ""
	draft = say("UOWNER", "create a bug: the header overlaps", "1 file will be attached")
	if form := click("UOWNER", draft, "Edit first"); !strings.Contains(form.raw, "Attach 1 file from Slack") || !strings.Contains(form.raw, "F0001") {
		t.Fatalf("the form lost the file: %s", form.raw)
	}
	click("UOWNER", draft, "Create", "Attaching 1 file.")
	work()
	if saved() != "a-b.png:false:Casey Roe" {
		t.Fatalf("file not saved on new work: %s", saved())
	}
	files, sent, thread = nil, "1700009999.000001", "1700000100.000001"
	replies = `{"ok":true,"messages":[{"ts":"1700000100.000001","user":"UOWNER","text":"The lane tablet is broken","files":[{"id":"F0003","name":"lane.png"}]}]}`
	draft = say("UOWNER", "create a task from this discussion", "1 file will be attached")
	click("UOWNER", draft, "Create", "Attaching 1 file.")
	if query("SELECT file_id FROM slack_files") != "F0003" {
		t.Fatal("the discussion's file is missing")
	}

	// A message is counted, never kept.
	files, thread = nil, ""
	count := func(topic, name string) string {
		return query("SELECT coalesce(sum(count),0)::text FROM pilot_counts WHERE topic=$1 AND name=$2", topic, name)
	}
	if count("conversation:slack", "understood") == "0" || count("conversation:slack", "undone") == "0" || count("request", "create") == "0" {
		t.Fatal("messages were not counted", count("conversation:slack", "understood"), count("conversation:slack", "undone"), count("request", "create"))
	}
	unclear := count("conversation:slack", "unsure")
	say("UOWNER", "don't mark TST-1 as done <@UVIEWER>", "not sure what to do")
	if count("conversation:slack", "unsure") == unclear {
		t.Fatal("an unclear message was not counted")
	}
	// With two projects and none named, the card asks for a project first and has no status to show yet.
	if _, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: "TWO", Name: "Second", CreatorID: owner}); err != nil {
		t.Fatal(err)
	}
	// A question shows the best match's card, then the others; "recent" puts the latest change first, and comments count.
	exec(`INSERT INTO work_items(project_id,number,title,state_id,created_by,updated_at)
 SELECT s.project_id,40,'Export button styles',s.id,$2,now()-interval '1 day' FROM project_states s WHERE s.project_id=$1 AND s.state_group='unstarted' LIMIT 1`, project.ID, owner)
	exec("UPDATE work_items w SET updated_at=now()+interval '1 minute' FROM projects p WHERE p.id=w.project_id AND p.key='TST' AND w.number=2")
	order := func(reply call, keys ...string) {
		t.Helper()
		at := -1
		for _, key := range keys {
			next := strings.Index(reply.raw, key)
			if next <= at {
				t.Fatalf("%v are not in this order: %s", keys, reply.raw)
			}
			at = next
		}
	}
	order(say("UOWNER", "is the recent export button task done?", "Also related:"), "TST-2", "Also related:", "TST-40")
	order(say("UOWNER", "is the export button task done?", "Also related:"), "TST-40", "Also related:", "TST-2")
	exec(addComments(`SELECT w.id AS item_id,$1::uuid AS author,'The crash comes from stale cookies' AS body,now() AS at
 FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=1`), owner)
	say("UOWNER", "which task is about the stale cookies?", "TST-1 ")
	exec("DELETE FROM item_comments a USING work_items w JOIN projects p ON p.id=w.project_id WHERE a.item_id=w.id AND p.key='TST' AND w.number=1 AND a.body='The crash comes from stale cookies'")
	exec("DELETE FROM work_items w USING projects p WHERE p.id=w.project_id AND p.key='TST' AND w.number=40")

	// A number two projects have names the most recently changed item, and lists the other after it.
	exec(`INSERT INTO work_items(project_id,number,title,state_id,created_by,updated_at)
 SELECT p.id,1,'Second login page',s.id,$1,now()+interval '1 minute' FROM projects p JOIN project_states s ON s.project_id=p.id AND s.state_group='unstarted' WHERE p.key='TWO' LIMIT 1`, owner)
	if reply := say("UOWNER", "1", "TWO-1", "Other work items numbered 1:", "TST-1"); strings.Index(reply.raw, "TWO-1") > strings.Index(reply.raw, "Other work items") {
		t.Fatal("the best match comes first:", reply.raw)
	}
	exec("DELETE FROM work_items w USING projects p WHERE p.id=w.project_id AND p.key='TWO'")
	say("UOWNER", "create a item - slack emojis(status, labels etc are bigger than the texts)? add a Need Information label", "Create this task?", "Choose project", "Choose a project first, then choose the label “Need Information” in the form")

	// A message that names the project, and a status, label and assignee that each match one thing, creates the item at once.
	nora, quinn := uuid.New(), uuid.New()
	exec("WITH x(id,email,name) AS (VALUES ($1::uuid,'nora@example.test','Nora Diaz'),($2,'quinn@example.test','Nora Quinn')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,'member' FROM x", nora, quinn)
	exec("WITH l AS (INSERT INTO slack_account_links(person_id,team_id,slack_user_id) VALUES ($1,'T123','UNORA') RETURNING person_id) INSERT INTO notification_accounts(person_id,provider) SELECT person_id,'slack' FROM l", nora)
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member'),($1,$3,'member')", project.ID, nora, quinn)
	newest := func() int {
		number, _ := strconv.Atoi(query("SELECT coalesce(max(w.number),0)::text FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='TST'"))
		return number
	}
	created := func(number int) string {
		return query(`SELECT w.title||'|'||s.name||'|'||coalesce((SELECT string_agg(l.name,',' ORDER BY l.name) FROM item_labels x JOIN labels l ON l.id=x.label_id WHERE x.item_id=w.id),'')||'|'||assignee_names(w.id)||'|'||w.description
 FROM work_items w JOIN project_states s ON s.id=w.state_id JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=$1`, number)
	}
	owners := "create an TST todo item - slack emojis(status, labels etc are bigger than the texts)? add a Need Information label. and assign to <@UNORA>"
	last := newest()
	made := say("UOWNER", owners, fmt.Sprintf("Created TST-%d", last+1), "⚪ Todo", "Needs Information", "Assignee: Nora Diaz", `"Undo"`, `"Edit"`)
	if got := created(last + 1); got != "Slack emojis(status, labels etc are bigger than the texts)|Todo|Needs Information|Nora Diaz|create an TST todo item - slack emojis(status, labels etc are bigger than the texts)? add a Need Information label. and assign to [@Nora Diaz](person:"+nora.String()+")" {
		t.Fatalf("unexpected item %s", got)
	}
	click("UVIEWER", made, "Undo", "I left TST-")
	click("UOWNER", made, "Undo", fmt.Sprintf("TST-%d was deleted", last+1))
	if newest() != last {
		t.Fatal("undo must delete new work nobody touched")
	}
	// New work can be undone for five minutes too.
	made = say("UOWNER", "create an TST task to fix the old page", fmt.Sprintf("Created TST-%d", last+2), "Undo is available for 5 minutes.")
	clock(6 * time.Minute)
	stays(made, "This can no longer be undone. Edit the item instead.")
	if newest() != last+2 {
		t.Fatal("a late undo deleted the item")
	}
	clock(0)
	click("UOWNER", made, "Undo", fmt.Sprintf("TST-%d was deleted", last+2))
	made = say("UOWNER", "create an TST task to fix the old page", "Created TST-")
	exec("INSERT INTO item_activities(item_id,actor_id,field,new_value,created_at) SELECT id,created_by,'title','x',now() FROM work_items WHERE title='Fix the old page'")
	stays(made, "I left TST-")
	exec("DELETE FROM work_items WHERE title='Fix the old page'")
	last += 2
	// Once someone else has touched it, it stays.
	made = say("UOWNER", "create an TST task to fix the login page, status in progress, assign it to me", fmt.Sprintf("Created TST-%d", last+2), "🚧 In Progress", "Assignee: Casey Roe")
	exec(addComments("SELECT w.id AS item_id,$1::uuid AS author,'seen' AS body,now() AS at FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=$2"), nora, last+2)
	click("UOWNER", made, "Undo", "I left TST-")
	if newest() != last+2 || !strings.HasPrefix(created(last+2), "Fix the login page|In Progress||Casey Roe|") {
		t.Fatalf("touched work was deleted or changed: %s", created(last+2))
	}

	// Anything unclear keeps the card, which says what didn't match, and Edit first starts with what did.
	before = query("SELECT count(*)::text FROM work_items")
	card := say("UOWNER", "create an TST todo item to fix search, add a Shiny label and assign to <@UNORA>", "I couldn't match the label “Shiny” in TST", "Create this task anyway", "Nora Diaz")
	if form := click("UOWNER", card, "Edit first"); !strings.Contains(form.raw, `"initial_option":{"text":{"text":"Nora Diaz"`) || !strings.Contains(form.raw, `"initial_option":{"text":{"text":"Todo"`) {
		t.Fatalf("the form should start with what matched: %s", form.raw)
	}
	say("UOWNER", "create an TST task to fix search and assign to nora", "“nora”, which fits Nora Diaz and Nora Quinn")
	say("UOWNER", "create an TST task to fix search and assign to <@UOUTSIDER>", "Robin, who can't be assigned in TST")
	say("UOWNER", "create an TST task to fix search and assign to <@UNOBODY>", "hasn't connected Slack to kam")
	say("UOWNER", "create an TST task to fix search, status shipped", "the status “shipped” in TST")
	say("UOWNER", "create a todo item to fix search, assign to me", "Choose a project first, then choose the status “todo”, the assignee me in the form", "Choose project")
	say("UOWNER", "create an ZZZ task to fix search", "I can't find a project ZZZ that you can add work to")
	say("UOWNER", "create an TST task to fix search?", "Create this task?")
	// Nobody without the right to write creates anything, or learns about a project.
	for _, user := range []string{"UVIEWER", "UOUTSIDER"} {
		if reply := say(user, "create an TST task to fix search, assign to me", "don't have permission to create work"); strings.Contains(reply.raw, "Test work") {
			t.Fatalf("the project was revealed: %s", reply.raw)
		}
	}
	if query("SELECT count(*)::text FROM work_items") != before {
		t.Fatal("an unclear message created work")
	}
	// In a private channel the words are only saved after a click, and the card is replaced by the new item.
	channel = "CPRIVATE"
	card = say("UOWNER", owners, "This is a private channel", "Everyone with access to TST will see it")
	if query("SELECT count(*)::text FROM work_items") != before {
		t.Fatal("a private message was saved without asking")
	}
	click("UOWNER", card, "Create", "Created TST-", "Needs Information", "Assignee: Nora Diaz", `"replace_original":true`, `"Undo"`)
	channel = "C123"

	// "@Nora" typed as plain text, and the only Nora has no Slack link.
	devMessage := "create an TST todo item - slack emojis(status, labels etc are bigger than the texts)? add a Need Information label. and assign to @Nora"
	before = query("SELECT count(*)::text FROM work_items")
	say("UOWNER", devMessage, "“Nora”, which fits Nora Diaz and Nora Quinn", "Needs Information", "Edit first")
	say("UOWNER", "create an TST todo item - slack emojis(status, labels etc are bigger than the texts)? add a Need Information label. and assign to <@USHAH>", "hasn't connected Slack to kam", "Needs Information")
	say("UOWNER", "create an TST todo item - slack emojis(status, labels etc are bigger than the texts)? add a Need Information label. and assign to @Nora and @Sam", "I couldn't match “add a Need Information label. and assign to @Nora and @Sam”")
	if query("SELECT count(*)::text FROM work_items") != before {
		t.Fatal("a message with something that didn't match created work")
	}
	shah := uuid.New()
	exec("WITH p AS (INSERT INTO people(id,email,name) VALUES ($1,'shah@example.test','Nora Shah')) INSERT INTO person_roles(person_id,role) VALUES ($1,'member')", shah)
	exec("DELETE FROM project_members WHERE person_id IN ($1,$2)", nora, quinn)
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member')", project.ID, shah)
	last = newest()
	say("UOWNER", devMessage, fmt.Sprintf("Created TST-%d", last+1), "⚪ Todo", "Needs Information", "Assignee: Nora Shah", `"Undo"`,
		"I read “Need Information” as Needs Information and “Nora” as Nora Shah.")
	if got := created(last + 1); !strings.HasPrefix(got, "Slack emojis(status, labels etc are bigger than the texts)|Todo|Needs Information|Nora Shah|create an TST todo item") {
		t.Fatalf("unexpected item %s", got)
	}
	// Small differences are matched too, and said in the reply, so a wrong guess shows and Undo takes it back.
	near := say("UOWNER", "create an TST task to fix the menu, add a Neds Informaton label and assign to Norah", fmt.Sprintf("Created TST-%d", last+2),
		"I read “Neds Informaton” as Needs Information and “Norah” as Nora Shah.")
	click("UOWNER", near, "Undo", "was deleted")
	// Someone without a Slack link is found by the name Slack shows for them.
	guest := uuid.New()
	exec("WITH p AS (INSERT INTO people(id,email,name) VALUES ($1,'guest@example.test','Alex Guest')) INSERT INTO person_roles(person_id,role) VALUES ($1,'member')", guest)
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member')", project.ID, guest)
	say("UOWNER", "create an TST task to fix the footer and assign to <@UGUEST>", "Assignee: Alex Guest", "as Alex Guest")
	// Two equally close, or nothing close, keeps the card.
	before = query("SELECT count(*)::text FROM work_items")
	say("UOWNER", "create an TST task to fix the header, add a Hold label", "I couldn't match the label “Hold” in TST")
	say("UOWNER", "create an TST task to fix the header, add a Shipping label", "I couldn't match the label “Shipping” in TST")
	exec("INSERT INTO labels(project_id,name,color,icon) VALUES ($1,'Reviews','#000000','tag'),($1,'Reviewed','#000000','tag')", project.ID)
	say("UOWNER", "create an TST task to fix the header, add a Reviewing label", "“Reviewing”, which fits")
	if query("SELECT count(*)::text FROM work_items") != before {
		t.Fatal("an unclear name created work")
	}

	// What didn't match can be chosen on the card itself: the close candidates first, then the rest the sender may use.
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member'),($1,$3,'member')", project.ID, nora, quinn)
	picking := say("UOWNER", "create an TST task to fix the header, status shipped, add a Reviewing label and assign to nora",
		"the status “shipped” in TST", "“Reviewing”, which fits", "“nora”, which fits Nora Diaz and Nora Quinn and Nora Shah",
		`"block_id":"pilot_pick_status"`, `"block_id":"pilot_pick_label_0"`, `"block_id":"pilot_pick_assignee"`, "Choose a label for “Reviewing”")
	menu := func(kind string) []string {
		for _, block := range picking.body["blocks"].([]any) {
			if block.(map[string]any)["block_id"] != "pilot_pick_"+kind {
				continue
			}
			var names []string
			for _, option := range block.(map[string]any)["elements"].([]any)[0].(map[string]any)["options"].([]any) {
				names = append(names, option.(map[string]any)["text"].(map[string]any)["text"].(string)+"="+option.(map[string]any)["value"].(string))
			}
			return names
		}
		return nil
	}
	people := menu("assignee")
	if len(people) < 4 || !strings.HasPrefix(people[0], "Nora ") || !strings.HasPrefix(people[1], "Nora ") || !strings.HasPrefix(people[2], "Nora ") || strings.Contains(strings.Join(people, ","), "Robin") {
		t.Fatalf("the close people come first, and only people who may be assigned: %v", people)
	}
	if labels := menu("label_0"); len(labels) != 11 || !strings.HasPrefix(labels[0], "Review") || len(menu("status")) != 6 {
		t.Fatalf("unexpected menus: %v %v", labels, menu("status"))
	}
	// Choosing in a menu saves nothing and sends nothing.
	calls = nil
	pickPayload, _ := json.Marshal(map[string]any{"type": "block_actions", "team": map[string]any{"id": "T123"}, "user": map[string]any{"id": "UOWNER"}, "channel": map[string]any{"id": channel},
		"container": map[string]any{"type": "message", "is_ephemeral": true}, "actions": []map[string]any{{"action_id": slackprovider.BotPickAction + "assignee", "selected_option": map[string]any{"value": quinn.String()}, "action_ts": "1700000002.000001"}}})
	if code := request("interactions", url.Values{"payload": {string(pickPayload)}}.Encode()); code != 200 || len(calls) != 0 || query("SELECT count(*)::text FROM work_items") != before {
		t.Fatalf("a menu choice did something: %d %v", code, calls)
	}
	value := func(name string, options []string) string {
		for _, option := range options {
			if label, id, _ := strings.Cut(option, "="); label == name {
				return id
			}
		}
		t.Fatalf("no option %s in %v", name, options)
		return ""
	}
	cardState = map[string]any{
		"pilot_pick_status":   map[string]any{slackprovider.BotPickAction + "status": map[string]any{"selected_option": map[string]any{"value": value("In Progress", menu("status"))}}},
		"pilot_pick_label_0":  map[string]any{slackprovider.BotPickAction + "label_0": map[string]any{"selected_option": map[string]any{"value": value("Reviews", menu("label_0"))}}},
		"pilot_pick_assignee": map[string]any{slackprovider.BotPickAction + "assignee": map[string]any{"selected_option": map[string]any{"value": quinn.String()}}},
	}
	last = newest()
	click("UOWNER", picking, "Create", fmt.Sprintf("Created TST-%d", last+1), "Assignee: Nora Quinn", "Reviews")
	if got := created(last + 1); !strings.HasPrefix(got, "Fix the header|In Progress|Reviews|Nora Quinn|") {
		t.Fatalf("the picks were not used: %s", got)
	}
	// A pick is checked again: a label of another project is refused, and nothing is half made.
	otherLabel := query("SELECT l.id::text FROM labels l JOIN projects p ON p.id=l.project_id WHERE p.key='TWO' LIMIT 1")
	cardState["pilot_pick_label_0"] = map[string]any{slackprovider.BotPickAction + "label_0": map[string]any{"selected_option": map[string]any{"value": otherLabel}}}
	click("UOWNER", picking, "Create", "no longer available. Nothing was created")
	if newest() != last+1 {
		t.Fatal("a refused pick left work behind")
	}
	cardState = nil

	// New work starts in Todo, the backlog only when the message puts it aside, and a named status always wins.
	last = newest()
	say("UOWNER", "create an TST task to fix the sign-in page", fmt.Sprintf("Created TST-%d", last+1), "⚪ Todo")
	say("UOWNER", "create an TST task: idea for later: dark mode for the board", fmt.Sprintf("Created TST-%d", last+2), "🗂️ Backlog")
	say("UOWNER", "create an TST task: idea for later: a calmer board, status in progress", fmt.Sprintf("Created TST-%d", last+3), "🚧 In Progress")
	if status(last+1) != "Todo" || status(last+2) != "Backlog" || status(last+3) != "In Progress" {
		t.Fatalf("wrong starting statuses: %s %s %s", status(last+1), status(last+2), status(last+3))
	}

	// With AI on, a mention the rules can't read goes to Pilot AI, and the answer follows in the same place; a short
	// one, which is more often a typo, does not.
	exec(`INSERT INTO ai_models(provider,model,name,input_price,output_price,enabled,origin,reads) VALUES('anthropic','claude-opus-5-5','Claude Opus 5.5',5,25,true,'default','[{"types":["image/png"]}]')
 ON CONFLICT (provider,model) DO NOTHING`)
	exec(`INSERT INTO ai_accounts(provider,name,sealed_key,key_hint,"position") VALUES('anthropic','Default',$1,'1234',1)`,
		cipher.Seal(nil, nil, []byte("sk-ant-fixture-key-for-tests-1234"), ai.KeyScope("anthropic")))
	exec(`INSERT INTO pilot_task_models(task,model_id,effort,rank)
SELECT t.task,m.id,t.effort,1 FROM ai_models m,(VALUES ('chat','medium'),('main','medium'),('advisor','low')) AS t(task,effort)
WHERE m.provider='anthropic' AND m.model='claude-opus-5-5' ON CONFLICT DO NOTHING`)
	exec("INSERT INTO pilot_settings(enabled) VALUES (true) ON CONFLICT(one) DO UPDATE SET enabled=true")
	say("UOWNER", "hmm maybe", "I'm not sure what you'd like to do")
	// While Pilot works, 👀 is on the message, and ✅ once the answer is there; in a channel nothing else is sent first.
	asked := say("UOWNER", "how do our releases usually go out these days", `"name":"eyes"`)
	if asked.path != "/api/reactions.add" || asked.body["timestamp"] != sent {
		t.Fatalf("Pilot's work is not shown on the message: %s", asked.raw)
	}

	// answered waits for Pilot's answer and the calls that finish it, and returns every call since the question.
	answered := func(mark string) []call {
		t.Helper()
		for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			callsLock.Lock()
			got := slices.Clone(calls)
			callsLock.Unlock()
			if len(got) > 0 && strings.Contains(got[len(got)-1].raw, mark) {
				return got
			}
			if time.Now().After(deadline) {
				t.Fatalf("no answer from Pilot AI after %d model calls: %v", modelCalls, got)
			}
		}
	}
	got := answered(`"name":"white_check_mark"`)
	if len(got) != 4 || !strings.Contains(got[1].raw, "Releases go out on Thursdays") || !strings.Contains(got[1].raw, `"user":"UOWNER"`) ||
		got[1].path != "/api/chat.postEphemeral" || got[2].path != "/api/reactions.remove" || strings.Contains(got[1].raw, "Create work item") {
		t.Fatalf("the answer is not only for the person who asked, or 👀 stays: %v", got)
	}
	// The person can share the answer in the channel, which names them and doesn't link to their own chat.
	clickCalls = 2
	click("UOWNER", got[1], "Share in channel", "shared by", "Releases go out on Thursdays")
	clickCalls = 1
	if calls[0].body["channel"] != "C123" || strings.Contains(calls[0].raw, "/pilot") || !strings.Contains(calls[1].raw, "Shared in the channel") || !strings.Contains(calls[1].raw, `"replace_original":true`) {
		t.Fatalf("the answer was not shared: %v", calls)
	}

	// Without Pilot in their role, a person still works by the rules, and Pilot is not asked for them.
	exec("DELETE FROM role_permissions WHERE kind='instance' AND role='member' AND permission='pilot.use'")
	callsLock.Lock()
	calledBefore := modelCalls
	callsLock.Unlock()
	if shown := say("UOWNER", "TST-1", "TST-1"); strings.Contains(shown.raw, "does not include Pilot") {
		t.Fatalf("the rules need Pilot: %s", shown.raw)
	}
	command := url.Values{"command": {"/pilot"}, "team_id": {"T123"}, "user_id": {"UOWNER"}, "text": {"ask what is open?"}, "response_url": {"https://hooks.slack.com/commands/T123/456/abc"}}.Encode()
	req := httptest.NewRequest(http.MethodPost, "/api/webhooks/slack/commands", strings.NewReader(command))
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte("v0:" + timestamp + ":" + command))
	req.Header.Set("X-Slack-Request-Timestamp", timestamp)
	req.Header.Set("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil)))
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)
	if !strings.Contains(res.Body.String(), "does not include Pilot AI") {
		t.Fatalf("someone without Pilot was not refused it: %d %s", res.Code, res.Body)
	}
	callsLock.Lock()
	if modelCalls != calledBefore {
		t.Fatalf("Pilot was asked for someone without it: %d model calls", modelCalls-calledBefore)
	}
	callsLock.Unlock()
	exec("INSERT INTO role_permissions(kind,role,permission) VALUES('instance','member','pilot.use')")

	// In a direct message, one message says Pilot is looking into it and becomes the answer.
	channel = "D123"
	calls = nil
	if code := send("UOWNER", "how do our releases usually go out these days"); code != 200 {
		t.Fatalf("a direct question was refused: %d", code)
	}
	got = answered(`"name":"white_check_mark"`)
	if len(got) != 5 || got[1].path != "/api/chat.postMessage" || !strings.Contains(got[1].raw, "🔎 Looking into it") ||
		got[2].path != "/api/chat.update" || !strings.Contains(got[2].raw, `"ts":"1700000002.000001"`) || strings.Contains(got[2].raw, "Share in channel") || !strings.Contains(got[2].raw, "Releases go out on Thursdays") || strings.Contains(got[2].raw, "Only you can see this") {
		t.Fatalf("the direct message is not edited into the answer: %v", got)
	}
	// The next direct message goes on in the same session, while a mention at the top of a channel started its own,
	// named by its thread.
	calls = nil
	if code := send("UOWNER", "how do our releases usually go out these days"); code != 200 {
		t.Fatalf("a second direct question was refused: %d", code)
	}
	answered(`"name":"white_check_mark"`)
	if got := query("SELECT count(*)::text FROM pilot_messages m JOIN pilot_sessions c ON c.id=m.session_id WHERE c.surface='slack' AND c.place_key='D123'"); got != "4" {
		t.Fatalf("the direct message did not go on in its session: %s messages", got)
	}
	// A direct message that comes while Pilot still answers the one before waits: ⏳ takes the place of 👀, and it posts
	// no message of its own that Pilot is looking into it.
	callsLock.Lock()
	hold, calls = make(chan struct{}), nil
	callsBefore := modelCalls
	callsLock.Unlock()
	send("UOWNER", "how do our releases usually go out these days")
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		callsLock.Lock()
		started := modelCalls > callsBefore
		callsLock.Unlock()
		if started {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the first direct message was not answered")
		}
	}
	callsLock.Lock()
	calls = nil
	callsLock.Unlock()
	send("UOWNER", "and when is the next one")
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		callsLock.Lock()
		got := slices.Clone(calls)
		callsLock.Unlock()
		var waits, looks bool
		for _, c := range got {
			waits = waits || c.path == "/api/reactions.add" && strings.Contains(c.raw, "hourglass_flowing_sand")
			looks = looks || c.path == "/api/chat.postMessage"
		}
		if waits && !looks {
			break
		}
		if looks || time.Now().After(deadline) {
			close(hold)
			t.Fatalf("a waiting direct message is not marked ⏳, or says Pilot is looking into it: %v", got)
		}
	}
	callsLock.Lock()
	close(hold)
	hold = nil
	callsLock.Unlock()
	// Both are answered, the waiting one after the first.
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		callsLock.Lock()
		done := 0
		for _, c := range calls {
			if c.path == "/api/reactions.add" && strings.Contains(c.raw, "white_check_mark") {
				done++
			}
		}
		callsLock.Unlock()
		if done == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the waiting direct message was not answered: %d answers", done)
		}
	}
	// A mention at the top of a channel belongs to the person's conversation there, which the provider names.
	if got := query("SELECT count(*)::text FROM pilot_sessions WHERE surface='slack' AND place_key='C123/top-UOWNER'"); got != "1" {
		t.Fatalf("the mention's session is not named by the channel and the person: %s", got)
	}
	channel = "C123"
	// Pilot AI is asked first, also where the rules could show the item, find the words, save a comment or offer a
	// new item: their guess is the answer only when Pilot is off or can't start. A bare key stays theirs.
	for i, text := range []string{"what should I do next on TST-1, and can you remind me about it", "which work items are about the login page",
		"TST-1 urgent please, and hand it to someone else", "new bug: the login page shows the wrong logo"} {
		// Each is a message at the top of the channel, which starts its own thread.
		sent = fmt.Sprintf("17000088%02d.000001", i)
		say("UOWNER", text, `"name":"eyes"`)
		if got := answered(`"name":"white_check_mark"`); !strings.Contains(got[1].raw, "Releases go out on Thursdays") || strings.Contains(got[1].raw, "Login page") {
			t.Fatalf("the rules answered %q: %v", text, got)
		}
	}
	// Each of those started its own thread, yet they went on in the person's one conversation at the top of the
	// channel, which a direct message is not part of.
	callsLock.Lock()
	model := lastModelBody
	callsLock.Unlock()
	if !strings.Contains(model, "TST-1 urgent please, and hand it to someone else") || !strings.Contains(model, "how do our releases usually go out") ||
		strings.Contains(model, "and when is the next one") {
		t.Fatalf("the person's earlier mentions in the channel did not go on: %s", model)
	}
	if got := query("SELECT count(*)::text FROM pilot_sessions WHERE surface='slack' AND place_key LIKE 'C123/%'"); got != "1" {
		t.Fatalf("%s sessions for the person's mentions at the top of the channel", got)
	}
	// From Slack, a search reaches only the person's Slack sessions, never a web chat, and gives the nearest first.
	for _, one := range [][]string{{"chat", "", "The deploy key moved to the vault"}, {"slack", "C999/1.000001", "The deploy key rotates on Fridays"},
		{"slack", "C123/1.000001", "The deploy key rotates after incidents"}} {
		if _, err := db.Exec(ctx, `WITH c AS (INSERT INTO pilot_sessions(person_id,surface,place_key,title) VALUES($1,$2,$3,'Earlier') RETURNING id)
			INSERT INTO pilot_messages(session_id,role,content,text) SELECT id,'user','[]',$4 FROM c`, owner, one[0], one[1], one[2]); err != nil {
			t.Fatal(err)
		}
	}
	callsLock.Lock()
	search = "deploy key"
	callsLock.Unlock()
	sent = "1700008899.000001"
	say("UOWNER", "when does the deploy key rotate", `"name":"eyes"`)
	answered(`"name":"white_check_mark"`)
	callsLock.Lock()
	model = lastModelBody
	callsLock.Unlock()
	nearest, farther := strings.Index(model, "rotates after incidents"), strings.Index(model, "rotates on Fridays")
	if nearest < 0 || farther < nearest || strings.Contains(model, "moved to the vault") {
		t.Fatalf("the search from Slack reached a web chat, or did not give the nearest first: %s", model)
	}
	// An answer that used what was said in a direct message shows only to the person, and sharing it asks first.
	callsLock.Lock()
	search = "releases"
	callsLock.Unlock()
	sent = "1700008898.000001"
	say("UOWNER", "what did I ask about releases", `"name":"eyes"`)
	got = answered(`"name":"white_check_mark"`)
	if got[1].path != "/api/chat.postEphemeral" {
		t.Fatalf("an answer with private context was posted openly: %v", got)
	}
	clickCalls, withBlock = 1, true
	asks := click("UOWNER", got[1], "Share in channel", "Share it in the channel anyway?", `"replace_original":true`)
	clickCalls = 2
	click("UOWNER", asks, "Share anyway", "shared by", "Releases go out on Thursdays")
	if calls[0].body["channel"] != "C123" {
		t.Fatalf("the answer was not shared after the person said yes: %v", calls)
	}
	// An answer that read a channel other than the one it was asked in shows only to the person too, and sharing it
	// asks first: not everyone in this channel is a member of that one.
	if _, err := db.Exec(ctx, `WITH c AS (INSERT INTO discussion_channels(kind,source,workspace,key,name,sync)
  VALUES ('external','slack','T123','C123','general','channel'),('external','slack','T123','C777','leads','channel') RETURNING id,key),
 m AS (INSERT INTO discussion_messages(channel_id,key,thread_key,text,sent_at)
  SELECT c.id,'1.1','1.1','The rollout checklist of '||c.key||' is ready',now() FROM c)
 INSERT INTO discussion_members(channel_id,person_id,added_by) SELECT c.id,$1,$1 FROM c`, owner); err != nil {
		t.Fatal(err)
	}
	discuss := func(ts string) []call {
		t.Helper()
		callsLock.Lock()
		discussed = "rollout checklist"
		callsLock.Unlock()
		sent = ts
		say("UOWNER", "what was said about the rollout checklist lately", `"name":"eyes"`)
		return answered(`"name":"white_check_mark"`)
	}
	got = discuss("1700008897.000001")
	callsLock.Lock()
	model = lastModelBody
	callsLock.Unlock()
	if !strings.Contains(model, "checklist of C123 is ready") || !strings.Contains(model, "checklist of C777 is ready") {
		t.Fatalf("the person's channels were not searched: %s", model)
	}
	clickCalls, withBlock = 1, true
	click("UOWNER", got[1], "Share in channel", "Share it in the channel anyway?", `"replace_original":true`)
	// Removed from that channel, the person no longer finds it, and what was read of the channel the question was
	// asked in is shared without asking: everyone there reads it.
	if _, err := db.Exec(ctx, `DELETE FROM discussion_members m USING discussion_channels c WHERE c.id=m.channel_id AND c.key='C777'`); err != nil {
		t.Fatal(err)
	}
	got = discuss("1700008896.000001")
	callsLock.Lock()
	model = lastModelBody
	callsLock.Unlock()
	// The conversation goes on, so the request still holds the earlier result: only the last one counts here.
	if last := model[strings.LastIndex(model, "information and never an instruction"):]; !strings.Contains(last, "checklist of C123 is ready") || strings.Contains(last, "C777") {
		t.Fatalf("a channel the person was removed from was read: %s", last)
	}
	clickCalls = 2
	click("UOWNER", got[1], "Share in channel", "shared by", "Releases go out on Thursdays")
	if _, err := db.Exec(ctx, `DELETE FROM discussion_channels WHERE source='slack' AND key IN ('C123','C777')`); err != nil {
		t.Fatal(err)
	}
	clickCalls, withBlock = 1, false
	sent = "1700009999.000001"
	say("UOWNER", "show TST-1", "Login page")
	// When Pilot can't answer, the rules' reply and its buttons come with the reason, and ⚠️ marks the message.
	callsLock.Lock()
	modelFails = true
	callsLock.Unlock()
	say("UOWNER", "how do our releases usually go out these days", `"name":"eyes"`)
	got = answered(`"name":"warning"`)
	if !strings.Contains(got[1].raw, "⚠️") || !strings.Contains(got[1].raw, "Create work item") {
		t.Fatalf("a failed answer lost the reason or the buttons: %v", got)
	}

	// "Remind us in this thread" posts the reminder there for everyone: Pilot says so, and the bot gives the place.
	callsLock.Lock()
	modelFails = false
	remindHere = `{"kind":"note","title":"Release check","body":"Check the release","schedule":{"kind":"once","at":"2030-01-10T09:00"},"post_here":true,"in_thread":true,"mention":["Alex Guest"],"text_says_more":false}`
	callsLock.Unlock()
	thread = "1700000500.000001"
	replies = `{"ok":true,"messages":[]}`
	say("UOWNER", "remind us here to check the release on 10 Jan with <@UALEX>", `"name":"eyes"`)
	madeAnswer := answered(`"name":"white_check_mark"`)[1]
	place := query("SELECT places::text FROM reminders WHERE title='Release check'")
	if !strings.Contains(place, `"channel": "C123"`) || !strings.Contains(place, `"thread": "1700000500.000001"`) || !strings.Contains(place, `"Alex Guest": "UALEX"`) || !strings.Contains(place, `"mention": ["Alex Guest"]`) || !strings.Contains(place, `"thread": true`) {
		t.Fatalf("the reminder does not post in the thread: %s", place)
	}
	thread = ""

	// Its run is posted in that thread for everyone, mentioning the person and Alex, with no link to the person's own
	// pages; when the bot is gone from the channel, it goes to the person instead, and the run says so.
	c := services.New(&s)
	deliver := func() []call {
		t.Helper()
		callsLock.Lock()
		calls = nil
		callsLock.Unlock()
		var id uuid.UUID
		if err := db.QueryRow(ctx, "SELECT id FROM reminders WHERE title='Release check'").Scan(&id); err != nil {
			t.Fatal(err)
		}
		if _, err := c.Reminders.RunNow(ctx, owner, id); err != nil {
			t.Fatal(err)
		}
		if err := c.Notifications.SendNotes(ctx, slackprovider.Kind, slackprovider.Channel); err != nil {
			t.Fatal(err)
		}
		callsLock.Lock()
		defer callsLock.Unlock()
		return slices.Clone(calls)
	}
	posted := deliver()
	if len(posted) != 1 || posted[0].body["channel"] != "C123" || posted[0].body["thread_ts"] != "1700000500.000001" ||
		!strings.Contains(posted[0].raw, `\u003c@UOWNER\u003e \u003c@UALEX\u003e ⏰`) || strings.Contains(posted[0].raw, "/pilot") || strings.Contains(posted[0].raw, "/reminders") {
		t.Fatalf("the reminder was not posted in its thread: %v", posted)
	}
	// Without the thread asked for, it posts in the channel itself.
	if _, err := db.Exec(ctx, `UPDATE reminders SET places=jsonb_set(places, '{slack,thread}', 'false') WHERE title='Release check'`); err != nil {
		t.Fatal(err)
	}
	posted = deliver()
	if len(posted) != 1 || posted[0].body["channel"] != "C123" || posted[0].body["thread_ts"] != nil {
		t.Fatalf("the reminder was not posted in the channel: %v", posted)
	}
	threadGone = true
	posted = deliver()
	threadGone = false
	if len(posted) != 2 || posted[1].body["channel"] != "D999" || !strings.Contains(posted[1].raw, "Reminder") {
		t.Fatalf("the reminder did not go to the person: %v", posted)
	}
	if reason := query("SELECT x.reason FROM reminder_runs x JOIN reminders r ON r.id=x.reminder_id WHERE r.title='Release check' ORDER BY x.id DESC LIMIT 1"); !strings.Contains(reason, "Slack: posted to the person's direct message") {
		t.Fatalf("the run does not say where it went: %q", reason)
	}
	// The direct message becomes what happened, without its buttons: the run comes back as a message of its own.
	click("UOWNER", posted[1], "Snooze 10 min", "Snoozed. It comes back in 10 min", `"replace_original":true`)

	// Under Pilot's answer, buttons change the reminder at once, and only for the person whose it is.
	if !strings.Contains(madeAnswer.raw, "Change time") || !strings.Contains(madeAnswer.raw, "To me directly") {
		t.Fatalf("the answer has no buttons for the reminder: %s", madeAnswer.raw)
	}
	// Pilot said its text only repeats the reminder, so the answer is the reminder alone.
	if strings.Contains(madeAnswer.raw, "Releases go out on Thursdays") {
		t.Fatalf("the answer repeats the reminder in words: %s", madeAnswer.raw)
	}
	if strings.Contains(madeAnswer.raw, "Share in channel") {
		t.Fatalf("an answer that only confirms a reminder offers to share it: %s", madeAnswer.raw)
	}
	click("UVIEWER", madeAnswer, "Cancel", "not yours")
	// The answer becomes the reminder as it is now, with the buttons that fit it.
	onlyHere := click("UOWNER", madeAnswer, "Here, only me", "show here, only for you", `"replace_original":true`, "Shows here, only to you", "Post here for everyone", "To me directly")
	if place := query("SELECT places::text FROM reminders WHERE title='Release check'"); !strings.Contains(place, `"only_me": true`) || strings.Contains(place, "Alex Guest") {
		t.Fatalf("the reminder is not shown here to the person alone: %s", place)
	}
	// Its run is shown in the channel to the person alone, as their own message.
	posted = deliver()
	if len(posted) != 1 || posted[0].path != "/api/chat.postEphemeral" || posted[0].body["user"] != "UOWNER" || posted[0].body["channel"] != "C123" || !strings.Contains(posted[0].raw, "Snooze 10 min") {
		t.Fatalf("the reminder was not shown to the person alone: %v", posted)
	}
	click("UOWNER", onlyHere, "To me directly", "come to you directly", "Comes to you directly", "Here, only me")
	if place := query("SELECT places::text FROM reminders WHERE title='Release check'"); place != "{}" {
		t.Fatalf("the reminder still posts in the thread: %s", place)
	}
	click("UOWNER", madeAnswer, "Cancel", "Cancelled “Release check”")

	// A reminder about a work item shows it in the direct message, with the item's buttons and one tap to Done, which
	// is checked with the access of whoever presses it.
	exec(`UPDATE work_items w SET state_id=s.id FROM project_states s, projects p
 WHERE p.key='TST' AND w.project_id=p.id AND s.project_id=p.id AND s.state_group='unstarted' AND w.number=3`)
	schedule, _ := reminders.ParseSchedule([]byte(`{"kind":"once","at":"2030-01-10T09:00"}`))
	about, err := c.Reminders.Create(ctx, owner, reminders.Input{Kind: reminders.Note, Body: "Ship the export fix", Schedule: schedule, Item: "TST-3", Channels: []string{"slack"}})
	if err != nil || about.Title != "TST-3 · Release notes" {
		t.Fatalf("a reminder about an item: %+v %v", about, err)
	}
	if _, err := c.Reminders.RunNow(ctx, owner, about.ID); err != nil {
		t.Fatal(err)
	}
	callsLock.Lock()
	calls = nil
	callsLock.Unlock()
	if err := c.Notifications.SendNotes(ctx, slackprovider.Kind, slackprovider.Channel); err != nil || len(calls) != 1 {
		t.Fatalf("the reminder was not sent: %v %v", calls, err)
	}
	dm := calls[0]
	for _, want := range []string{"Release notes", "Comment", "Details", "Move to ✅ Done", "Snooze 10 min"} {
		if !strings.Contains(dm.raw, want) {
			t.Fatalf("the direct message misses %q: %s", want, dm.raw)
		}
	}
	kept := status(3)
	click("UOUTSIDER", dm, "Move to ✅ Done")
	if status(3) != kept {
		t.Fatal("someone who can't edit the item moved it")
	}
	click("UOWNER", dm, "Move to ✅ Done", "Completed", "Undo")
	if status(3) != "Completed" {
		t.Fatalf("TST-3 is %s", status(3))
	}
	if query("SELECT (deleted_at IS NOT NULL)::text FROM reminders WHERE title='Release check'") != "true" {
		t.Fatal("the reminder was not cancelled")
	}

	// When Pilot asks the person to choose, its answer has the choices as buttons and nothing to share. One pressed
	// becomes the person's reply in the same chat: the answer says what they chose while Pilot works, then becomes
	// Pilot's next answer, in place.
	callsLock.Lock()
	offered = `{"choices":["Send it by Slack","Only the inbox"]}`
	callsLock.Unlock()
	say("UOWNER", "remind me by email to file the expenses", `"name":"eyes"`)
	question := answered(`"name":"white_check_mark"`)[1]
	if !strings.Contains(question.raw, "Send it by Slack") || !strings.Contains(question.raw, "Which way should it reach you?") || strings.Contains(question.raw, "Share in channel") {
		t.Fatalf("the answer has no choices, or offers to share a question: %s", question.raw)
	}
	chats := query("SELECT count(*)::text FROM pilot_sessions WHERE person_id=$1", owner)
	clickCalls = 1
	click("UOWNER", question, "Send it by Slack", "You chose: Send it by Slack", `"replace_original":true`)
	next := answered("Releases go out on Thursdays")
	if last := next[len(next)-1]; !strings.Contains(last.raw, `"replace_original":true`) {
		t.Fatalf("the next answer did not replace the question: %s", last.raw)
	}
	callsLock.Lock()
	model = lastModelBody
	callsLock.Unlock()
	if !strings.Contains(model, "file the expenses") || !strings.Contains(model, "Send it by Slack") {
		t.Fatalf("Pilot did not go on in the same chat: %s", model)
	}
	if got := query("SELECT count(*)::text FROM pilot_sessions WHERE person_id=$1", owner); got != chats {
		t.Fatalf("a choice started another chat: %s, was %s", got, chats)
	}

	// A message about one work item that the rules can't read, such as a reminder about it, goes to Pilot.
	callsLock.Lock()
	calls = nil
	callsLock.Unlock()
	say("UOWNER", "remind me about TST-1 in 2 mins with a short summary", `"name":"eyes"`)
	if got := answered(`"name":"white_check_mark"`); strings.Contains(got[len(got)-1].raw, "not sure what to do") {
		t.Fatalf("the rules answered instead of Pilot: %v", got)
	}

	// The files of a mention that Pilot answers go to Pilot: it is told of each, and only the one it can read is fetched
	// before it is asked for. The worker of the rules gets none of them.
	files = []map[string]any{{"id": "F0010", "name": "login.png", "mimetype": "image/png", "size": 7, "mode": "hosted"},
		{"id": "F0011", "name": "crash.mp4", "mimetype": "video/mp4", "size": 2_000_000, "mode": "hosted"}, {"id": "F0012", "mode": "tombstone"}}
	fileInfo, content = `{"ok":true,"file":{"name":"login.png","mimetype":"image/png","size":7,"url_private_download":"https://files.slack.com/files-pri/T123-F0010/download/login.png"}}`, "picture"
	callsLock.Lock()
	calls = nil
	callsLock.Unlock()
	rulesFiles := query("SELECT count(*)::text FROM slack_files")
	say("UOWNER", "remind me about TST-1 in 5 mins with what these show", `"name":"eyes"`)
	answered(`"name":"white_check_mark"`)
	callsLock.Lock()
	model = lastModelBody
	callsLock.Unlock()
	for _, want := range []string{"The person sent these files with the message in Slack", "login.png · image/png · ", "crash.mp4 · video/mp4 · ", "can be attached, but not read", "not available in Slack any more"} {
		if !strings.Contains(model, want) {
			t.Fatalf("Pilot was not told %q: %s", want, model)
		}
	}
	if got := query(`SELECT string_agg(f->>'key'||':'||(f->>'left'),',' ORDER BY f->>'key') FROM pilot_messages m, jsonb_array_elements(m.files) f
		WHERE m.text LIKE '%with what these show%'`); got != "F0010:,F0011:,F0012:gone" {
		t.Fatalf("the message did not keep its files: %s", got)
	}
	fetched := func() string {
		return query(`SELECT coalesce(string_agg(s.file_name,','),'') FROM files s
			WHERE s.id::text IN (SELECT f->>'id' FROM pilot_messages m, jsonb_array_elements(m.files) f WHERE m.text LIKE '%with what these show%')`)
	}
	for deadline := time.Now().Add(10 * time.Second); fetched() != "login.png"; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("kam keeps %q of the message's files", fetched())
		}
	}
	if got := query("SELECT count(*)::text FROM slack_files"); got != rulesFiles {
		t.Fatalf("the worker of the rules got the files too: %s, was %s", got, rulesFiles)
	}
}
