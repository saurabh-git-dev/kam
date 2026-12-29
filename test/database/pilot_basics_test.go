package database

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/points/pilot"
)

const usedUpText = "Your lookups for this question are used up"

// testBasics starts an answer in every way one starts, and each gets the team's budgets; a collector that reads past
// its share of the window goes on with its older results shortened, and one whose budget ends still returns a result.
func testBasics(t *testing.T, s suggestionTest, script func(...string), sent func() []string, ask func(string), posted func() pilot.Post) {
	look := block{"tool", "get_item", `{"key":"TST-1"}`}
	done := scripted("end_turn", block{"text", "Done.", ""})
	budgeted := func(name string, from int, want func(string) bool) {
		t.Helper()
		if !slices.ContainsFunc(sent()[from:], func(prompt string) bool { return strings.Contains(prompt, usedUpText) && want(prompt) }) {
			t.Fatalf("%s: the team's budget did not apply", name)
		}
	}
	any := func(string) bool { return true }
	one := func(sql string) (text string) {
		t.Helper()
		if err := s.db.QueryRow(t.Context(), sql).Scan(&text); err != nil {
			t.Fatal(err)
		}
		return text
	}
	s.exec("UPDATE pilot_settings SET answer_lookups=1, sub_session_lookups=1")

	// A place's question.
	from := len(sent())
	script(scripted("tool_use", look), done)
	ask("what is TST-1?")
	posted()
	budgeted("a place", from, any)

	// The web chat.
	var chat struct{ ID string }
	if err := json.Unmarshal([]byte(s.call("member", "POST", "/pilot/sessions", `{}`, 201)), &chat); err != nil {
		t.Fatal(err)
	}
	from = len(sent())
	script(scripted("tool_use", look), done)
	s.call("member", "POST", "/pilot/sessions/"+chat.ID+"/messages", `{"text":"what is TST-1?"}`, 200)
	budgeted("the web chat", from, any)

	// A comment, in its public part and its private one.
	from = len(sent())
	script(scripted("tool_use", look), done, done, done)
	item := one("SELECT w.id::text FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=1")
	raw, _ := json.Marshal(map[string]string{"body": askPilotText + "what is this?"})
	s.call("member", "POST", "/projects/TST/items/"+item+"/comments", string(raw), 201)
	for range 100 {
		if s.number("SELECT count(*) FROM pilot_replies WHERE request_id IS NULL AND answer_id IS NULL")+s.number("SELECT count(*) FROM pilot_requests WHERE status='running'") == 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	budgeted("a comment", from, any)

	// A collector, a sub session that the answer waits for: the lookups of a sub session are its budget.
	brief := `{"tasks":[{"question":"What is TST-1?","where":"TST-1","returns":"Its status","stop":"Once read"}]}`
	from = len(sent())
	script(scripted("tool_use", block{"tool", "collect", brief}), scripted("tool_use", look), scripted("end_turn", block{"text", "TST-1 is open.", ""}), done)
	ask("collect TST-1")
	posted()
	budgeted("a collector", from, func(prompt string) bool { return strings.Contains(prompt, "You are a collector") })
	// Its budget ended it, and it still returned what it found.
	if all := sent(); !strings.Contains(all[len(all)-1], `TST-1 is open.`) {
		t.Fatal("a collector whose budget ended returned nothing")
	}
	s.exec("UPDATE pilot_settings SET answer_lookups=15, sub_session_lookups=150")

	// A collector that reads more than its share of the window goes on: its older results are shortened.
	window := s.number("SELECT coalesce(context_window,0) FROM ai_models WHERE provider='anthropic' AND model='claude-opus-5-5'")
	s.exec("UPDATE ai_models SET context_window=10000 WHERE provider='anthropic' AND model='claude-opus-5-5'")
	defer s.exec("UPDATE ai_models SET context_window=nullif($1::integer,0) WHERE provider='anthropic' AND model='claude-opus-5-5'", window)
	guide := `{"id":"` + one("SELECT id::text FROM wiki_pages WHERE title='Release guide'") + `"}`
	read := block{"tool", "get_wiki_page", guide}
	brief = `{"tasks":[{"question":"What does the release guide say?","where":"The wiki page Release guide","returns":"Its steps","stop":"Once it is read"}]}`
	from = len(sent())
	script(scripted("tool_use", block{"tool", "collect", brief}), scripted("tool_use", read), scripted("tool_use", read), scripted("tool_use", read),
		scripted("end_turn", block{"text", "The guide ends with THE END.", ""}), done)
	ask("what does the release guide say?")
	if post := posted(); post.Answer.Text != "Done." {
		t.Fatalf("the answer: %+v", post.Answer)
	}
	all := sent()[from:]
	if !slices.ContainsFunc(all, func(prompt string) bool {
		return strings.Contains(prompt, "You are a collector") && strings.Contains(prompt, "[Shortened to save room") && strings.Contains(prompt, "the older lookup results of this answer were shortened")
	}) {
		t.Fatal("the collector's older results were not shortened")
	}
	if !strings.Contains(all[len(all)-1], "The guide ends with THE END.") {
		t.Fatal("the collector that read past its share returned nothing")
	}
	if n := s.number("SELECT count(*) FROM pilot_messages m JOIN pilot_sessions c ON c.id=m.session_id WHERE c.title LIKE 'Collect: What does the release guide%' AND m.content::text LIKE '%Shortened to save room%'"); n != 0 {
		t.Fatal("the saved session lost its results")
	}
}
