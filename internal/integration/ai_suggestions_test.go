package integration

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"kam/internal/core/app"
	"kam/internal/core/pilot"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type suggestionTest struct {
	db            *pgxpool.Pool
	server        app.App
	owner, member uuid.UUID
	projects      map[string]uuid.UUID
	exec          func(string, ...any)
	number        func(string, ...any) int64
	call          func(as, method, path, body string, want int) string
	start         func(as, body string) string
	check         func(text string, want bool, parts ...string)
	ask           func(chat string, blocks ...block) string
	sent          func(int) string
}

// testSuggestions runs as Jordan, who may edit TST and only read OPS.
func testSuggestions(t *testing.T, x suggestionTest) {
	text := func(sql string, args ...any) (out string) {
		t.Helper()
		if err := x.db.QueryRow(t.Context(), sql, args...).Scan(&out); err != nil {
			t.Fatal(sql, err)
		}
		return out
	}
	item := func(field string) string {
		t.Helper()
		return text("SELECT "+field+" FROM work_items w WHERE w.project_id=$1 AND w.number=1", x.projects["TST"])
	}
	list := func(chat string) (out []pilot.ShownSuggestion) {
		t.Helper()
		if err := json.Unmarshal(listItems(x.call("member", "GET", chat+"/suggestions", "", 200)), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	decide := func(chat, action string, ids ...uuid.UUID) string {
		t.Helper()
		raw, _ := json.Marshal(map[string]any{"action": action, "ids": ids})
		return x.call("member", "POST", chat+"/suggestions", string(raw), 200)
	}
	const fine = `{"problems":{}}`
	want := func(got, want string) {
		t.Helper()
		if got != want && !(want != fine && want != "" && strings.Contains(got, want)) {
			t.Fatalf("want %q, got %q", want, got)
		}
	}
	latest := func(chat string) pilot.ShownSuggestion {
		t.Helper()
		all := list(chat)
		if len(all) == 0 {
			t.Fatal("no suggestion was made")
		}
		return all[len(all)-1]
	}
	change := func(input string) block { return block{"tool", "suggest_changes", input} }

	x.exec("UPDATE work_items SET title='Checkout fails',description='First line',priority='none' WHERE project_id=$1", x.projects["TST"])
	x.exec("INSERT INTO modules(project_id,name) VALUES($1,'Payments')", x.projects["TST"])
	x.exec("INSERT INTO project_counters(project_id,last_number) VALUES($1,1) ON CONFLICT(project_id) DO UPDATE SET last_number=1", x.projects["TST"])
	status := text("SELECT name FROM project_states WHERE project_id=$1 AND state_group='completed' LIMIT 1", x.projects["TST"])
	before := item("(SELECT name FROM project_states s WHERE s.id=w.state_id)")
	history := x.number("SELECT count(*) FROM item_activity")

	// A suggestion changes nothing until it is applied, and it shows the values from before and after.
	chat := x.start("member", `{"projects":["TST","OPS"]}`)
	out := x.ask(chat, change(`{"changes":[{"key":"tst-1","status":"`+strings.ToLower(status)+`","priority":"high","add_assignees":["me"],"add_labels":["bug"],"module":"payments","due_date":"2031-02-03","add_to_description":"Second line","comment":"Ready to test"}]}`))
	x.check(out, true, `"suggests":true`, "Preparing suggestions")
	x.check(x.sent(-2), true, "Projects where you may suggest changes: TST\\n")
	x.check(x.sent(-1), true, "Nothing is saved yet")
	if n := x.number("SELECT count(*) FROM item_activity"); n != history || item("priority") != "none" {
		t.Fatal("a suggestion was saved without Apply")
	}
	s := latest(chat)
	if s.Item != "TST-1" || s.Status != "open" || s.New || len(s.Fields) != 8 || s.Fields[1].OldText != before || s.Fields[1].NewText != status {
		t.Fatalf("unexpected suggestion %+v", s)
	}

	// Nobody else can see or use it, not even an admin.
	body := `{"action":"apply","ids":["` + s.ID.String() + `"]}`
	x.call("owner", "GET", chat+"/suggestions", "", 404)
	x.call("owner", "POST", chat+"/suggestions", body, 404)
	x.call("owner", "POST", chat+"/suggestions/"+s.ID.String(), `{"comment":"Mine"}`, 404)
	other := x.start("member", `{}`)
	want(decide(other, "apply", s.ID), "no longer available")
	x.call("member", "POST", chat+"/suggestions", `{"action":"delete","ids":["`+s.ID.String()+`"]}`, 422)
	want(decide(chat, "undo", s.ID), "not been applied")

	// Two clicks at once save it once, under the person's name.
	var wait sync.WaitGroup
	results := make([]string, 2)
	for i := range results {
		wait.Go(func() { results[i] = decide(chat, "apply", s.ID) })
	}
	wait.Wait()
	if (results[0] == fine) == (results[1] == fine) || !strings.Contains(results[0]+results[1], "already applied") {
		t.Fatal(results)
	}
	want(item("(SELECT name FROM project_states s WHERE s.id=w.state_id)"), status)
	want(item("priority||' '||due_date||' '||(SELECT name FROM modules m WHERE m.id=w.module_id)||' '||assignee_names(w.id)"), "high 2031-02-03 Payments Jordan")
	want(item("description"), "First line\n\nSecond line")
	if n := x.number("SELECT count(*) FROM item_activity WHERE via='pilot' AND actor=$1", x.member); n != 8 {
		t.Fatalf("want 8 history entries, got %d", n)
	}

	// The next question tells the model what happened.
	x.ask(chat, change(`{"changes":[{"key":"TST-1","priority":"high"}]}`))
	x.check(x.sent(-2), true, "Changes to TST-1: applied by the person")
	x.check(x.sent(-1), true, "Nothing would change", `"is_error":true`)

	// Undo puts everything back, including the comment.
	want(decide(chat, "undo", s.ID), fine)
	want(decide(chat, "undo", s.ID), "already undone")
	want(item("priority||coalesce(due_date::text,'')||coalesce(module_id::text,'')||assignee_names(w.id)||description"), "noneFirst line")
	want(item("(SELECT name FROM project_states s WHERE s.id=w.state_id)"), before)
	if x.number("SELECT count(*) FROM item_activity WHERE field='comment' AND new_value='Ready to test'") != 0 || x.number("SELECT count(*) FROM item_labels l JOIN work_items w ON w.id=l.item_id WHERE w.project_id=$1 AND w.number=1", x.projects["TST"]) != 0 {
		t.Fatal("undo left something behind")
	}

	// Work that changed in the meantime is left alone, completely. The same goes for undo.
	x.ask(chat, change(`{"changes":[{"key":"TST-1","title":"New title","priority":"low","comment":"Hello"}]}`))
	s = latest(chat)
	x.exec("UPDATE work_items SET priority='urgent' WHERE project_id=$1", x.projects["TST"])
	want(decide(chat, "apply", s.ID), "priority of TST-1 changed in the meantime")
	want(item("title||' '||priority"), "Checkout fails urgent")
	if latest(chat).Status != "open" || x.number("SELECT count(*) FROM item_activity WHERE new_value='Hello'") != 0 {
		t.Fatal("a refused suggestion was partly saved")
	}
	x.exec("UPDATE work_items SET priority='none' WHERE project_id=$1", x.projects["TST"])
	want(decide(chat, "apply", s.ID), fine)
	x.exec("UPDATE work_items SET title='Someone else' WHERE project_id=$1 AND number=1", x.projects["TST"])
	want(decide(chat, "undo", s.ID), "title of TST-1 changed in the meantime")
	want(item("title||' '||priority"), "Someone else low")

	// The person can change the text and leave fields out first.
	x.ask(chat, change(`{"changes":[{"key":"TST-1","title":"Draft title","priority":"high","comment":"Draft"}]}`))
	s = latest(chat)
	path := chat + "/suggestions/" + s.ID.String()
	x.call("member", "POST", path, `{"title":" "}`, 422)
	x.call("member", "POST", path, `{"title":"`+strings.Repeat("a", 251)+`"}`, 422)
	x.call("member", "POST", path, `{"comment":" "}`, 422)
	x.call("member", "POST", path, `{"title":"My  title","comment":"My words"}`, 204)
	choose := func(fields string) string {
		return x.call("member", "POST", chat+"/suggestions", `{"action":"apply","ids":["`+s.ID.String()+`"],"take":{"`+s.ID.String()+`":[`+fields+`]}}`, 200)
	}
	want(choose(""), "Tick at least one")
	want(choose("0,2,99"), fine)
	want(item("title||' '||priority"), "My title low")
	x.call("member", "POST", path, `{"title":"Late"}`, 409)
	if x.number("SELECT count(*) FROM item_activity WHERE field='comment' AND new_value='My words'") != 1 {
		t.Fatal("the edited comment was not saved")
	}

	// What the person did not ask for is only saved when they tick it. Mentions work, but not inside code.
	x.ask(chat, block{"tool", "get_item", `{"key":"TST-1"}`})
	x.check(x.sent(-1), true, "Names you can use in suggestions", "Statuses: ", "Labels: ", "Members: ", "Jordan")
	x.ask(chat, change(`{"changes":[{"key":"TST-1","comment":"Is this possible, @jordan? See `+"`@Jordan`"+` and a@Jordan.example","status":"`+status+`","priority":"urgent","add_labels":["Bug"],"optional":["status","add_labels"]}]}`))
	s = latest(chat)
	if len(s.Fields) != 4 || !s.Fields[0].Optional || s.Fields[1].Optional || !s.Fields[2].Optional || s.Fields[3].Optional {
		t.Fatalf("unexpected optional fields %+v", s.Fields)
	}
	mentioned := "[@Jordan](person:" + x.member.String() + ")"
	want(s.Fields[3].New, "Is this possible, "+mentioned+"? See `@Jordan` and a@Jordan.example")
	x.call("member", "POST", chat+"/suggestions/"+s.ID.String(), `{"comment":"Can you check, @Jordan? `+mentioned+`"}`, 204)
	want(latest(chat).Fields[3].New, "Can you check, "+mentioned+"? "+mentioned)
	want(decide(chat, "apply", s.ID), fine)
	want(item("priority||' '||(SELECT name FROM project_states s WHERE s.id=w.state_id)"), "urgent "+before)
	if len(latest(chat).Fields) != 2 {
		t.Fatal("the card should show only what was saved")
	}
	want(decide(chat, "undo", s.ID), fine)
	x.ask(chat, change(`{"changes":[{"key":"TST-1","status":"`+status+`","comment":"Works","optional":["status"]}]}`))
	s = latest(chat)
	want(choose("0"), fine)
	want(item("(SELECT name FROM project_states s WHERE s.id=w.state_id)"), status)
	want(decide(chat, "undo", s.ID), fine)

	// New work, with a name from the project and one that does not exist.
	x.ask(chat, block{"tool", "suggest_new_items", `{"project":"tst","items":[{"title":"One","labels":["nonsense"]},{"title":"Two"}]}`})
	x.check(x.sent(-1), true, "Item 1: No label in TST is called", "Bug", `"is_error":true`)
	count := x.number("SELECT count(*) FROM work_items")
	x.ask(chat, block{"tool", "suggest_new_items", `{"project":"tst","items":[{"title":"One","description":"Why","labels":["Bug"],"assignees":["Jordan"],"priority":"medium","start_date":"2031-01-01","due_date":"2031-01-02","parent":"TST-1"},{"title":"Two"}]}`})
	all := list(chat)
	one, two := all[len(all)-2], all[len(all)-1]
	if x.number("SELECT count(*) FROM work_items") != count || !one.New || one.Item != "" || one.Fields[0].New != "One" {
		t.Fatalf("unexpected new work %+v", one)
	}
	want(decide(chat, "apply", one.ID, two.ID), fine)
	want(text("SELECT w.description||' '||w.priority||' '||w.due_date||' '||assignee_names(w.id)||' '||(SELECT string_agg(l.name,',') FROM item_labels i JOIN labels l ON l.id=i.label_id WHERE i.item_id=w.id)||' '||(SELECT p.number FROM work_item_relations r JOIN work_items p ON p.id=r.target_id WHERE r.source_id=w.id AND r.kind='parent') FROM work_items w WHERE w.title='One'"),
		"Why medium 2031-01-02 Jordan Bug 1")
	if got := list(chat); got[len(got)-1].Item == "" || got[len(got)-1].Status != "applied" {
		t.Fatalf("the new item is not shown: %+v", got[len(got)-1])
	}
	want(decide(chat, "undo", two.ID), fine)
	if x.number("SELECT count(*) FROM work_items WHERE title='Two' AND archived_at IS NOT NULL") != 1 {
		t.Fatal("undoing new work should archive it")
	}
	x.exec("INSERT INTO item_activity(item_id,actor,field,new_value) SELECT id,$1,'comment','On it' FROM work_items WHERE title='One'", x.owner)
	want(decide(chat, "undo", one.ID), "Someone else has worked on")

	// A description that Pilot did not see in full is never replaced.
	x.exec("UPDATE work_items SET description='Ask [@Casey](person:'||$2::text||')' WHERE project_id=$1 AND number=1", x.projects["TST"], x.owner)
	x.ask(chat, change(`{"changes":[{"key":"TST-1","description":"Shorter"}]}`))
	x.check(x.sent(-1), true, "Replacing it would lose them")
	x.ask(chat, change(`{"changes":[{"key":"TST-1","add_to_description":"More"}]}`))
	want(decide(chat, "apply", latest(chat).ID), fine)
	want(item("description"), "Ask [@Casey](person:"+x.owner.String()+")\n\nMore")

	// Bad input says what to do instead, and keeps nothing.
	made := len(list(chat))
	for input, problem := range map[string]string{
		`{"changes":[]}`: "between 1 and 20",
		`{"changes":[{"key":"TST-1","status":"Nowhere"}]}`:                                   "Use one of these",
		`{"changes":[{"key":"TST-1","add_assignees":["Casey Unknown"]}]}`:                    "No project member",
		`{"changes":[{"key":"TST-1","start_date":"2031-03-01","due_date":"2031-02-01"}]}`:    "before the start date",
		`{"changes":[{"key":"TST-1","due_date":"tomorrow"}]}`:                                "YYYY-MM-DD",
		`{"changes":[{"key":"TST-1","title":"A"},{"key":"TST-1","title":"B"}]}`:              "in one entry",
		`{"changes":[{"key":"TST-1","owner":"x"}]}`:                                          "does not match",
		`{"changes":[{"key":"TST-1","comment":"a\u0000b"}]}`:                                 "does not match",
		`{"changes":[{"key":"TST-999","title":"A"}]}`:                                        "Not found",
		`{"changes":[{"key":"SEC-1","title":"A"}]}`:                                          "Not found",
		`{"changes":[{"key":"TST-1","title":"Good"},{"key":"OPS-1","title":"Not allowed"}]}`: "cannot be suggested in OPS",
	} {
		x.ask(chat, change(input))
		x.check(x.sent(-1), true, problem, `"is_error":true`)
	}
	if len(list(chat)) != made {
		t.Fatal("a refused request left suggestions behind")
	}

	// Old suggestions expire, and dismissed ones stay dismissed.
	x.ask(chat, change(`{"changes":[{"key":"TST-1","priority":"urgent"}]}`))
	s = latest(chat)
	x.exec("UPDATE ai_suggestions SET created_at=created_at-interval '25 hours' WHERE id=$1", s.ID)
	want(decide(chat, "apply", s.ID), "more than a day old")
	want(decide(chat, "dismiss", s.ID), fine)
	want(decide(chat, "apply", s.ID), "already dismissed")

	// Access counts at the moment of Apply: the project's setting, the role, and the chat's lock.
	x.ask(chat, change(`{"changes":[{"key":"TST-1","priority":"urgent"}]}`))
	s = latest(chat)
	x.call("owner", "POST", "/projects/TST/ai", `{"mode":"read"}`, 204)
	want(decide(chat, "apply", s.ID), "turned off in this project")
	x.ask(chat, change(`{"changes":[{"key":"TST-1","priority":"urgent"}]}`))
	x.check(x.sent(-2), true, "Projects where you may suggest changes: none")
	x.check(x.sent(-1), true, "cannot be suggested in TST")
	x.call("owner", "POST", "/projects/TST/ai", `{"mode":"propose"}`, 204)
	x.exec("UPDATE project_members SET role='viewer' WHERE project_id=$1 AND person_id=$2", x.projects["TST"], x.member)
	want(decide(chat, "apply", s.ID), "can't change this work any more")
	x.exec("DELETE FROM project_members WHERE project_id=$1 AND person_id=$2", x.projects["TST"], x.member)
	x.call("member", "POST", chat+"/suggestions", `{"action":"apply","ids":["`+s.ID.String()+`"]}`, 409)
	want(strings.TrimSpace(x.call("member", "GET", chat+"/suggestions", "", 200)), emptyList)
	x.exec("INSERT INTO project_members(project_id,person_id,role) VALUES($1,$2,'member')", x.projects["TST"], x.member)
	want(item("priority"), "low")
	want(decide(chat, "apply", s.ID), fine)
	want(item("priority"), "urgent")

	// A chat can be set to only read.
	x.call("member", "POST", chat, `{"readOnly":true}`, 204)
	x.check(x.call("member", "GET", chat, "", 200), true, `"readOnly":true`)
	x.ask(chat, change(`{"changes":[{"key":"TST-1","priority":"low"}]}`))
	x.check(x.sent(-1), true, "cannot be suggested in TST")
}
