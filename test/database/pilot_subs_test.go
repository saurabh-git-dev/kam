package database

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/contracts/provider"
	"kam/internal/core/services"

	"github.com/google/uuid"
)

var subPlace sync.Once

// testPilotSubs opens a sub session from a place: it works on its own, its result is posted where the person asked
// with no further model run, and its parent keeps it. The team's limits refuse more of them.
func testPilotSubs(t *testing.T, s suggestionTest, script func(...string), sent func() []string) {
	posts := make(chan pilotpoint.Post, 10)
	subPlace.Do(func() {
		pilotpoint.Surfaces.Implement("subplace", pilotpoint.Surface{Label: "Sub place", Shows: pilotpoint.Shows{Markup: "plain"},
			Post: func(*provider.Plug) func(context.Context, pilotpoint.Post) (json.RawMessage, error) {
				return func(_ context.Context, post pilotpoint.Post) (json.RawMessage, error) {
					posts <- post
					return nil, nil
				}
			}})
	})
	ctx := t.Context()
	pilot := services.New(&s.server).Pilot
	askAt := func(place, text string) {
		t.Helper()
		run, err := pilot.Ask(ctx, pilotpoint.Message{Asker: pilotpoint.Asker{ID: s.member, Name: "Jordan"}, Text: text, Surface: "subplace", PlaceKey: place,
			Origin: json.RawMessage(`{"asked":"` + text + `"}`), Ongoing: true})
		if err != nil {
			t.Fatal(err)
		}
		run(ctx)
	}
	ask := func(text string) { t.Helper(); askAt("subs", text) }
	posted := func() pilotpoint.Post {
		t.Helper()
		select {
		case post := <-posts:
			return post
		case <-time.After(10 * time.Second):
			t.Fatal("nothing was posted")
		}
		return pilotpoint.Post{}
	}
	open := block{"tool", "open_sub_session", `{"task":"Go through every open item of TST"}`}
	// The parent and the sub session ask the model at the same time, so either may take either reply.
	script(scripted("tool_use", open), scripted("end_turn", block{"text", "Done.", ""}), scripted("end_turn", block{"text", "Done.", ""}))
	ask("go through TST on your own")
	first, second := posted(), posted()
	if first.Answer.After {
		first, second = second, first
	}
	if first.Answer.Text != "Done." || !second.Answer.After || second.Session != first.Session || second.Answer.Text != "Done." ||
		string(second.Origin) != `{"asked": "go through TST on your own"}` {
		t.Fatalf("the result should come after the answer, where it was asked: %+v / %+v %s", first.Answer, second.Answer, second.Origin)
	}
	parent := first.Session
	if n := s.number("SELECT count(*) FROM pilot_sessions WHERE parent_id=$1 AND surface='sub' AND person_id=$2 AND read_only", parent, s.member); n != 1 {
		t.Fatalf("%d sub sessions", n)
	}
	if n := s.number("SELECT count(*) FROM pilot_requests q JOIN pilot_sessions c ON c.id=q.session_id WHERE c.parent_id=$1 AND q.sub AND q.model_list='main' AND q.status='done'", parent); n != 1 {
		t.Fatalf("%d requests of the sub session", n)
	}
	if n := s.number("SELECT count(*) FROM pilot_messages WHERE session_id=$1 AND role='reference' AND text LIKE '%finished%'", parent); n != 1 {
		t.Fatal("the parent does not keep the result")
	}
	// Pilot Chat lists web chats only; Pilot Sessions lists the place's session with its sub session and their places.
	s.check(s.call("member", "GET", "/pilot/sessions", "", 200), false, parent.String())
	sessions := s.call("member", "GET", "/pilot/sessions?sessions=true", "", 200)
	s.check(sessions, true, parent.String(), `"place":"Sub place"`, `"place":"Sub sessions"`, `"parentId":"`+parent.String()+`"`)
	s.check(s.call("member", "GET", "/pilot/session-filters", "", 200), true, `"sessions":true`, `{"surface":"subplace","place":"Sub place"}`)
	// The page shows the sub session as itself: the step that started it names it, its result is tied to it, and
	// its own page says what it was told, how it stands and which session opened it. Nobody else reads any of it.
	sub := one(t, s, "SELECT id::text FROM pilot_sessions WHERE parent_id=$1", parent)
	s.check(s.call("member", "GET", "/pilot/sessions/"+parent.String(), "", 200), true, `"text":"Started a sub session","sub":"`+sub+`"`, `"parts":[{"text":"Done."}]`, `"sub":"`+sub+`"}`, `"state":"done"`, `"elsewhere":true`)
	s.check(s.call("member", "GET", "/pilot/sessions/"+parent.String()+"/subs", "", 200), true, `"id":"`+sub+`","title":"Go through every open item of TST","kind":"sub","state":"done","failure":""`, `"resultStart":"Done."`)
	s.check(s.call("member", "GET", "/pilot/sessions/"+sub, "", 200), true, `"parent":{"id":"`+parent.String()+`"`, `"task":"Go through every open item of TST"`, `"kind":"sub","state":"done"`, `"elsewhere":false`)
	s.check(s.call("member", "GET", "/pilot/sessions?sessions=true&surface=subplace", "", 200), true, sub, `"state":"done"`, `"kind":"sub"`)
	s.check(s.call("member", "GET", "/pilot/sessions?sessions=true&surface=slack", "", 200), false, sub)
	s.check(s.call("member", "GET", "/pilot/sessions?sessions=true&attention=true", "", 200), false, sub)
	s.call("owner", "GET", "/pilot/sessions/"+parent.String()+"/subs", "", 404)
	s.call("owner", "POST", "/pilot/sessions/"+sub+"/again", "", 404)
	// Only what ended badly runs again.
	s.call("member", "POST", "/pilot/sessions/"+sub+"/again", "", 409)
	s.call("member", "POST", "/pilot/sessions/"+parent.String()+"/again", "", 409)
	// Admins see how sessions went, in counts only.
	numbers := s.call("owner", "GET", "/pilot/settings/numbers?days=7", "", 200)
	s.check(numbers, true, `{"topic":"session","name":"sub sessions","count":1}`, `{"topic":"place","name":"Sub place","count":1}`, `"topic":"lookup","name":"main"`)
	s.check(numbers, false, "Go through every open item")
	s.call("member", "GET", "/pilot/settings/numbers?days=7", "", 403)

	testPersonSubs(t, s, script, sent, askAt, posted, parent)

	// The parent's next answer reads the result.
	script(scripted("end_turn", block{"text", "As found.", ""}))
	ask("what did it find?")
	posted()
	if all := sent(); !strings.Contains(all[len(all)-1], "finished:") {
		t.Fatal("the next answer did not read the result")
	}

	// The limits refuse.
	s.exec("UPDATE pilot_settings SET sub_sessions=0")
	script(scripted("tool_use", open), scripted("end_turn", block{"text", "No.", ""}))
	ask("go through TST again")
	posted()
	if all := sent(); !strings.Contains(all[len(all)-1], "Sub sessions are turned off") {
		t.Fatal("sub sessions that are off still started")
	}
	s.exec("UPDATE pilot_settings SET sub_sessions=5")
	testEmptyAnswers(t, s, script, sent, ask, posted)
	testCollect(t, s, script, sent, ask, posted)
	testAdvisor(t, s, script, sent, ask, posted)
	testBasics(t, s, script, sent, ask, posted)
	testEndResult(t, s, script, ask, posted, posts)
	// A sub session goes with its parent.
	s.exec("DELETE FROM pilot_sessions WHERE id=$1", parent)
	if n := s.number("SELECT count(*) FROM pilot_sessions WHERE surface='sub' AND title='Go through every open item of TST'"); n != 0 {
		t.Fatal("the sub session stayed after its parent")
	}
}

