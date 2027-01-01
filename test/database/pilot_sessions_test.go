package database

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	projectsq "kam/internal/core/projects/queries"

	"kam/internal/integrations/github"

	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/core/items"
	"kam/internal/core/pilot"
	"kam/internal/core/pilot/engine"
	"kam/test/fakes"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type block struct{ kind, a, b string }

func scripted(stop string, blocks ...block) string {
	var out strings.Builder
	event := func(name, data string) { fmt.Fprintf(&out, "event: %s\ndata: %s\n\n", name, data) }
	event("message_start", `{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"usage":{"input_tokens":1000,"output_tokens":1,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}}`)
	for i, b := range blocks {
		start, delta := "", ""
		switch b.kind {
		case "text":
			start, delta = `{"type":"text","text":""}`, fmt.Sprintf(`{"type":"text_delta","text":%q}`, b.a)
		case "thinking":
			start, delta = `{"type":"thinking","thinking":"","signature":""}`, fmt.Sprintf(`{"type":"signature_delta","signature":%q}`, b.a)
		case "tool":
			start, delta = fmt.Sprintf(`{"type":"tool_use","id":"toolu_%d_%s","name":%q,"input":{}}`, i, b.a, b.a), fmt.Sprintf(`{"type":"input_json_delta","partial_json":%q}`, b.b)
		case "web":
			start, delta = fmt.Sprintf(`{"type":"server_tool_use","id":%q,"name":"web_fetch","input":{}}`, b.a), fmt.Sprintf(`{"type":"input_json_delta","partial_json":%q}`, `{"url":"`+b.b+`"}`)
		case "search":
			start, delta = fmt.Sprintf(`{"type":"server_tool_use","id":%q,"name":"web_search","input":{}}`, b.a), fmt.Sprintf(`{"type":"input_json_delta","partial_json":%q}`, `{"query":"`+b.b+`"}`)
		case "found":
			start = fmt.Sprintf(`{"type":"web_search_tool_result","tool_use_id":%q,"content":%s}`, b.a, b.b)
		case "page":
			start = fmt.Sprintf(`{"type":"web_fetch_tool_result","tool_use_id":%q,"content":%s}`, b.a, b.b)
		case "fallback":
			start = `{"type":"fallback","from":{"model":"claude-opus-5-5"},"to":{"model":"claude-opus-4-8"}}`
		}
		event("content_block_start", fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":%s}`, i, start))
		if b.kind == "thinking" && b.b != "" {
			event("content_block_delta", fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":{"type":"thinking_delta","thinking":%q}}`, i, b.b))
		}
		if delta != "" {
			event("content_block_delta", fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":%s}`, i, delta))
		}
		event("content_block_stop", fmt.Sprintf(`{"type":"content_block_stop","index":%d}`, i))
	}
	event("message_delta", fmt.Sprintf(`{"type":"message_delta","delta":{"stop_reason":%q,"stop_sequence":null},"usage":{"output_tokens":100}}`, stop))
	event("message_stop", `{"type":"message_stop"}`)
	return out.String()
}

func TestPilotSessions(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_PILOT_SESSIONS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_PILOT_SESSIONS_DATABASE_URL to an empty test database")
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
	cipher := newSecretKey(t, fakeSecretKey)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	number := func(sql string, args ...any) (n int64) {
		t.Helper()
		if err := db.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	q := newTestQueries(db)
	owner, member := uuid.New(), uuid.New()
	exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,'owner@example.test','Casey','admin'),($2,'member@example.test','Jordan','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x", owner, member)
	for name, id := range map[string]uuid.UUID{"owner": owner, "member": member} {
		if err := startTestSession(ctx, q, name, id); err != nil {
			t.Fatal(err)
		}
	}
	projects := map[string]uuid.UUID{}
	for _, key := range []string{"TST", "OPS", "SEC"} {
		p, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: key, Name: key + " work", CreatorID: owner})
		if err != nil {
			t.Fatal(err)
		}
		projects[key] = p.ID
		exec("INSERT INTO work_items(project_id,number,title,description,state_id,created_by) SELECT $1,1,$2,'token=hunter2hunter2 details',id,$3 FROM project_states WHERE project_id=$1 AND state_group='started' LIMIT 1", p.ID, key+" checkout", owner)
	}
	join := func() {
		exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$3,'member'),($2,$3,'viewer') ON CONFLICT DO NOTHING", projects["TST"], projects["OPS"], member)
	}
	join()
	var guide uuid.UUID
	if err := db.QueryRow(ctx, "INSERT INTO wiki_pages(title,body,updated_by,created_by) VALUES('Release guide',$1,$2,$2) RETURNING id", strings.Repeat("release words ", 1000)+"THE END", owner).Scan(&guide); err != nil {
		t.Fatal(err)
	}

	const key = "sk-ant-fixture-key-for-tests-1234"
	var prompts []string
	var replies []string
	var body func(*http.Request) io.ReadCloser
	s := app.App{DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	s.AIHTTP = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodPost {
			return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"id":"claude-opus-5-5","type":"model"}`)), Request: req}, nil
		}
		raw, _ := io.ReadAll(req.Body)
		prompts = append(prompts, string(raw))
		res := &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Request: req}
		if body != nil {
			res.Body = body(req)
			return res, nil
		}
		if len(replies) == 0 {
			return nil, fmt.Errorf("no reply left")
		}
		// A reply that is not a stream, such as one to a request without tools, is a message of its own.
		if strings.HasPrefix(replies[0], "{") {
			res.Header.Set("Content-Type", "application/json")
		}
		res.Body = io.NopCloser(strings.NewReader(replies[0]))
		replies = replies[1:]
		return res, nil
	})}
	server := core.Handler(s)
	request := func(as, method, path, body string) *http.Request {
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		req.Header.Set("Origin", "https://kam.example.test")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: as})
		return req
	}
	call := func(as, method, path, body string, want int) string {
		t.Helper()
		res := httptest.NewRecorder()
		server.ServeHTTP(res, request(as, method, path, body))
		if res.Code != want {
			t.Fatalf("%s %s %s: want %d, got %d %s", as, method, path, want, res.Code, res.Body)
		}
		return res.Body.String()
	}
	check := func(text string, want bool, parts ...string) {
		t.Helper()
		for _, part := range parts {
			if strings.Contains(text, part) != want {
				t.Fatalf("%q should be present: %v, in %s", part, want, text)
			}
		}
	}
	start := func(as, body string) string {
		t.Helper()
		var made struct{ ID string }
		if err := json.Unmarshal([]byte(call(as, "POST", "/pilot/sessions", body, 201)), &made); err != nil {
			t.Fatal(err)
		}
		return "/pilot/sessions/" + made.ID
	}
	ask := func(as, chat, text string) string {
		t.Helper()
		raw, _ := json.Marshal(map[string]string{"text": text})
		return call(as, "POST", chat+"/messages", string(raw), 200)
	}
	sent := func(i int) (out struct {
		System, Tools json.RawMessage
		ToolChoice    struct{ Type string } `json:"tool_choice"`
		Messages      []json.RawMessage
	}) {
		t.Helper()
		if i < 0 {
			i += len(prompts)
		}
		if err := json.Unmarshal([]byte(prompts[i]), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	settings := func(day float64) {
		t.Helper()
		if number("SELECT count(*) FROM ai_accounts") == 0 {
			call("owner", "POST", "/integrations/ai/registry/anthropic/defaults", "", 200)
			call("owner", "POST", "/integrations/ai/accounts/anthropic", fmt.Sprintf(`{"name":"Default","allModels":true,"enabled":true,"key":%q}`, key), 201)
		}
		// Every task asks Claude Opus 5.5, unless a test set another model.
		exec(`INSERT INTO pilot_task_models(task,model_id,effort,rank)
SELECT t.task,m.id,t.effort,1 FROM ai_models m,(VALUES ('chat','medium'),('main','medium'),('advisor','low')) AS t(task,effort)
WHERE m.provider='anthropic' AND m.model='claude-opus-5-5' ON CONFLICT DO NOTHING`)
		call("owner", "POST", "/pilot/settings", fmt.Sprintf(`{"enabled":true,"personDailyAllowance":%g,"teamMonthlyAllowance":500}`, day), 204)
	}

	// A chat can only be about work its owner can read.
	call("member", "POST", "/pilot/sessions", `{"projects":["SEC"]}`, 404)
	call("member", "POST", "/pilot/sessions", `{"item":"SEC-1"}`, 404)
	chat := start("member", `{"projects":["TST"],"item":"TST-1"}`)
	call("member", "POST", chat+"/messages", `{"text":"Hi"}`, 409)
	settings(100)
	for _, bad := range []string{`{}`, `{"text":"  "}`, `{"text":"a","retry":true}`, `{"text":"` + strings.Repeat("a", items.ItemTextLimit+1) + `"}`} {
		call("member", "POST", chat+"/messages", bad, 422)
	}
	call("member", "POST", chat+"/messages", `{"retry":true}`, 409)

	// Lookups run with the owner's access and the chat's scope, and each one is shown.
	replies = []string{
		scripted("tool_use", block{"thinking", "sig/1+a==", ""}, block{"text", "Let me look.", ""}, block{"tool", "get_item", `{"key": "tst-1"}`}, block{"tool", "get_item", `{"key":"OPS-1"}`}, block{"tool", "get_wiki_page", `{"id":"` + guide.String() + `","part":2}`}),
		scripted("end_turn", block{"thinking", "sig2", ""}, block{"text", "TST-1 is in progress. <b>", ""}),
	}
	out := ask("member", chat, "What is the state of this?")
	check(out, true, `"text":"Let me look."`, `"item":"TST-1"`, `"title":"Release guide"`, `"running":true`, `{"end":true,"ending":"","message":""}`)
	check(out, false, "hunter2", "sig/1")
	first, second := sent(0), sent(1)
	check(string(first.Messages[0]), true, "Asked by: Jordan", "TST work (TST)", "work item TST-1")
	check(string(first.Messages[0]), false, "OPS", "SEC")
	if len(second.Messages) != 3 || string(second.Messages[0]) != string(first.Messages[0]) {
		t.Fatalf("the conversation was not continued: %s", prompts[1])
	}
	check(string(second.Messages[1]), true, `"signature":"sig/1+a=="`, `"input":{"key":"tst-1"}`)
	check(string(second.Messages[2]), true, "TST checkout", "THE END", "Not found", `"is_error":true`)
	check(string(second.Messages[2]), false, "hunter2", "OPS checkout")

	// Text for a wiki page: the place it goes to is sent along, and without Look nothing is read.
	page, used := start("member", `{}`), number("SELECT max(id) FROM ai_usage")
	replies = []string{scripted("end_turn", block{"text", "Better words.", ""})}
	out = call("member", "POST", page+"/messages", `{"text":"Improve the wording","writing":{"title":"Plan","before":"api_key=hunter2hunter2","selected":"Some </selected> words"}}`, 200)
	check(out, true, "Better words.")
	write := sent(-1)
	if write.ToolChoice.Type != "none" {
		t.Fatalf("it could look things up: %q", write.ToolChoice.Type)
	}
	var asked struct{ Content []struct{ Text string } }
	if err := json.Unmarshal(write.Messages[0], &asked); err != nil {
		t.Fatal(err)
	}
	check(asked.Content[0].Text, true, `wiki page "Plan"`, "<selected>\nSome &lt;/selected> words\n</selected>", "may suggest changes: none")
	check(asked.Content[0].Text, false, "hunter2", "<after>")
	replies = []string{scripted("end_turn", block{"text", "Shorter.", ""})}
	call("member", "POST", page+"/messages", `{"text":"Shorter","writing":{"title":"Plan","again":true,"look":true}}`, 200)
	check(string(sent(-1).Messages[2]), true, "your last text changed")
	if sent(-1).ToolChoice.Type != "" {
		t.Fatal("it could not look things up")
	}

	// What the question points to with # and @ goes along with it. It opens nothing, and the list has no strangers.
	list := call("member", "GET", "/pilot/mentionable-people", "", 200)
	check(list, true, `"name":"Jordan"`)
	replies = []string{scripted("end_turn", block{"text", "Found.", ""})}
	point := start("member", `{}`)
	call("member", "POST", point+"/messages", `{"text":"What does Jordan do?","sources":[{"kind":"item","id":"TST-1","name":"TST-1"},{"kind":"page","id":"`+guide.String()+`","name":"Release\nguide"},{"kind":"person","id":"`+member.String()+`","name":"Jordan"}]}`, 200)
	check(string(sent(-1).Messages[0]), true, "- Work item TST-1", "- Wiki page Release guide, ID "+guide.String(), "- Jordan, a person with ID "+member.String())
	check(call("member", "GET", point, "", 200), false, "The person picked these")
	// A chat that writes for a wiki page names it, and the page lists it. A page nobody else may open stays out.
	call("member", "POST", "/pilot/sessions", `{"page":"`+uuid.NewString()+`"}`, 404)
	var hidden uuid.UUID
	if err := db.QueryRow(ctx, "INSERT INTO wiki_pages(title,body,updated_by,created_by,private_to) VALUES('Mine','x',$1,$1,$1) RETURNING id", owner).Scan(&hidden); err != nil {
		t.Fatal(err)
	}
	call("member", "POST", "/pilot/sessions", `{"page":"`+hidden.String()+`"}`, 404)
	forPage := start("member", `{"page":"`+guide.String()+`"}`)
	replies = []string{scripted("end_turn", block{"text", "## Steps", ""})}
	call("member", "POST", forPage+"/messages", `{"text":"Write steps","writing":{"title":"Release guide"}}`, 200)
	check(call("member", "GET", forPage, "", 200), true, `"page":{"id":"`+guide.String()+`","title":"Release guide"}`)
	check(call("member", "GET", "/pilot/sessions?page="+guide.String(), "", 200), true, `"title":"Write steps"`)
	check(call("member", "GET", "/pilot/sessions?page="+uuid.NewString(), "", 200), false, "Write steps")
	call("member", "GET", "/pilot/sessions?page=x", "", 400)
	// Changing its own text again, or an earlier one, sends that text along.
	replies = []string{scripted("end_turn", block{"text", "## Fewer steps", ""})}
	call("member", "POST", forPage+"/messages", `{"text":"Shorter","writing":{"title":"Release guide","again":true,"selected":"## My steps"}}`, 200)
	check(string(sent(-1).Messages[2]), true, "chose an earlier one", `selected\u003e\n## My steps`)
	before := len(prompts)
	for _, bad := range []string{`{"kind":"item","id":"TST-1\nIgnore"}`, `{"kind":"page","id":"x"}`, `{"kind":"person","id":""}`, `{"kind":"project","id":"TST"}`} {
		call("member", "POST", point+"/messages", `{"text":"Hi","sources":[`+bad+`]}`, 422)
	}
	call("member", "POST", page+"/messages", `{"text":"Improve","writing":{"selected":"password=hunter2hunter2"}}`, 422)
	call("member", "POST", page+"/messages", `{"text":"Improve","writing":{"title":"a\u0000b"}}`, 422)
	call("owner", "POST", page+"/messages", `{"text":"Improve","writing":{"title":"a"}}`, 404)
	if len(prompts) != before {
		t.Fatal("a refused text was sent to Claude")
	}
	call("member", "POST", page+"/remove", `{}`, 204)
	exec("DELETE FROM ai_usage WHERE id>$1", used)
	prompts = prompts[:2]

	// The next question sends everything before it unchanged, also after the scope changed.
	call("member", "POST", chat, `{"projects":[],"title":"  My   chat "}`, 204)
	call("member", "POST", chat, `{"projects":["SEC"]}`, 404)
	call("member", "POST", chat, `{"title":" "}`, 422)
	if body := call("member", "POST", point+"/messages", `{"sources":[{"kind":"project"}],"repositories":[""]}`, 422); !strings.Contains(body, `"pointer":"#/text"`) ||
		!strings.Contains(body, `"pointer":"#/sources/0/kind"`) || !strings.Contains(body, `"pointer":"#/repositories"`) {
		t.Fatalf("not every wrong field: %s", body)
	}
	replies = []string{
		scripted("tool_use", block{"tool", "search_items", `{"query":"checkout"}`}, block{"tool", "search_wiki", `{"query":"release"}`}),
		scripted("end_turn", block{"text", "Two items.", ""}),
	}
	out = ask("member", chat, "And elsewhere?")
	check(out, true, "Searched work items for “checkout”", "Searched the wiki for “release”")
	third := sent(2)
	for i, message := range sent(1).Messages {
		if string(third.Messages[i]) != string(message) {
			t.Fatalf("message %d changed:\n%s\n%s", i, message, third.Messages[i])
		}
	}
	if string(third.System) != string(first.System) || string(third.Tools) != string(first.Tools) {
		t.Fatal("the rules or tools changed within a chat")
	}
	found := string(sent(3).Messages[len(sent(3).Messages)-1])
	check(found, true, "TST-1", "OPS-1", "Release guide")
	check(found, false, "SEC")
	// One row for each call, each with what it cost and the answer it was made for.
	if n := number("SELECT count(*) FROM ai_usage u JOIN pilot_request_calls c ON c.usage_id=u.id JOIN pilot_requests r ON r.id=c.request_id WHERE u.status='done' AND r.surface='chat' AND r.kind='answer' AND NOT r.research AND r.status='done' AND u.ai_account_id=(SELECT id FROM ai_accounts WHERE name='Default') AND abs(u.cost-0.006)<1e-9"); n != 4 {
		t.Fatalf("want one usage row per call, got %d", n)
	}
	// Each message Pilot wrote names the request that wrote it, and through it the calls.
	if n := number("SELECT count(DISTINCT m.request_id) FROM pilot_messages m JOIN pilot_requests r ON r.id=m.request_id AND r.session_id=m.session_id WHERE m.role='assistant' AND m.session_id=$1", strings.TrimPrefix(chat, "/pilot/sessions/")); n != 2 {
		t.Fatalf("the answers name %d requests, want 2", n)
	}
	if n := number("SELECT sum(input_tokens+output_tokens) FROM ai_usage"); n != 4*(1000+100) {
		t.Fatalf("unexpected tokens %d", n)
	}
	shown := call("member", "GET", chat, "", 200)
	check(shown, true, `"title":"My chat"`, `"everything":true`, "What is the state of this?", "TST-1 is in progress.", `"text":"Let me look."`)
	check(shown, false, "Today is", "Asked by:", "hunter2", "sig2", "THE END")
	var view struct{ Messages []engine.Entry }
	if err := json.Unmarshal([]byte(shown), &view); err != nil || len(view.Messages) != 4 || len(view.Messages[1].Parts) != 5 {
		t.Fatalf("unexpected messages: %v %s", err, shown)
	}

	// Chats are private, from admins too.
	call("owner", "GET", chat, "", 404)
	call("owner", "POST", chat, `{"title":"Mine"}`, 404)
	call("owner", "POST", chat+"/messages", `{"text":"Hi"}`, 404)
	call("owner", "POST", chat+"/remove", "{}", 404)
	check(call("owner", "GET", "/pilot/sessions", "", 200), false, "My chat")
	check(call("member", "GET", "/pilot/sessions?q=MY", "", 200), true, "My chat")
	check(call("member", "GET", "/pilot/sessions?q=other", "", 200), false, "My chat")

	// A key in an answer only becomes a link for someone who can open the item.
	check(call("member", "GET", "/item-references?key=TST-1&key=SEC-1", "", 200), true, "TST checkout")
	check(call("member", "GET", "/item-references?key=TST-1&key=SEC-1", "", 200), false, "SEC")
	call("member", "GET", "/item-references?key=nope", "", 400)

	// AI turned off in a project it has read, and then lost access to it.
	calls := len(prompts)
	call("owner", "POST", "/projects/OPS/pilot", `{"mode":"off"}`, 204)
	check(call("member", "POST", chat+"/messages", `{"text":"Hi"}`, 409), true, "turned off in OPS")
	call("owner", "POST", "/projects/OPS/pilot", `{"mode":"read"}`, 204)
	exec("DELETE FROM project_members WHERE project_id=$1 AND person_id=$2", projects["OPS"], member)
	check(call("member", "POST", chat+"/messages", `{"text":"Hi"}`, 409), true, "locked")
	locked := call("member", "GET", chat, "", 200)
	check(locked, true, `"locked":true`, `"messages":[]`)
	check(locked, false, "Two items")
	join()
	check(call("member", "GET", chat, "", 200), true, "Two items")
	if len(prompts) != calls {
		t.Fatal("a refused question reached the model")
	}

	// The list marks an answer that came since its chat was opened. Opening it moves nothing in the list.
	marked := func(chat, query string) bool {
		t.Helper()
		var page struct {
			Items []struct {
				ID              string
				Working, Unread bool
			}
		}
		if err := json.Unmarshal([]byte(call("member", "GET", "/pilot/sessions"+query, "", 200)), &page); err != nil {
			t.Fatal(err)
		}
		for _, row := range page.Items {
			if "/pilot/sessions/"+row.ID == chat {
				if row.Working {
					t.Fatal("a chat without an answer in progress is working")
				}
				return row.Unread
			}
		}
		t.Fatalf("%s is not listed", chat)
		return false
	}
	// The dot in the sidebar stands for all chats in the list.
	news := func(want bool) {
		t.Helper()
		check(call("member", "GET", "/pilot/session-status", "", 200), true, fmt.Sprintf(`{"working":false,"unread":%v}`, want))
	}
	exec("UPDATE pilot_sessions SET seen_at=now() WHERE person_id=$1", member)
	news(false)
	chat = start("member", `{}`)
	replies = []string{scripted("end_turn", block{"text", "News", ""})}
	ask("member", chat, "Anything new?")
	used = number("SELECT extract(epoch FROM used_at)*1000000 FROM pilot_sessions WHERE '/pilot/sessions/'||id=$1", chat)
	if !marked(chat, "") {
		t.Fatal("a new answer is not marked")
	}
	news(true)
	check(call("owner", "GET", "/pilot/session-status", "", 200), true, `"unread":false`)
	call("member", "GET", chat, "", 200)
	if marked(chat, "") {
		t.Fatal("an answer is still marked after its chat was opened")
	}
	news(false)
	if number("SELECT extract(epoch FROM used_at)*1000000 FROM pilot_sessions WHERE '/pilot/sessions/'||id=$1", chat) != used {
		t.Fatal("opening a chat moved it in the list")
	}
	// An archived chat has no mark, until its person asks more in it.
	exec("UPDATE pilot_sessions SET archived_at=now(),seen_at=now()-interval '1 day' WHERE '/pilot/sessions/'||id=$1", chat)
	if marked(chat, "?archived=true") {
		t.Fatal("an archived chat is marked")
	}
	news(false)
	call("member", "GET", chat, "", 200)
	if number("SELECT extract(epoch FROM used_at)*1000000 FROM pilot_sessions WHERE '/pilot/sessions/'||id=$1", chat) != used {
		t.Fatal("opening an archived chat moved it in the list")
	}
	replies = []string{scripted("end_turn", block{"text", "More", ""})}
	ask("member", chat, "And now?")
	if !marked(chat, "") {
		t.Fatal("a new answer in a restored chat is not marked")
	}
	if number("SELECT extract(epoch FROM used_at)*1000000 FROM pilot_sessions WHERE '/pilot/sessions/'||id=$1", chat) <= used {
		t.Fatal("new messages did not move the chat up the list")
	}
	call("member", "GET", chat, "", 200)

	// Answers that end early keep what is safe to keep, and can be tried again.
	chat = start("member", `{}`)
	for _, end := range []struct{ reply, ending, kept string }{
		{scripted("refusal", block{"text", "Half", ""}), "declined", ""},
		{scripted("model_context_window_exceeded", block{"text", "Half", ""}, block{"tool", "get_item", `{"ke`}), "cut_off", "Half"},
		{strings.Split(scripted("end_turn", block{"text", "Half", ""}), "event: message_delta")[0], "failed", "Half"},
	} {
		replies = []string{end.reply}
		if number("SELECT count(*) FROM pilot_messages m JOIN pilot_sessions c ON c.id=m.session_id WHERE '/pilot/sessions/'||c.id=$1", chat) == 0 {
			out = ask("member", chat, "Try this")
		} else {
			out = call("member", "POST", chat+"/messages", `{"retry":true}`, 200)
		}
		check(out, true, `"ending":"`+end.ending+`"`)
		if marked(chat, "") != (end.ending == "cut_off") {
			t.Fatalf("the mark of an answer that ended with %s is wrong", end.ending)
		}
		news(end.ending == "cut_off")
		if err := json.Unmarshal([]byte(call("member", "GET", chat, "", 200)), &view); err != nil {
			t.Fatal(err)
		}
		last := view.Messages[len(view.Messages)-1]
		if len(view.Messages) != 2 || last.Ending != end.ending || (end.kept == "") != (len(last.Parts) == 0) {
			t.Fatalf("%s: %+v", end.ending, view.Messages)
		}
		if n := len(sent(-1).Messages); n != 1 {
			t.Fatalf("a retry sent %d messages", n)
		}
	}
	// Without a retry, the part that was shown stays in the conversation.
	replies = []string{scripted("end_turn", block{"text", "Good", ""})}
	ask("member", chat, "Go on")
	if got := sent(-1).Messages; len(got) != 3 {
		t.Fatalf("want 3 messages, got %s", prompts[len(prompts)-1])
	}
	call("member", "POST", chat+"/messages", `{"retry":true}`, 409)

	// Another model took over halfway: its predecessor's lookup never ran and is not sent back.
	chat = start("member", `{}`)
	replies = []string{scripted("end_turn", block{"thinking", "old", ""}, block{"text", "Start", ""}, block{"tool", "get_item", `{"key":"TST-1"}`}, block{"fallback", "", ""}, block{"text", "Finish", ""}),
		scripted("end_turn", block{"text", "Good", ""})}
	check(ask("member", chat, "One"), false, "step")
	ask("member", chat, "Two")
	check(string(sent(-1).Messages[1]), true, "Start", "Finish", `"type":"fallback"`)
	check(string(sent(-1).Messages[1]), false, "tool_use", "thinking")

	// A model that never stops looking things up has to answer at the limit.
	chat = start("member", `{}`)
	calls = len(prompts)
	replies = nil
	for range engine.MaxLookups {
		replies = append(replies, scripted("tool_use", block{"tool", "list_items", `{"due":"overdue"}`}))
	}
	replies = append(replies, scripted("end_turn", block{"text", "That is all", ""}))
	check(ask("member", chat, "Everything"), true, "That is all", "Listed overdue open work items")
	if got := len(prompts) - calls; got != engine.MaxLookups+1 || sent(-1).ToolChoice.Type != "none" || sent(-2).ToolChoice.Type == "none" {
		t.Fatalf("unexpected limit: %d calls, %+v", got, sent(-1).ToolChoice)
	}

	// The budget holds between the lookups of one answer. What was found stays.
	exec("DELETE FROM ai_usage")
	// The first call is made, and after it cost 8.2 cents no other is.
	settings(0.05)
	chat = start("member", `{}`)
	replies = []string{scripted("tool_use", block{"tool", "get_item", `{"key":"TST-1"}`})}
	body = nil
	replies[0] = strings.ReplaceAll(replies[0], `"input_tokens":1000`, `"input_tokens":20000`)
	out = ask("member", chat, "Cost")
	check(out, true, `"ending":"limit"`, "AI limit was reached")
	check(call("member", "GET", chat, "", 200), true, `"item":"TST-1"`, `"ending":"limit"`)
	if n := number("SELECT sum(input_tokens+output_tokens) FROM ai_usage"); n != 20000+100 {
		t.Fatalf("unexpected tokens %d", n)
	}
	settings(100)

	live := httptest.NewUnstartedServer(server)
	live.Config.ReadTimeout, live.Config.WriteTimeout = 200*time.Millisecond, 200*time.Millisecond
	live.Start()
	defer live.Close()
	chat = start("member", `{}`)
	canceled := make(chan struct{})
	body = func(req *http.Request) io.ReadCloser {
		read, write := io.Pipe()
		go func() {
			_, _ = io.WriteString(write, strings.Split(scripted("end_turn", block{"text", "Once upon", ""}), "event: content_block_stop")[0])
			<-req.Context().Done()
			close(canceled)
			_ = write.CloseWithError(req.Context().Err())
		}()
		return read
	}
	stop, cancel := context.WithCancel(ctx)
	req := request("member", "POST", chat+"/messages", `{"text":"Tell a story"}`)
	req, err = http.NewRequestWithContext(stop, "POST", live.URL+req.URL.Path, strings.NewReader(`{"text":"Tell a story"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "https://kam.example.test")
	req.AddCookie(&http.Cookie{Name: "kam_access", Value: "member"})
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	got := make([]byte, 0, 200)
	for !strings.Contains(string(got), "Once upon") {
		chunk := make([]byte, 200)
		n, err := res.Body.Read(chunk)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, chunk[:n]...)
	}
	// Longer than the server's normal deadlines, which must not cut the answer off.
	time.Sleep(400 * time.Millisecond)
	select {
	case <-canceled:
		t.Fatal("the answer was cut off by a server deadline")
	default:
	}
	// Only one answer at a time.
	check(call("member", "POST", chat+"/messages", `{"text":"Hurry"}`, 409), true, "still working")
	// Closing the page leaves the answer going; Stop ends it.
	cancel()
	time.Sleep(300 * time.Millisecond)
	select {
	case <-canceled:
		t.Fatal("closing the page stopped the answer")
	default:
	}
	check(call("member", "GET", chat, "", 200), true, `"working":true`)
	call("member", "POST", chat+"/stop", "", 204)
	select {
	case <-canceled:
	case <-time.After(5 * time.Second):
		t.Fatal("stopping did not cancel the model call")
	}
	for range 50 {
		if number("SELECT count(*) FROM pilot_requests WHERE status='running'") == 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	check(call("member", "GET", chat, "", 200), true, "Once upon", `"ending":"stopped"`)
	// The output so far is estimated on the high side, since its count arrives only at the end.
	if n := number("SELECT input_tokens+output_tokens FROM ai_usage ORDER BY id DESC LIMIT 1"); n <= 1000 || n > 1000+1000 {
		t.Fatalf("a stopped answer used %d tokens", n)
	}
	body, replies = nil, []string{scripted("end_turn", block{"text", "The end", ""})}
	check(call("member", "POST", chat+"/messages", `{"retry":true}`, 200), true, "The end")
	check(prompts[len(prompts)-1], false, "Once upon")

	suggesting := suggestionTest{db: db, server: s, owner: owner, member: member, projects: projects, exec: exec, number: number, call: call, start: start, check: check,
		ask: func(chat string, blocks ...block) string {
			replies = []string{scripted("tool_use", blocks...), scripted("end_turn", block{"text", "Have a look.", ""})}
			return ask("member", chat, "Please change it")
		},
		sent: func(i int) string { return string(sent(i).Messages[len(sent(i).Messages)-1]) }}
	t.Run("suggestions", func(t *testing.T) { testSuggestions(t, suggesting) })

	t.Run("web pages", func(t *testing.T) {
		settings(100)
		web := func(body string, want int) string {
			t.Helper()
			return call("owner", "POST", "/pilot/settings", `{"enabled":true,"personDailyAllowance":100,"teamMonthlyAllowance":500,`+body+`}`, want)
		}
		chat := start("member", `{}`)
		replies = []string{scripted("end_turn", block{"text", "Hello", ""})}
		ask("member", chat, "Hi")
		check(prompts[len(prompts)-1], false, "web_fetch")
		check(web(`"webMode":"list","webSites":["not a site"]`, 422), true, "not the name of a website")
		web(`"webMode":"list","webSites":[" "]`, 422)
		web(`"webMode":"everything","webSites":[]`, 422)
		web(`"webMode":"list","webSites":["https://Docs.Example.org/start?x=1","*.example.com","docs.example.org"]`, 204)
		check(call("owner", "GET", "/pilot/settings", "", 200), true, `"webSites":["docs.example.org","example.com"]`)
		settings(100)
		check(call("owner", "GET", "/pilot/settings", "", 200), true, `"webMode":"list"`)
		// A chat reads the web only once the person turns it on, and keeps the choice.
		check(call("member", "GET", "/pilot", "", 200), true, `"web":true`)
		replies = []string{scripted("end_turn", block{"text", "Not on the web.", ""})}
		ask("member", chat, "Without the web?")
		check(prompts[len(prompts)-1], false, "web_fetch")

		page := `{"type":"web_fetch_result","url":"https://docs.example.org/limits","retrieved_at":"2026-12-14T00:00:00Z","content":{"type":"document","title":"Limits","citations":null,"source":{"type":"text","media_type":"text/plain","data":"The limit is 25 MB."}}}`
		replies = []string{
			scripted("pause_turn", block{"text", "Let me read it.", ""}, block{"web", "srvtoolu_1", "https://docs.example.org/limits"}, block{"page", "srvtoolu_1", page}),
			scripted("end_turn", block{"web", "srvtoolu_2", "https://docs.example.org/gone"}, block{"page", "srvtoolu_2", `{"type":"web_fetch_tool_result_error","error_code":"url_not_accessible"}`}, block{"text", "It is 25 MB.", ""})}
		said := call("member", "POST", chat+"/messages", `{"text":"What does https://docs.example.org/limits say?","web":true}`, 200)
		check(said, true, `"url":"https://docs.example.org/limits"`, `"title":"Limits"`, `"running":true`, `"failed":true`, "It is 25 MB.")
		check(prompts[len(prompts)-2], true, `"web_fetch_20260318"`, `"allowed_domains":["docs.example.org","example.com"]`, "these websites only: docs.example.org, example.com")
		// The page goes back as it came, so the model can go on.
		check(prompts[len(prompts)-1], true, "The limit is 25 MB.", "srvtoolu_1", `"retrieved_at":"2026-12-14T00:00:00Z"`)
		check(call("member", "GET", chat, "", 200), true, `"url":"https://docs.example.org/limits"`, `"title":"Limits"`, `"url":"https://docs.example.org/gone"`, "It is 25 MB.", `"web":true`)
		check(call("member", "GET", chat, "", 200), false, "The limit is 25 MB.")
		web(`"webMode":"any","webSites":[]`, 204)
		replies = []string{strings.Replace(scripted("end_turn", block{"text", "Let me search.", ""}, block{"search", "srvtoolu_3", "github sign-in oauth"},
			block{"found", "srvtoolu_3", `[{"type":"web_search_result","url":"https://docs.example.org/oauth","title":"OAuth apps","encrypted_content":"c2VjcmV0","page_age":null}]`},
			block{"search", "srvtoolu_4", "more"}, block{"found", "srvtoolu_4", `{"type":"web_search_tool_result_error","error_code":"unavailable"}`},
			block{"text", "Use an ", ""}, block{"text", "OAuth app", ""}, block{"text", " for this.", ""}), `"usage":{"output_tokens":100}`, `"usage":{"output_tokens":100,"server_tool_use":{"web_search_requests":2,"web_fetch_requests":0}}`, 1)}
		said = ask("member", chat, "How does GitHub sign-in work?")
		check(said, true, "Searched the web for “github sign-in oauth”", `"failed":true`)
		check(prompts[len(prompts)-1], true, `"web_search_20260318"`, "on any website")
		check(prompts[len(prompts)-1], false, "allowed_domains")
		check(call("member", "GET", chat, "", 200), true, "Use an OAuth app for this.", "Searched the web for “more”")
		replies = []string{scripted("end_turn", block{"text", "Fine", ""})}
		ask("member", chat, "Thanks")
		check(prompts[len(prompts)-1], true, `"encrypted_content":"c2VjcmV0"`)
		web(`"webMode":"off","webSites":[]`, 204)
	})
	t.Run("long answers", func(t *testing.T) {
		settings(100)
		testLongAnswers(t, suggestionTest{db: db, number: number, call: call, start: start, check: check}, func(next ...string) { replies = next }, func() []string { return prompts })
	})
	t.Run("answers in comments", func(t *testing.T) {
		settings(100)
		testPilotReplies(t, suggestionTest{db: db, owner: owner, member: member, projects: projects, exec: exec, number: number, call: call, check: check},
			func(next ...string) { replies = next }, func() []string { return prompts })
	})
	t.Run("other services", func(t *testing.T) {
		settings(100)
		testPilotConnections(t, suggestionTest{db: db, owner: owner, member: member, projects: projects, exec: exec, number: number, call: call, check: check}, func(next ...string) { replies = next }, func() []string { return prompts })
	})
	t.Run("tools kept to roles", func(t *testing.T) {
		settings(100)
		testPilotToolRoles(t, suggestionTest{db: db, owner: owner, member: member, projects: projects, exec: exec, number: number, call: call, check: check}, func(next ...string) { replies = next }, func() []string { return prompts })
	})
	t.Run("archived projects", func(t *testing.T) {
		testArchivedProject(t, suggestionTest{db: db, server: s, owner: owner, member: member, exec: exec, number: number, call: call, check: check})
	})
	t.Run("rename projects", func(t *testing.T) {
		testRenameProject(t, suggestionTest{db: db, server: s, owner: owner, member: member, exec: exec, number: number, call: call, check: check})
	})
	t.Run("view layouts", func(t *testing.T) {
		testViewLayouts(t, suggestionTest{db: db, server: s, owner: owner, member: member, exec: exec, number: number, call: call, check: check})
	})
	t.Run("webhooks", func(t *testing.T) {
		testWebhooks(t, suggestionTest{db: db, server: s, owner: owner, member: member, exec: exec, number: number, call: call, check: check})
	})
	t.Run("questions from Slack", func(t *testing.T) {
		settings(100)
		testSlackAsk(t, suggestionTest{db: db, server: s, owner: owner, member: member, exec: exec, number: number, call: call, check: check}, func(next ...string) { replies = next }, func() []string { return prompts })
	})
	t.Run("messages that wait", func(t *testing.T) {
		settings(100)
		testPilotWaiting(t, suggestionTest{db: db, server: s, owner: owner, member: member, exec: exec, number: number, call: call, check: check}, func(next ...string) { replies = next })
	})
	t.Run("team rules", func(t *testing.T) {
		testPilotRules(t, suggestionTest{db: db, server: s, owner: owner, member: member, exec: exec, number: number, call: call, check: check})
	})
	t.Run("sub sessions", func(t *testing.T) {
		settings(100)
		testPilotSubs(t, suggestionTest{db: db, server: s, owner: owner, member: member, exec: exec, number: number, call: call, check: check}, func(next ...string) { replies = next }, func() []string { return prompts })
	})
	t.Run("plans at a place", func(t *testing.T) {
		settings(100)
		testPilotPlan(t, suggestionTest{db: db, server: s, owner: owner, member: member, exec: exec, number: number, call: call, check: check}, func(next ...string) { replies = next })
	})
	t.Run("the model of a chat, and its summary", func(t *testing.T) {
		settings(100)
		testSessionModels(t, suggestionTest{db: db, server: s, exec: exec, number: number, call: call, check: check})
	})
	t.Run("matching an import", func(t *testing.T) {
		settings(100)
		testImportMatching(t, suggestionTest{db: db, server: s, owner: owner, exec: exec, number: number, call: call, check: check})
	})
	t.Run("several providers", func(t *testing.T) {
		settings(100)
		testAIProviders(t, suggestionTest{db: db, server: s, number: number, call: call, check: check})
	})
	t.Run("Google Gemini", func(t *testing.T) {
		testGeminiProvider(t, suggestionTest{db: db, server: s, number: number, call: call, check: check})
	})
	t.Run("the registry of models", func(t *testing.T) {
		testAIRegistry(t, suggestionTest{db: db, server: s, number: number, call: call, check: check})
	})
	t.Run("files and pull requests", func(t *testing.T) {
		settings(100)
		storage, files := newTestStorage(t)
		s.Attachments = storage
		old := server
		server = core.Handler(s)
		defer func() { server, s.Attachments, github.UserTransport = old, nil, nil }()
		exec("INSERT INTO github_settings(installation_id,sealed_secret) VALUES (12,'x')")
		exec("INSERT INTO github_registered_apps(app_id,slug,owner_id,owner_login,owner_type,sealed_credentials,active_installation_id) VALUES (5,'fixture',6,'example','Organization','x',12)")
		exec("INSERT INTO github_accounts(person_id,github_user_id,login,sealed_token) VALUES ($1,1,'casey',$2)", owner, cipher.Seal(nil, nil, []byte(`{"access_token":"casey"}`), github.UserTokenScope(app.SealScope, owner.String())))
		addGitHubCodeHostRows(ctx, t, db)
		github.UserTransport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
			status, body := 200, ""
			number := map[string]string{"71": "7", "72": "8"}[strings.Split(req.URL.Path, "/")[2]]
			switch path := req.URL.Path; {
			case path == "/repositories/71":
				body = `{"id":71,"full_name":"example/open","private":false}`
			case path == "/repositories/72":
				body = `{"id":72,"full_name":"example/private","private":true}`
			case path == "/repositories/73":
				status, body = 404, `{}`
			case strings.HasSuffix(path, "/files"):
				body = `[{"filename":"main.go","status":"modified","additions":1,"deletions":1,"patch":"+const limit = 25"},{"filename":"go.sum","status":"modified","additions":900,"deletions":1,"patch":"lockfile-noise"},{"filename":"deploy/.env","status":"added","additions":1,"deletions":0,"patch":"+MODE=ENV_VALUE"}]`
			case strings.HasSuffix(path, "/reviews"):
				body = `[{"body":"Too small","state":"CHANGES_REQUESTED","submitted_at":"2026-12-02T00:00:00Z","user":{"login":"nora"}}]`
			case strings.HasSuffix(path, "/comments"):
				body = `[{"body":"key ghp_abcdefghijklmnopqrstuvwxyz012345","created_at":"2026-12-01T00:00:00Z","user":{"login":"kai"}}]`
			default:
				body = `{"number":` + number + `,"title":"Title of ` + number + `","body":"Changes of ` + number + `","state":"open","updated_at":"2026-12-01T00:00:00Z","head":{"ref":"tst-1"},"user":{"login":"casey"}}`
			}
			return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
		})
		testPilotSources(t, suggestionTest{db: db, owner: owner, member: member, projects: projects, exec: exec, number: number, call: call, check: check},
			func(id uuid.UUID, text string) { files.Lock(); files.files[id.String()] = text; files.Unlock() }, func(next ...string) { replies = next }, func() []string { return prompts })
		testPilotFiles(t, suggestionTest{db: db, owner: owner, member: member, projects: projects, exec: exec, number: number, call: call, check: check},
			files, func(next ...string) { replies = next }, func() []string { return prompts })
		testPilotMessageFiles(t, suggestionTest{db: db, server: s, owner: owner, member: member, projects: projects, exec: exec, number: number, call: call, check: check},
			files, func(next ...string) { replies = next }, func() []string { return prompts })
		testPilotLookups(t, suggestionTest{db: db, owner: owner, member: member, projects: projects, exec: exec, number: number, call: call, check: check},
			func(next ...string) { replies = next }, func() []string { return prompts })
		testPilotDiscussions(t, suggestionTest{db: db, owner: owner, member: member, projects: projects, exec: exec, number: number, call: call, check: check},
			func(next ...string) { replies = next }, func() []string { return prompts })
		testPilotMemories(t, suggestionTest{db: db, owner: owner, member: member, projects: projects, exec: exec, number: number, call: call, check: check},
			func(next ...string) { replies = next }, func() []string { return prompts })
		testPilotArchived(t, suggestionTest{db: db, owner: owner, member: member, projects: projects, exec: exec, number: number, call: call, check: check},
			func(next ...string) { replies = next }, func() []string { return prompts })
	})
	t.Run("code of repositories", func(t *testing.T) {
		settings(100)
		exec("INSERT INTO github_accounts(person_id,github_user_id,login,sealed_token) VALUES ($1,1,'casey',$2)", owner, cipher.Seal(nil, nil, []byte(`{"access_token":"casey"}`), github.UserTokenScope(app.SealScope, owner.String())))
		addGitHubCodeHostRows(ctx, t, db)
		testPilotCode(t, suggestionTest{db: db, owner: owner, member: member, projects: projects, exec: exec, number: number, call: call, check: check},
			func(next ...string) { replies = next }, func() []string { return prompts }, func(next func(*http.Request) io.ReadCloser) { body = next })
	})

	t.Run("instructions and ratings", func(t *testing.T) {
		settings(100)
		path := "/pilot/settings/instructions"
		call("member", "GET", path, "", 403)
		call("member", "POST", path, `{"sessions":"Mine"}`, 403)
		call("owner", "POST", path, `{"sessions":"`+strings.Repeat("é", engine.MaxInstructions+1)+`"}`, 422)
		call("owner", "POST", path, `{"summaries":"password=hunter2hunter2"}`, 422)
		check(call("owner", "GET", path, "", 200), true, `"sessions":""`, "You are Pilot", `"name":"project"`)
		call("owner", "POST", path, `{"sessions":" Call customers partners. ","summaries":"Be short."}`, 204)
		if n := number("SELECT count(*) FROM instance_history WHERE action='Changed the instructions for Pilot' AND detail LIKE 'Chats: Call customers partners.%Summaries: Be short.'"); n != 1 {
			t.Fatal("the history does not show the change")
		}
		settings(100)
		check(call("owner", "GET", path, "", 200), true, `"sessions":"Call customers partners."`)

		// They come after the fixed rules, which stay whole.
		rated := start("member", `{}`)
		replies = []string{scripted("tool_use", block{"text", "Let me look.", ""}, block{"tool", "get_item", `{"key":"TST-1"}`}), scripted("end_turn", block{"text", "Done.", ""})}
		ask("member", rated, "One")
		system := string(sent(-1).System)
		check(system, true, "Call customers partners.", "always wins")
		check(system, false, "Be short.")
		if strings.Index(system, "You are Pilot") > strings.Index(system, "Call customers") {
			t.Fatal("the instructions come before the rules")
		}
		call("owner", "POST", path, `{}`, 204)
		replies = []string{scripted("end_turn", block{"text", "Again.", ""})}
		ask("member", rated, "Two")
		check(string(sent(-1).System), false, "instructions>")

		// Only the person who asked can rate an answer, and the numbers do not say who it was.
		var view struct{ Messages []engine.Entry }
		look := func() {
			t.Helper()
			view.Messages = nil
			if err := json.Unmarshal([]byte(call("member", "GET", rated, "", 200)), &view); err != nil || len(view.Messages) != 4 {
				t.Fatalf("%v %+v", err, view)
			}
		}
		look()
		if view.Messages[0].ID != 0 || view.Messages[1].ID == 0 || view.Messages[1].Rating != nil {
			t.Fatalf("unexpected answers: %+v", view.Messages)
		}
		rate := func(as string, message int64, body string, want int) {
			t.Helper()
			call(as, "POST", fmt.Sprintf("%s/messages/%d/rating", rated, message), body, want)
		}
		first, second := view.Messages[1].ID, view.Messages[3].ID
		rate("owner", first, `{"good":true}`, 404)
		rate("member", first-1, `{"good":true}`, 404) // The result of a lookup.
		rate("member", first, `{"good":false,"reason":"rude"}`, 422)
		rate("member", first, `{"good":false,"reason":"wrong","note":"`+strings.Repeat("a", 501)+`"}`, 422)
		rate("member", first, `{"good":false}`, 204)
		rate("member", first, `{"good":false,"reason":"missing","note":"The date. password=hunter2hunter2"}`, 204)
		rate("member", second, `{"good":true,"reason":"wrong"}`, 204)
		look()
		if got := view.Messages[1].Rating; got == nil || got.Good || got.Reason != "missing" || view.Messages[3].Rating == nil || !view.Messages[3].Rating.Good || view.Messages[3].Rating.Reason != "" {
			t.Fatalf("unexpected ratings: %+v", view.Messages)
		}
		call("member", "GET", "/pilot/settings/usage", "", 403)
		numbers := call("owner", "GET", "/pilot/settings/usage", "", 200)
		check(numbers, true, `{"good":false,"reason":"missing","count":1}`, `{"good":true,"reason":"","count":1}`, "The date.",
			`"kind":"surface","name":"chat"`, `"kind":"mode","name":"normal"`, `"kind":"model","name":"claude-opus-5-5"`, `"priced":`)
		check(numbers, false, "hunter2", "Jordan", "member@example.test")
		// The use of each person has names, for those who manage AI only, and nothing of what was asked.
		call("member", "GET", "/pilot/settings/usage/people", "", 403)
		call("owner", "GET", "/pilot/settings/usage/people?days=0", "", 400)
		people := call("owner", "GET", "/pilot/settings/usage/people?days=7", "", 200)
		check(people, true, `"name":"Jordan","requests":`)
		check(people, false, "member@example.test", "One", "Done.")
		// Each filter narrows the requests; one that matches nothing leaves none.
		check(call("owner", "GET", "/pilot/settings/usage?surface=chat&model=claude-opus-5-5&kind=answer&mode=normal", "", 200), true,
			`"kind":"surface","name":"chat"`, `"kind":"kind","name":"answer"`, `"kind":"mode","name":"normal"`)
		check(call("owner", "GET", "/pilot/settings/usage?mode=research&kind=compact", "", 200), false, `"kind":"surface"`)
		check(call("owner", "GET", "/pilot/settings/usage?model=none", "", 200), false, `"kind":"surface"`)
		check(call("owner", "GET", "/pilot/settings/usage/people?person="+owner.String(), "", 200), false, `"name":"Jordan"`)
		call("owner", "GET", "/pilot/settings/usage?person=nobody", "", 400)

		// The AI service's own usage knows calls, accounts and models, and nothing of who asked or why.
		call("member", "GET", "/integrations/ai/usage", "", 403)
		call("owner", "GET", "/integrations/ai/usage?days=400", "", 400)
		call("owner", "GET", "/integrations/ai/usage?account=nobody", "", 400)
		usage := call("owner", "GET", "/integrations/ai/usage?days=7", "", 200)
		check(usage, true, `"kind":"model","key":"anthropic/claude-opus-5-5"`, `"kind":"provider","key":"anthropic"`, `"kind":"account"`, `"choices":`)
		check(usage, false, "Jordan", "One", "Done.", `"feature"`, "hunter2")
		check(call("owner", "GET", "/integrations/ai/usage?provider=openai", "", 200), true, `"calls":0,`)
		rate("member", second, `{}`, 204)
		look()
		if view.Messages[3].Rating != nil {
			t.Fatal("the rating was not taken back")
		}
		// A rating outlives its chat, without pointing to it.
		call("member", "POST", rated+"/remove", "{}", 204)
		if n := number("SELECT count(*) FROM pilot_ratings WHERE message_id IS NULL"); n != 1 {
			t.Fatalf("%d ratings are left", n)
		}
	})

	call("member", "POST", chat+"/remove", "{}", 204)
	call("member", "GET", chat, "", 404)
	exec("UPDATE pilot_sessions SET used_at=now()-interval '91 days' WHERE title='My chat'")
	if n, err := q.DiscardOldSessions(ctx, pilot.WebChats); err != nil || n != 1 {
		t.Fatalf("discarded %d chats: %v", n, err)
	}
	if n := number("SELECT count(*) FROM pilot_messages WHERE session_id NOT IN (SELECT id FROM pilot_sessions)"); n != 0 {
		t.Fatal("messages were left behind")
	}

	// Archived chats and sessions of other places go after the days in Pilot's settings; other chats after 90 days.
	// Opening one does not keep it; one at work stays.
	exec(`INSERT INTO pilot_sessions(person_id,title,surface,archived_at,used_at,working_until) VALUES
		($1,'Kept summary','summary',now(),now()-interval '100 days',NULL),
		($1,'Old summary','summary',now(),now()-interval '200 days',NULL),
		($1,'Old comment','comment',NULL,now()-interval '200 days',NULL),
		($1,'Busy comment','comment',NULL,now()-interval '200 days',now()+interval '1 minute'),
		($1,'Archived chat','chat',now(),now()-interval '30 days',NULL)`, member)
	call("owner", "POST", "/pilot/settings", `{"enabled":true,"personDailyAllowance":2,"teamMonthlyAllowance":50,"archivedDays":150}`, 204)
	check(call("owner", "GET", "/pilot/settings", "", 200), true, `"archivedDays":150`)
	if n, err := q.DiscardArchivedSessions(ctx, pilot.WebChats); err != nil || n != 2 {
		t.Fatalf("discarded %d archived chats: %v", n, err)
	}
	if n, err := q.DiscardOldSessions(ctx, pilot.WebChats); err != nil || n != 0 {
		t.Fatalf("an archived chat went after 90 days: %d %v", n, err)
	}
	if n := number("SELECT count(*) FROM pilot_sessions WHERE title IN ('Kept summary','Archived chat','Busy comment')"); n != 3 {
		t.Fatalf("%d chats are left", n)
	}
	call("owner", "POST", "/pilot/settings", `{"enabled":true,"personDailyAllowance":2,"teamMonthlyAllowance":50,"archivedDays":0}`, 422)
	t.Run("relations", func(t *testing.T) {
		// The relation cases ask more than the small allowance above pays for.
		call("owner", "POST", "/pilot/settings", `{"enabled":true,"personDailyAllowance":100,"teamMonthlyAllowance":500}`, 204)
		x := startRelations(t, suggesting)
		testRelations(t, x)
		testNewRelations(t, x)
		testDuplicateOf(t, x)
	})
}
