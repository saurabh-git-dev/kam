package database

import (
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

	"kam/internal/core"
	"kam/internal/core/app"
	"kam/internal/core/pilot/engine"
	pilotq "kam/internal/core/pilot/queries"
	"kam/test/fakes"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPilotSummaries(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_PILOT_SUMMARIES_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_PILOT_SUMMARIES_DATABASE_URL to an empty test database")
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
	owner, member, viewer, outsider := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	exec("WITH x(id,email,name,role) AS (VALUES ($1::uuid,'owner@example.test','Casey','admin'),($2,'member@example.test','Jordan','member'),($3,'viewer@example.test','Robin','member'),($4,'outsider@example.test','Sam','member')), p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO person_roles(person_id,role) SELECT id,role FROM x", owner, member, viewer, outsider)
	for name, id := range map[string]uuid.UUID{"owner": owner, "member": member, "viewer": viewer, "outsider": outsider} {
		if err := startTestSession(ctx, q, name, id); err != nil {
			t.Fatal(err)
		}
	}
	newProject := func(key string) uuid.UUID {
		t.Helper()
		p, err := q.CreateProject(ctx, projectsq.CreateProjectParams{Key: key, Name: key + " work", CreatorID: owner})
		if err != nil {
			t.Fatal(err)
		}
		return p.ID
	}
	open, hidden := newProject("TST"), newProject("SEC")
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member'),($1,$3,'viewer')", open, member, viewer)
	newItem := func(project uuid.UUID, number int, title string) uuid.UUID {
		t.Helper()
		id := uuid.New()
		exec("INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,$3,$4,id,$5 FROM project_states WHERE project_id=$2 AND state_group='started' ORDER BY position LIMIT 1", id, project, number, title, owner)
		return id
	}
	item, secret := newItem(open, 1, "Fix checkout"), newItem(hidden, 1, "Confidential launch")
	exec("UPDATE work_items SET due_date=current_date-2 WHERE id=$1", item)
	exec("INSERT INTO item_relations(project_id,source_id,target_id,kind) SELECT project_id,id,$2,'blocks' FROM work_items WHERE id=$1", secret, item)
	exec("INSERT INTO item_relations(project_id,source_id,target_id,kind) SELECT project_id,id,greatest($1::uuid,$2::uuid),'related' FROM work_items WHERE id=least($1::uuid,$2::uuid)", secret, item)
	comment := func(text string) {
		t.Helper()
		exec(addComment, item, member, text)
	}
	comment("Checkout fails for saved cards")

	const key = "sk-ant-fixture-key-for-tests-1234"
	var prompts []string
	status, reply := 200, ""
	answer := func(stop, text string, extra string) string {
		return fmt.Sprintf(`{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","stop_reason":%q,"content":[{"type":"text","text":%q}],"usage":{"input_tokens":1000,"output_tokens":100,"cache_creation_input_tokens":0,"cache_read_input_tokens":0%s}}`, stop, text, extra)
	}
	note := func(now string) string {
		return answer("end_turn", `{"now":"`+now+`","decided":[],"blocking":[],"next":[{"text":"Release it","who":"Jordan"}]}`, "")
	}
	reply = note("in progress")
	var server http.Handler
	s := app.App{DB: db, IntegrationCipher: cipher, Origin: "https://kam.example.test"}
	defer allOpen(t, &s)
	during := func() {}
	s.AIHTTP = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "api.anthropic.com" || req.Header.Get("Authorization") != "Bearer "+key {
			return &http.Response{StatusCode: 401, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"type":"error","error":{"type":"authentication_error","message":"no"}}`)), Request: req}, nil
		}
		body := `{"id":"claude-opus-5-5","type":"model"}`
		code := 200
		if req.Method == http.MethodPost {
			raw, _ := io.ReadAll(req.Body)
			prompts = append(prompts, string(raw))
			during()
			body, code = reply, status
		}
		return &http.Response{StatusCode: code, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})}
	server = core.Handler(s)
	call := func(as, method, path, body string, want int) string {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		req.Header.Set("Origin", "https://kam.example.test")
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "kam_access", Value: as})
		res := httptest.NewRecorder()
		server.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatalf("%s %s %s: want %d, got %d %s", as, method, path, want, res.Code, res.Body)
		}
		return res.Body.String()
	}
	calls := func(want int) {
		t.Helper()
		if len(prompts) != want {
			t.Fatalf("want %d model calls, got %d", want, len(prompts))
		}
	}
	has := func(text string, parts ...string) {
		t.Helper()
		for _, part := range parts {
			if !strings.Contains(text, part) {
				t.Fatalf("missing %q in %s", part, text)
			}
		}
	}
	hasNot := func(text string, parts ...string) {
		t.Helper()
		for _, part := range parts {
			if strings.Contains(text, part) {
				t.Fatalf("unexpected %q in %s", part, text)
			}
		}
	}
	tokens := func() (total int64) {
		t.Helper()
		if err := db.QueryRow(ctx, "SELECT coalesce(sum(input_tokens+output_tokens),0) FROM ai_usage").Scan(&total); err != nil {
			t.Fatal(err)
		}
		return total
	}
	summary := "/projects/TST/items/" + item.String() + "/summary"
	settings := func(extra string) string {
		return `{"enabled":true,"personDailyAllowance":2,"teamMonthlyAllowance":50` + extra + `}`
	}

	// Off until a workspace admin adds a working key.
	call("member", "POST", summary, "{}", 409)
	call("member", "GET", "/pilot/settings", "", 403)
	call("member", "POST", "/pilot/settings", settings(""), 403)
	call("owner", "POST", "/pilot/settings", settings(""), 409)
	const accounts = "/integrations/ai/accounts/anthropic"
	call("member", "GET", accounts, "", 403)
	call("member", "POST", accounts, `{"name":"Default","enabled":true,"key":"`+key+`"}`, 403)
	call("owner", "POST", accounts, `{"name":"Default","enabled":true}`, 422)
	call("owner", "POST", "/integrations/ai/accounts/other", `{"name":"Default","enabled":true,"key":"`+key+`"}`, 404)
	call("owner", "POST", accounts, `{"name":"Default","enabled":true,"key":"sk-ant-wrong-key-for-tests-0000"}`, 422)
	call("owner", "POST", "/pilot/settings", `{"enabled":true,"personDailyAllowance":-1,"teamMonthlyAllowance":1}`, 422)
	call("owner", "POST", "/integrations/ai/registry/anthropic/defaults", "", 200)
	call("owner", "POST", accounts, `{"name":"Default","allModels":true,"enabled":true,"key":"`+key+`"}`, 201)
	call("owner", "POST", "/pilot/settings", settings(""), 204)
	has(call("owner", "GET", "/pilot/settings", "", 200), `"hasProvider":true`)
	saved := call("owner", "GET", accounts, "", 200)
	has(saved, `"provider":"anthropic"`, `"name":"Default"`, `"keyHint":"1234"`)
	hasNot(saved, key)
	// Nothing is set for a task until someone chooses: then a summary has no model.
	has(call("owner", "GET", "/pilot/settings/task-models", "", 200), `"task":"main","models":[],"uses":[]`)
	has(call("member", "POST", summary, "{}", 409), "No model is available right now.")
	var opus string
	if err := db.QueryRow(ctx, "SELECT id::text FROM ai_models WHERE model='claude-opus-5-5'").Scan(&opus); err != nil {
		t.Fatal(err)
	}
	call("owner", "POST", "/pilot/settings/task-models/main", `{"models":[{"model":"`+opus+`","effort":"low"}]}`, 204)
	var sealed []byte
	var account string
	if err := db.QueryRow(ctx, "SELECT sealed_key,id::text FROM ai_accounts").Scan(&sealed, &account); err != nil || strings.Contains(string(sealed), key) {
		t.Fatalf("key is not sealed: %v", err)
	}
	call("owner", "POST", accounts+"/"+account+"/check", "", 204)
	hasNot(call("member", "GET", "/pilot", "", 200), "SEC", "1234", "Limit")
	calls(0)

	// Opening an item never calls the model. Asking does, and the same content is not paid for twice.
	has(call("member", "GET", summary, "", 200), `"note":null`)
	calls(0)
	has(call("member", "POST", summary, "{}", 200), `"now":"in progress"`, `"who":"Jordan"`, `"changed":false`)
	calls(1)
	has(prompts[0], `"type":"json_schema"`, `"additionalProperties":false`, "Checkout fails for saved cards", `"effort":"low"`, `"fallbacks":"default"`, "claude-opus-5-5")
	if got := tokens(); got != 1000+100 {
		t.Fatalf("unexpected tokens %d", got)
	}
	// The cost is by the prices of the model: $4 and $20 for a million tokens.
	var used string
	if err := db.QueryRow(ctx, "SELECT concat_ws(' ',u.provider,u.model,r.surface,r.kind,a.name,round(u.cost::numeric,6),u.input_price,u.output_price) FROM ai_usage u JOIN pilot_request_calls c ON c.usage_id=u.id JOIN pilot_requests r ON r.id=c.request_id JOIN ai_accounts a ON a.id=u.ai_account_id").Scan(&used); err != nil || used != "anthropic claude-opus-5-5 summary summary Default 0.006000 4 20" {
		t.Fatalf("the call was written down as %q %v", used, err)
	}
	has(call("member", "POST", summary, "{}", 200), "in progress")
	calls(1)
	// Each person has their own summary, written from what they can see.
	has(call("viewer", "GET", summary, "", 200), `"note":null`)
	has(call("viewer", "POST", summary, "{}", 200), "in progress")
	calls(2)

	// A summary is the person's own chat, archived, which they can open and go on in.
	var summarized struct {
		Chat string `json:"session"`
	}
	if err := json.Unmarshal([]byte(call("member", "GET", summary, "", 200)), &summarized); err != nil || summarized.Chat == "" {
		t.Fatalf("a summary names its chat: %v", err)
	}
	has(call("member", "GET", "/pilot/sessions/"+summarized.Chat, "", 200), `"surface":"summary"`, `"archived":true`, "in progress", "Summarize TST-")
	call("viewer", "GET", "/pilot/sessions/"+summarized.Chat, "", 404)
	hasNot(call("member", "GET", "/pilot/sessions", "", 200), summarized.Chat)
	has(call("member", "GET", "/pilot/sessions?sessions=true", "", 200), summarized.Chat, `"unread":false`)
	has(call("member", "GET", "/pilot/session-filters", "", 200), `"sessions":true`)

	// A new comment marks it out of date, and only asking again replaces it, in a new chat.
	comment("Fixed by the new release. password=hunter2hunter2")
	has(call("viewer", "GET", summary, "", 200), "in progress", `"changed":true`)
	calls(2)
	reply = note("fixed")
	has(call("viewer", "POST", summary, "{}", 200), "fixed", `"changed":false`)
	calls(3)
	hasNot(prompts[2], "hunter2")
	call("viewer", "POST", summary, `{"again":true}`, 200)
	calls(4)
	// Another person's summary stays as they had it.
	has(call("member", "GET", summary, "", 200), "in progress", `"changed":true`)
	// New instructions make it out of date, and do not write anything by themselves.
	call("owner", "POST", "/pilot/settings/instructions", `{"sessions":"Only for chats","summaries":"Say first who waits."}`, 204)
	has(call("viewer", "GET", summary, "", 200), `"changed":true`)

	// No access and missing look the same.
	call("outsider", "POST", summary, "{}", 404)
	call("outsider", "POST", "/projects/TST/summary", "{}", 404)
	call("member", "POST", "/projects/SEC/summary", "{}", 404)
	call("member", "POST", "/projects/TST/items/"+secret.String()+"/summary", "{}", 404)
	calls(4)

	// Project summaries get their counts from the database, and are the person's own chat too.
	board := answer("end_turn", `{"headline":"Checkout is late","progress":[],"attention":[{"title":"Checkout","text":"It is overdue.","items":["TST-1"]}]}`, "")
	reply = board
	has(call("viewer", "GET", "/projects/TST/summary", "", 200), `"note":null`)
	has(call("viewer", "POST", "/projects/TST/summary", "{}", 200), "Checkout is late", `"items":["TST-1"]`)
	has(prompts[4], "In progress: 1", "Overdue (1)", "Blocked (1)")
	has(prompts[4], "Say first who waits.")
	hasNot(prompts[4], "Confidential", "Only for chats")
	has(call("viewer", "GET", "/projects/TST/summary", "", 200), "Checkout is late", `"changed":false`)
	call("viewer", "POST", "/projects/TST/summary", "{}", 200)
	calls(5)
	call("owner", "POST", "/pilot/settings/instructions", `{}`, 204)
	has(call("viewer", "GET", summary, "", 200), `"changed":false`)
	var rows, answers int
	if err := db.QueryRow(ctx, "SELECT count(DISTINCT c.id),count(m.id) FROM pilot_sessions c JOIN pilot_messages m ON m.session_id=c.id AND m.summary IS NOT NULL WHERE c.surface='summary' AND c.archived_at IS NOT NULL").Scan(&rows, &answers); err != nil || rows != 5 || answers != 5 {
		t.Fatalf("want five archived summary chats with an answer each, got %d %d %v", rows, answers, err)
	}

	// Writing in it restores it; archiving puts it away again.
	call("member", "POST", "/pilot/sessions/"+summarized.Chat, `{"archived":false}`, 204)
	has(call("member", "GET", "/pilot/sessions", "", 200), summarized.Chat)
	call("member", "POST", "/pilot/sessions/"+summarized.Chat, `{"archived":true}`, 204)
	hasNot(call("member", "GET", "/pilot/sessions", "", 200), summarized.Chat)

	// The tools use the caller's access and say when an item they can see is linked to one they cannot.
	service := inboxOf(db)
	tools := engine.Tools{Queries: pilotq.New(db), DB: db, Inbox: &service}
	who := engine.Caller{Person: member, Projects: []string{"TST"}}
	tool := func(who engine.Caller, name, input string, failed bool) string {
		t.Helper()
		out, bad := tools.Run(ctx, who, name, json.RawMessage(input))
		if bad != failed {
			t.Fatalf("%s %s: %s", name, input, out)
		}
		return out
	}
	got := tool(who, "get_item", `{"key":"tst-1"}`, false)
	has(got, "Blocked by SEC-1 (no access)")
	hasNot(got, "Confidential", "Related to SEC-1")
	has(tool(who, "list_items", `{"due":"overdue"}`, false), "TST-1")
	has(tool(who, "list_items", `{"blocked":true}`, false), "TST-1")
	has(tool(who, "list_items", `{"mine":true}`, false), "None")
	has(tool(who, "list_items", `{"assignee":"Nobody"}`, false), "None")
	exec("INSERT INTO item_assignees(item_id,person_id) SELECT w.id,$1 FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=1", viewer)
	has(tool(who, "list_items", `{"assignee":"`+viewer.String()+`"}`, false), "TST-1")
	has(tool(who, "list_items", `{"assignee":"robin"}`, false), "TST-1")
	has(tool(who, "list_items", `{"assignee":"`+member.String()+`"}`, false), "None")
	exec("DELETE FROM item_assignees WHERE person_id=$1", viewer)
	has(tool(who, "search_items", `{"query":"checkout"}`, false), "TST-1")
	has(tool(who, "search_items", `{"query":"confidential"}`, false), "No matching")
	tool(who, "get_item", `{"key":"SEC-1"}`, true)
	tool(who, "list_items", `{"project":"SEC"}`, true)
	// The comments and the history come in pages, newest first, from the key; an item the chat may not read gives none.
	has(tool(who, "list_comments", `{"key":"TST-1"}`, false), "Checkout fails for saved cards", "by Jordan")
	has(tool(who, "list_activities", `{"key":"tst-1"}`, false), "Jordan wrote comment ")
	hasNot(tool(who, "list_activities", `{"key":"TST-1"}`, false), "Checkout fails")
	has(tool(who, "list_comments", `{"key":"TST-1","before":1}`, false), "No comments.")
	tool(who, "list_comments", `{"key":"SEC-1"}`, true)
	tool(engine.Caller{Person: member, Projects: []string{"TST"}, Shared: true, Hidden: []string{"TST"}}, "list_activities", `{"key":"TST-1"}`, true)
	var firstComment int64
	if err := db.QueryRow(ctx, "SELECT min(id) FROM item_comments WHERE item_id=$1", item).Scan(&firstComment); err != nil {
		t.Fatal(err)
	}
	long := newLongItem(t, db, tools, newProject("READ"), owner, member)
	long.oneComment(firstComment)
	long.newest()
	long.threads()
	tool(who, "project_overview", `{"project":"SEC"}`, true)
	has(tool(who, "list_cycles", `{"project":"tst"}`, false), "TST has no cycles")
	exec(`INSERT INTO cycles(project_id,name,starts_on,ends_on) SELECT p.id,c.name,current_date+c.a,current_date+c.b FROM projects p,
		(VALUES ('Old',-30,-16),('Now',-3,10),('Next',11,24)) c(name,a,b) WHERE p.key IN ('TST','SEC')`)
	has(tool(who, "list_cycles", `{"project":"TST"}`, false), "Old · ", "· ended", "Now · ", "· running now", "Next · ", "· upcoming")
	tool(who, "list_cycles", `{"project":"SEC"}`, true)
	tool(engine.Caller{Person: member, Projects: []string{"TST", "SEC"}}, "list_cycles", `{"project":"SEC"}`, true)
	tool(engine.Caller{Person: member, Projects: []string{"TST"}, Shared: true, Hidden: []string{"TST"}}, "list_cycles", `{"project":"TST"}`, true)
	has(tool(who, "list_modules", `{"project":"TST"}`, false), "TST has no modules")
	exec(`INSERT INTO modules(project_id,name) SELECT p.id,m FROM projects p,(VALUES ('Checkout'),('Search')) v(m) WHERE p.key IN ('TST','SEC')`)
	exec(`UPDATE work_items w SET module_id=m.id,cycle_id=c.id FROM projects p,modules m,cycles c
		WHERE w.project_id=p.id AND m.project_id=p.id AND c.project_id=p.id AND p.key='TST' AND w.number=1 AND m.name='Checkout' AND c.name='Now'`)
	has(tool(who, "list_modules", `{"project":"tst"}`, false), "Checkout · 1 open · 0 completed", "Search · 0 open · 0 completed")
	tool(who, "list_modules", `{"project":"SEC"}`, true)
	tool(engine.Caller{Person: member, Projects: []string{"TST", "SEC"}}, "list_modules", `{"project":"SEC"}`, true)
	has(tool(who, "list_items", `{"project":"TST","module":"checkout"}`, false), "TST-1")
	has(tool(who, "list_items", `{"project":"TST","module":"Search"}`, false), "None")
	has(tool(who, "list_items", `{"cycle":"current"}`, false), "TST-1")
	has(tool(who, "list_items", `{"cycle":"now"}`, false), "TST-1")
	has(tool(who, "list_items", `{"cycle":"Next"}`, false), "None")
	// The person's own day decides which cycle runs now, in list_cycles and in list_items alike. The zone is one
	// whose date differs from the UTC date at this hour, so the UTC day would pick the other cycle.
	zone := "Pacific/Kiritimati"
	if time.Now().UTC().Hour() < 10 {
		zone = "Pacific/Pago_Pago"
	}
	day := newProject("DAY")
	exec("INSERT INTO project_members(project_id,person_id,role) VALUES ($1,$2,'member')", day, member)
	exec("UPDATE people SET time_zone=$2 WHERE id=$1", member, zone)
	exec(`INSERT INTO cycles(project_id,name,starts_on,ends_on) VALUES ($1,'Mine',today($2),today($2)),
		($1,'Utc',(now() AT TIME ZONE 'UTC')::date,(now() AT TIME ZONE 'UTC')::date)`, day, member)
	mine, utc := newItem(day, 1, "On my day"), newItem(day, 2, "On the UTC day")
	exec("UPDATE work_items w SET cycle_id=c.id FROM cycles c WHERE c.project_id=w.project_id AND (w.id=$1 AND c.name='Mine' OR w.id=$2 AND c.name='Utc')", mine, utc)
	inDay := engine.Caller{Person: member, Projects: []string{"DAY"}}
	personDay := engine.InZone(time.Now(), zone).Format(time.DateOnly)
	got = tool(inDay, "list_cycles", `{"project":"DAY"}`, false)
	has(got, "Today is "+personDay+" ("+zone+")", "Mine · "+personDay+" to "+personDay+" · running now")
	hasNot(got, "Utc · "+time.Now().UTC().Format(time.DateOnly)+" to "+time.Now().UTC().Format(time.DateOnly)+" · running now")
	got = tool(inDay, "list_items", `{"project":"DAY","cycle":"current"}`, false)
	has(got, "DAY-1")
	hasNot(got, "DAY-2")
	// Someone with no time zone gets the UTC day in SQL too, whatever the database's own time zone is.
	exec("UPDATE people SET time_zone='' WHERE id=$1", member)
	elsewhere, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var sqlDay string
	if _, err := elsewhere.Exec(ctx, "SELECT set_config('TimeZone',$1,true)", zone); err != nil {
		t.Fatal(err)
	}
	if err := elsewhere.QueryRow(ctx, "SELECT today($1)::text", member).Scan(&sqlDay); err != nil || sqlDay != time.Now().UTC().Format(time.DateOnly) {
		t.Fatalf("today with no zone = %q %v, want the UTC day", sqlDay, err)
	}
	_ = elsewhere.Rollback(ctx)
	// The inbox comes newest first, in pages that follow on from the cursor, and only from the chat's projects.
	exec(`WITH a AS (INSERT INTO item_activities(item_id,actor_id,field,new_value) SELECT w.id,$2,'priority',v FROM work_items w
		JOIN projects p ON p.id=w.project_id, unnest(array['inbox-old','inbox-mid','inbox-new']) v WHERE p.key='TST' AND w.number=1 ORDER BY v DESC RETURNING id)
		INSERT INTO inbox_entries(item_activity_id,recipient_id,at) SELECT id,$1,now() FROM a`, member, owner)
	first := tool(who, "list_inbox", `{"unread":true,"limit":2}`, false)
	has(first, "TST-1", "inbox-new", "inbox-mid", "More: call again with cursor=")
	hasNot(first, "inbox-old")
	next := first[strings.LastIndex(first, "cursor=")+len("cursor=") : strings.LastIndex(first, ".")]
	has(tool(who, "list_inbox", `{"unread":true,"limit":2,"cursor":"`+next+`"}`, false), "inbox-old")
	tool(who, "list_inbox", `{"cursor":"not ours"}`, true)
	hasNot(tool(engine.Caller{Person: member, Projects: []string{"DAY"}}, "list_inbox", `{}`, false), "inbox-new")
	tool(engine.Caller{Person: member, Projects: []string{"TST"}, Shared: true}, "list_inbox", `{}`, true)
	// The person's own reminder runs come with it, and nobody else's.
	exec(`WITH r AS (INSERT INTO reminders(person_id,kind,title,schedule) VALUES ($1,'note','inbox-nap','{"kind":"day"}'),($2,'note','inbox-theirs','{"kind":"day"}') RETURNING id,person_id)
		, x AS (INSERT INTO reminder_runs(reminder_id,person_id,due_at,status,body,deliver_at) SELECT id,person_id,now(),'sent','Lie down',now() FROM r RETURNING id,person_id)
		INSERT INTO inbox_entries(recipient_id,kind,reminder_run_id,at) SELECT person_id,'reminder',id,now() FROM x`, member, owner)
	runs := tool(who, "list_inbox", `{"unread":true}`, false)
	has(runs, "reminder: inbox-nap · Lie down", "inbox-old")
	hasNot(runs, "inbox-theirs")
	tool(who, "get_item", `{"key":"TST-1","person":"`+owner.String()+`"}`, true)
	tool(who, "delete_item", `{"key":"TST-1"}`, true)
	// Claiming a project in the caller is not enough: the database checks access too.
	tool(engine.Caller{Person: member, Projects: []string{"TST", "SEC"}}, "get_item", `{"key":"SEC-1"}`, true)
	// An admin can read SEC, but AI is off there for this caller.
	admin := engine.Caller{Person: owner, Projects: []string{"TST"}}
	hasNot(tool(admin, "get_item", `{"key":"TST-1"}`, false), "Confidential")
	has(tool(admin, "search_items", `{"query":"confidential"}`, false), "No matching")

	call("member", "POST", "/projects/TST/pilot", `{"mode":"off"}`, 404)
	call("owner", "POST", "/projects/TST/pilot", `{"mode":"sometimes"}`, 422)
	call("owner", "POST", "/projects/TST/pilot", `{"mode":"off"}`, 204)
	call("member", "POST", summary, "{}", 409)
	call("member", "GET", summary, "", 409)
	call("owner", "POST", "/projects/TST/pilot", `{"mode":"read"}`, 204)
	calls(5)

	// A failed call uses nothing. A declined or cut-off one counts what was used and keeps the saved summary.
	exec("DELETE FROM ai_usage")
	status, reply = 400, `{"type":"error","error":{"type":"invalid_request_error","message":"no"}}`
	call("member", "POST", summary, `{"again":true}`, 502)
	if tokens() != 0 {
		t.Fatal("a rejected call was charged")
	}
	status, reply = 200, answer("refusal", "", "")
	call("member", "POST", summary, `{"again":true}`, 422)
	reply = answer("max_tokens", "Half an", "")
	call("member", "POST", summary, `{"again":true}`, 502)
	if got := tokens(); got != 2*1100 {
		t.Fatalf("unexpected tokens %d", got)
	}
	reply = answer("end_turn", "not JSON", "")
	call("member", "POST", summary, `{"again":true}`, 502)
	has(call("member", "GET", summary, "", 200), "in progress")
	// Each attempt counts.
	exec("DELETE FROM ai_usage")
	reply = answer("end_turn", `{"now":"ok","decided":[],"blocking":[],"next":[]}`, `,"iterations":[{"type":"message","model":"claude-opus-5-5","input_tokens":1000,"output_tokens":0,"cache_creation_input_tokens":0,"cache_read_input_tokens":0},{"type":"fallback_message","model":"claude-opus-4-8","input_tokens":1000,"output_tokens":100,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}]`)
	call("member", "POST", summary, `{"again":true}`, 200)
	if got := tokens(); got != 1000+1000+100 {
		t.Fatalf("unexpected fallback tokens %d", got)
	}

	// Limits are checked before the call, and a person is answered in so many places at once.
	exec("UPDATE pilot_settings SET sessions_at_once=1")
	before := len(prompts)
	during = func() {
		during = func() {}
		has(call("member", "POST", summary, `{"again":true}`, 409), "too many places at once")
	}
	call("member", "POST", summary, `{"again":true}`, 200)
	calls(before + 1)
	exec("UPDATE pilot_settings SET sessions_at_once=15")
	call("owner", "POST", "/pilot/settings", `{"enabled":true,"personDailyAllowance":0.001,"teamMonthlyAllowance":50}`, 204)
	has(call("member", "POST", summary, `{"again":true}`, 429), "today")
	call("owner", "POST", "/pilot/settings", `{"enabled":true,"personMonthlyAllowance":0.001}`, 204)
	has(call("member", "POST", summary, `{"again":true}`, 429), "You have reached this month's AI limit")
	call("owner", "POST", "/pilot/settings", `{"enabled":true,"personDailyAllowance":2,"teamMonthlyAllowance":0.001}`, 204)
	has(call("member", "POST", summary, `{"again":true}`, 429), "has reached this month's AI limit")
	// An allowance that is not set is no limit.
	has(call("owner", "GET", "/pilot/settings", "", 200), `"personDailyAllowance":2`, `"personMonthlyAllowance":null`, `"teamMonthlyAllowance":0.001`)
	calls(before + 1)

	// A slow answer outlives the server's normal deadlines.
	call("owner", "POST", "/pilot/settings", settings(""), 204)
	slow := httptest.NewUnstartedServer(server)
	slow.Config.ReadTimeout, slow.Config.WriteTimeout = 100*time.Millisecond, 100*time.Millisecond
	slow.Start()
	defer slow.Close()
	reply = board
	during = func() { time.Sleep(400 * time.Millisecond) }
	req, err := http.NewRequestWithContext(ctx, "POST", slow.URL+"/api/v1/projects/TST/summary", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "https://kam.example.test")
	req.AddCookie(&http.Cookie{Name: "kam_access", Value: "member"})
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatalf("slow answer: %d", res.StatusCode)
	}

	call("owner", "POST", "/pilot/settings", settings(""), 204)
	long.summaries(summaryStub{call: call, asked: func() []string { return prompts }, answer: func(say func(string) (int, string)) {
		during = func() {
			var text string
			if status, text = say(prompts[len(prompts)-1]); status == 200 {
				text = answer("end_turn", text, "")
			}
			reply = text
		}
	}}, secret)

	call("owner", "POST", "/pilot/settings", `{"enabled":true,"personDailyAllowance":1,"teamMonthlyAllowance":1}`, 204)
	call("owner", "POST", accounts+"/"+account+"/remove", "", 204)
	has(call("owner", "GET", "/pilot/settings", "", 200), `"hasProvider":false`)
	has(call("owner", "GET", "/pilot", "", 200), `"enabled":false`)
	call("member", "POST", summary, "{}", 409)
}