// one reads one text from the database.
func one(t *testing.T, s suggestionTest, query string, args ...any) (text string) {
	t.Helper()
	if err := s.db.QueryRow(t.Context(), query, args...).Scan(&text); err != nil {
		t.Fatal(err)
	}
	return text
}

// testEmptyAnswers asks once more after an answer that only looked things up and then said nothing, and ends it as
// failed with a reason, and as ended without an answer on its page, when it says nothing again.
func testEmptyAnswers(t *testing.T, s suggestionTest, script func(...string), sent func() []string, ask func(string), posted func() pilotpoint.Post) {
	look := block{"tool", "get_item", `{"key":"TST-1"}`}
	script(scripted("tool_use", look), scripted("end_turn"), scripted("end_turn", block{"text", "Found it.", ""}))
	ask("look at TST-1")
	if post := posted(); post.Answer.Failed || post.Answer.Text != "Found it." {
		t.Fatalf("the findings should be the answer: %+v", post.Answer)
	}
	if all := sent(); !strings.Contains(all[len(all)-1], "Your last reply had no words") || strings.Contains(all[len(all)-2], "Your last reply had no words") {
		t.Fatal("the empty answer was not asked once more")
	}
	script(scripted("tool_use", look), scripted("end_turn"), scripted("end_turn"))
	ask("look at TST-1 again")
	post := posted()
	if !post.Answer.Failed || !strings.Contains(post.Answer.Text, "ended without an answer") {
		t.Fatalf("a second empty answer should fail with its reason: %+v", post.Answer)
	}
	if n := s.number("SELECT count(*) FROM pilot_messages WHERE session_id=$1 AND ending='empty'", post.Session); n != 1 {
		t.Fatalf("%d messages say that the answer ended empty", n)
	}
	// Its page and the list say so, and it is among what needs attention.
	s.check(s.call("member", "GET", "/pilot/sessions/"+post.Session.String(), "", 200), true, `"state":"empty"`)
	s.check(s.call("member", "GET", "/pilot/sessions?sessions=true&attention=true", "", 200), true, post.Session.String(), `"state":"empty"`)
	if n := s.number("SELECT count(*) FROM pilot_requests WHERE session_id=$1 AND status='failed'", post.Session); n != 1 {
		t.Fatalf("%d failed requests", n)
	}
	numbers := s.call("owner", "GET", "/pilot/settings/numbers?days=7", "", 200)
	s.check(numbers, true, `{"topic":"answer","name":"empty","count":1}`)

	// A session keeps notes; an answer that ends empty has them as its result, and the model reads them back.
	script(scripted("tool_use", look, block{"tool", "save_note", `{"text":"TST-1 is late, from get_item"}`}), scripted("end_turn"), scripted("end_turn"))
	ask("is TST-1 late?")
	post = posted()
	if post.Answer.Failed || !strings.Contains(post.Answer.Text, "notes kept on the way:\n\n- TST-1 is late, from get_item") {
		t.Fatalf("the notes should be the answer: %+v", post.Answer)
	}
	if n := s.number("SELECT count(*) FROM pilot_messages WHERE session_id=$1 AND role='note'", post.Session); n != 1 {
		t.Fatalf("%d notes", n)
	}
	script(scripted("tool_use", block{"tool", "list_notes", `{}`}), scripted("end_turn", block{"text", "Late.", ""}))
	ask("what did you note?")
	posted()
	if all := sent(); !strings.Contains(all[len(all)-1], "- TST-1 is late, from get_item") || strings.Contains(all[len(all)-2], `"role":"note"`) {
		t.Fatal("the notes were not read back, or went to the model as a message")
	}
	s.check(s.call("member", "GET", "/pilot/sessions/"+post.Session.String(), "", 200), false, `"role":"note"`)
}

// testPersonSubs uses a sub session from another conversation of the person at a place near: the nearby context
// names it, and it can be listed, checked, read and retried with a narrower task, never the same one.
func testPersonSubs(t *testing.T, s suggestionTest, script func(...string), sent func() []string, askAt func(string, string), posted func() pilotpoint.Post, parent uuid.UUID) {
	var sub string
	if err := s.db.QueryRow(t.Context(), "SELECT id::text FROM pilot_sessions WHERE parent_id=$1", parent).Scan(&sub); err != nil {
		t.Fatal(err)
	}
	// The sub session is freed right after its result is posted.
	for range 50 {
		if s.number("SELECT count(*) FROM pilot_sessions WHERE id=$1 AND working_until>now()", sub) == 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	script(scripted("tool_use", block{"tool", "list_sub_sessions", `{}`}, block{"tool", "check_sub_session", `{"session":"` + sub + `"}`},
		block{"tool", "read_sub_session", `{"session":"` + sub + `"}`}), scripted("end_turn", block{"text", "It is done.", ""}))
	askAt("subs/other", "how is the sub session I started?")
	posted()
	all := sent()
	if first := all[len(all)-2]; !strings.Contains(first, "Sub sessions it started (ID · state · task): "+sub+" · done · Go through every open item of TST") {
		t.Fatalf("the nearby context does not name the sub session: %s", first)
	}
	if last := all[len(all)-1]; !strings.Contains(last, sub+" · done · ") || !strings.Contains(last, "It is done. Another conversation of the person started it.") ||
		!strings.Contains(last, "Told: Go through every open item of TST") {
		t.Fatalf("the sub session was not listed, checked and read: %s", last)
	}
	script(scripted("tool_use", block{"tool", "retry_sub_session", `{"session":"` + sub + `","task":"Go through every open item of TST"}`}), scripted("end_turn", block{"text", "No.", ""}))
	askAt("subs/other", "try it again")
	posted()
	if all := sent(); !strings.Contains(all[len(all)-1], "That is the same task") {
		t.Fatal("a retry with the same task was not refused")
	}
	script(scripted("tool_use", block{"tool", "retry_sub_session", `{"session":"` + sub + `","task":"Go through the open bugs of TST"}`}),
		scripted("end_turn", block{"text", "Done.", ""}), scripted("end_turn", block{"text", "Done.", ""}))
	askAt("subs/other", "try only the bugs")
	posted()
	posted()
	if n := s.number("SELECT count(*) FROM pilot_sessions c JOIN pilot_sessions p ON p.id=c.parent_id WHERE p.place_key='subs/other' AND c.title='Go through the open bugs of TST'"); n != 1 {
		t.Fatalf("%d retried sub sessions in this conversation", n)
	}

	// A conversation that goes on and fills its share of the model's window goes on in a new session, with the end
	// of the old one and its notes.
	window := s.number("SELECT coalesce(context_window,0) FROM ai_models WHERE provider='anthropic' AND model='claude-opus-5-5'")
	s.exec("UPDATE ai_models SET context_window=1000 WHERE provider='anthropic' AND model='claude-opus-5-5'")
	defer s.exec("UPDATE ai_models SET context_window=nullif($1::integer,0) WHERE provider='anthropic' AND model='claude-opus-5-5'", window)
	s.exec("UPDATE pilot_sessions SET context_tokens=1000 WHERE place_key='subs/other'")
	s.exec("INSERT INTO pilot_messages(session_id,role,content,text) SELECT id,'note','[]','The bugs are in TST' FROM pilot_sessions WHERE place_key='subs/other'")
	script(scripted("end_turn", block{"text", "Going on.", ""}))
	askAt("subs/other", "and now?")
	posted()
	if n := s.number("SELECT count(*) FROM pilot_sessions WHERE place_key='subs/other' AND parent_id IS NULL"); n != 2 {
		t.Fatalf("%d sessions at the place", n)
	}
	if all := sent(); !strings.Contains(all[len(all)-1], "This conversation goes on from session") || !strings.Contains(all[len(all)-1], "try only the bugs") ||
		!strings.Contains(all[len(all)-1], "- The bugs are in TST") {
		t.Fatalf("the new session did not take the old one along: %s", all[len(all)-1])
	}
}

// testCollect sends collectors from an answer, which waits for their findings: they only read, ask the collector
// list, and the same brief is not sent twice in one answer.
func testCollect(t *testing.T, s suggestionTest, script func(...string), sent func() []string, ask func(string), posted func() pilotpoint.Post) {
	brief := `{"question":"Which open items of TST are late?","where":"Project TST","returns":"Keys with due dates, and what was not checked","stop":"Once every open item is read"}`
	other := `{"question":"Which items of TST wait for a review?","where":"Project TST","returns":"Keys, and what was not checked","stop":"Once every open item is read"}`
	// One collector: the answer waits, so the next replies are the collector's, in order.
	script(scripted("tool_use", block{"tool", "collect", `{"tasks":[` + brief + `]}`}),
		scripted("tool_use", block{"tool", "create_reminder", `{"kind":"note","title":"x","schedule":{"kind":"once","at":"2027-01-01T08:00:00Z"},"text_says_more":false}`}),
		scripted("end_turn", block{"text", "TST-1 is late.", ""}),
		scripted("tool_use", block{"tool", "collect", `{"tasks":[` + brief + `]}`}),
		scripted("end_turn", block{"text", "One item is late.", ""}))
	ask("which TST items are late?")
	if post := posted(); post.Answer.Text != "One item is late." {
		t.Fatalf("the answer: %+v", post.Answer)
	}
	all := sent()
	all = all[len(all)-5:]
	if collector := all[1]; !strings.Contains(collector, "You are a collector") || !strings.Contains(collector, "Question: Which open items of TST are late?") {
		t.Fatalf("the collector was not told its brief: %s", collector)
	}
	if !strings.Contains(all[2], "A collector only reads") {
		t.Fatal("a collector made a change")
	}
	if !strings.Contains(all[3], "Collector 1 · sub session ") || !strings.Contains(all[3], ` · Which open items of TST are late?\n\nTST-1 is late.`) {
		t.Fatalf("the findings did not come back in the answer: %s", all[3])
	}
	if !strings.Contains(all[4], "A collector had that brief already") {
		t.Fatal("the same brief was sent again")
	}
	if n := s.number("SELECT count(*) FROM pilot_requests q JOIN pilot_sessions c ON c.id=q.session_id WHERE q.model_list='collector' AND c.title LIKE 'Collect: %' AND q.status='done'"); n != 1 {
		t.Fatalf("%d collector requests", n)
	}
	if n := s.number("SELECT count(*) FROM reminders WHERE title='x'"); n != 0 {
		t.Fatal("the collector's reminder was made")
	}
	// Two at once: they share the replies, so both get the same.
	script(scripted("tool_use", block{"tool", "collect", `{"tasks":[` + brief + `,` + other + `]}`}),
		scripted("end_turn", block{"text", "Found.", ""}), scripted("end_turn", block{"text", "Found.", ""}), scripted("end_turn", block{"text", "Found.", ""}))
	ask("late or in review?")
	posted()
	if all := sent(); !strings.Contains(all[len(all)-1], ` · Which items of TST wait for a review?\n\nFound.`) {
		t.Fatalf("both collectors should report: %s", all[len(all)-1])
	}
	// The page shows each collector as itself: the step names their sub sessions, and the list says how each stands.
	parent := one(t, s, "SELECT c.parent_id::text FROM pilot_sessions c WHERE c.title LIKE 'Collect: Which items of TST wait%' ORDER BY c.created_at DESC LIMIT 1")
	collector := one(t, s, "SELECT c.id::text FROM pilot_sessions c WHERE c.title LIKE 'Collect: Which items of TST wait%' ORDER BY c.created_at DESC LIMIT 1")
	s.check(s.call("member", "GET", "/pilot/sessions/"+parent, "", 200), true, `"text":"Sent collectors"`, `"subs":["`, collector)
	s.check(s.call("member", "GET", "/pilot/sessions/"+parent+"/subs", "", 200), true, `"id":"`+collector+`","title":"Collect: Which items of TST wait for a review?","kind":"collector","state":"done"`, `"role":"collector"`, `"resultStart":"Found."`)
	s.call("member", "POST", "/pilot/sessions/"+collector+"/again", "", 409)
}

// testAdvisor asks the advisor list once, without tools, and the answer goes on with its advice. The team limits how
// many questions to it wait at once, and without an advisor list it is not asked.
func testAdvisor(t *testing.T, s suggestionTest, script func(...string), sent func() []string, ask func(string), posted func() pilotpoint.Post) {
	advise := block{"tool", "ask_advisor", `{"question":"Should TST ship this week?","findings":"TST-1 is late; TST-2 is done."}`}
	advice := `{"id":"msg_9","type":"message","role":"assistant","model":"claude-opus-5-5","stop_reason":"end_turn","content":[{"type":"text","text":"Wait for TST-1."}],"usage":{"input_tokens":50,"output_tokens":5,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}`
	kind := block{"tool", "question_kind", `{"kind":"planning"}`}
	script(scripted("tool_use", kind, advise), advice, scripted("end_turn", block{"text", "Not yet: TST-1 is late.", ""}))
	ask("should TST ship this week?")
	if post := posted(); post.Answer.Text != "Not yet: TST-1 is late." {
		t.Fatalf("the answer: %+v", post.Answer)
	}
	all := sent()
	if asked := all[len(all)-2]; !strings.Contains(asked, "You advise Pilot") || !strings.Contains(asked, "TST-1 is late; TST-2 is done.") || strings.Contains(asked, `"tools"`) {
		t.Fatalf("the advisor was not asked alone, without tools: %s", asked)
	}
	if !strings.Contains(all[len(all)-1], "The advisor's answer:") || !strings.Contains(all[len(all)-1], "Wait for TST-1.") {
		t.Fatal("the advice did not come back")
	}
	if n := s.number("SELECT count(*) FROM pilot_requests WHERE model_list='advisor' AND kind='advice' AND status='done'"); n != 1 {
		t.Fatalf("%d requests to the advisor", n)
	}
	// The kind is kept, not shown, and not a lookup; the numbers count it with the roles.
	if n := s.number("SELECT count(*) FROM pilot_requests WHERE question_kind='planning' AND model_list='main'"); n != 1 {
		t.Fatalf("%d questions kept as planning", n)
	}
	s.check(s.call("owner", "GET", "/pilot/settings/numbers?days=7", "", 200), true, `"kind":"question","name":"planning","requests":1`, `"kind":"role","name":"advisor","requests":1`)
	// Once the helpers of a question used the tokens it may take, none is asked any more.
	s.exec("UPDATE pilot_settings SET helper_tokens=0")
	script(scripted("tool_use", advise), scripted("end_turn", block{"text", "Myself.", ""}))
	ask("and with no tokens left?")
	posted()
	if all := sent(); !strings.Contains(all[len(all)-1], "used the tokens this question may take") {
		t.Fatal("the ceiling did not refuse")
	}
	s.exec("UPDATE pilot_settings SET helper_tokens=2000000")
	s.exec("UPDATE pilot_settings SET advisor_at_once=0")
	script(scripted("tool_use", advise), scripted("end_turn", block{"text", "Myself.", ""}))
	ask("and now?")
	posted()
	if all := sent(); !strings.Contains(all[len(all)-1], "questions to the advisor already wait") {
		t.Fatal("the limit did not refuse")
	}
	s.exec("UPDATE pilot_settings SET advisor_at_once=3")
	s.exec("DELETE FROM pilot_task_models WHERE task='advisor'")
	defer s.exec(`INSERT INTO pilot_task_models(task,model_id,effort,rank) SELECT 'advisor',id,'low',1 FROM ai_models WHERE provider='anthropic' AND model='claude-opus-5-5'`)
	script(scripted("tool_use", advise), scripted("end_turn", block{"text", "Myself.", ""}))
	ask("and without one?")
	posted()
	if all := sent(); !strings.Contains(all[len(all)-1], "No advisor model is set") {
		t.Fatal("an advisor was asked without a list")
	}
}

// testEndResult asks for two sub sessions in one message, at a place that shows only the end result: it gets one
// message once both have ended, with what each found under its task and no word of sub sessions.
func testEndResult(t *testing.T, s suggestionTest, script func(...string), ask func(string), posted func() pilotpoint.Post, posts chan pilotpoint.Post) {
	two := []block{{"tool", "open_sub_session", `{"task":"Count the open bugs","name":"Open bugs"}`}, {"tool", "open_sub_session", `{"task":"Count the late items"}`}}
	found := scripted("end_turn", block{"text", "Found.", ""})
	script(scripted("tool_use", two...), found, found, found)
	ask("count the bugs and the late items on your own")
	first, second := posted(), posted()
	if first.Answer.After {
		first, second = second, first
	}
	want := "**Open bugs**\n\nFound.\n\n**Count the late items**\n\nFound."
	if first.Answer.Text != "Found." || !second.Answer.After || second.Answer.Failed || second.Answer.Progress || second.Answer.Text != want ||
		string(second.Origin) != `{"asked": "count the bugs and the late items on your own"}` {
		t.Fatalf("two sub sessions should end in one message, where it was asked: %+v / %+v %s", first.Answer, second.Answer, second.Origin)
	}
	select {
	case more := <-posts:
		t.Fatalf("the place heard more than the end result: %+v", more.Answer)
	case <-time.After(time.Second):
	}
	if n := s.number(`SELECT count(*) FROM pilot_requests q JOIN pilot_sessions c ON c.id=q.session_id
	 WHERE c.title IN ('Open bugs','Count the late items') AND q.delivered='{"together":true}'`); n != 2 {
		t.Fatalf("%d results marked as posted", n)
	}
}
