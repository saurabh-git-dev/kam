package database

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"kam/internal/contracts/assistant"
	"kam/internal/contracts/provider"
	"kam/internal/core/services"
)

var subPlace sync.Once

// testPilotSubs opens a sub session from a place: it works on its own, its result is posted where the person asked
// with no further model run, and its parent keeps it. The team's limits refuse more of them.
func testPilotSubs(t *testing.T, s suggestionTest, script func(...string), sent func() []string) {
	posts := make(chan assistant.Post, 10)
	subPlace.Do(func() {
		assistant.Surfaces.Implement("subplace", assistant.Surface{Label: "Sub place", Shows: assistant.Shows{Markup: "plain"},
			Post: func(*provider.Plug) func(context.Context, assistant.Post) (json.RawMessage, error) {
				return func(_ context.Context, post assistant.Post) (json.RawMessage, error) {
					posts <- post
					return nil, nil
				}
			}})
	})
	ctx := t.Context()
	pilot := services.New(&s.server).Pilot
	ask := func(text string) {
		t.Helper()
		run, err := pilot.Ask(ctx, assistant.Message{Asker: assistant.Asker{ID: s.member, Name: "Jordan"}, Text: text, Surface: "subplace", PlaceKey: "subs",
			Origin: json.RawMessage(`{"asked":"` + text + `"}`), Ongoing: true})
		if err != nil {
			t.Fatal(err)
		}
		run(ctx)
	}
	posted := func() assistant.Post {
		t.Helper()
		select {
		case post := <-posts:
			return post
		case <-time.After(10 * time.Second):
			t.Fatal("nothing was posted")
		}
		return assistant.Post{}
	}
	open := block{"tool", "open_sub_session", `{"task":"Go through every open item of TST"}`}
	// The parent and the sub session ask the model at the same time, so either may take either reply.
	script(scripted("tool_use", open), scripted("end_turn", block{"text", "Done.", ""}), scripted("end_turn", block{"text", "Done.", ""}))
	ask("go through TST on your own")
	first, second := posted(), posted()
	if first.Answer.After {
		first, second = second, first
	}
	if first.Answer.Text != "Done." || !second.Answer.After || second.Session != first.Session || !strings.Contains(second.Answer.Text, "finished:\n\nDone.") ||
		string(second.Origin) != `{"asked": "go through TST on your own"}` {
		t.Fatalf("the result should come after the answer, where it was asked: %+v / %+v %s", first.Answer, second.Answer, second.Origin)
	}
	parent := first.Session
	if n := s.number("SELECT count(*) FROM pilot_sessions WHERE parent_id=$1 AND surface='sub' AND person_id=$2 AND read_only", parent, s.member); n != 1 {
		t.Fatalf("%d sub sessions", n)
	}
	if n := s.number("SELECT count(*) FROM pilot_requests q JOIN pilot_sessions c ON c.id=q.session_id WHERE c.parent_id=$1 AND q.sub AND q.model_list='general' AND q.status='done'", parent); n != 1 {
		t.Fatalf("%d requests of the sub session", n)
	}
	if n := s.number("SELECT count(*) FROM pilot_messages WHERE session_id=$1 AND role='reference' AND text LIKE '%finished%'", parent); n != 1 {
		t.Fatal("the parent does not keep the result")
	}
	// Pilot Chat lists web chats only; Pilot Sessions lists the place's session with its sub session and their places.
	s.check(s.call("member", "GET", "/ai/chats", "", 200), false, parent.String())
	sessions := s.call("member", "GET", "/ai/chats?sessions=true", "", 200)
	s.check(sessions, true, parent.String(), `"place":"Sub place"`, `"place":"Sub sessions"`, `"parentId":"`+parent.String()+`"`)
	s.check(s.call("member", "GET", "/ai/chat-filters", "", 200), true, `"sessions":true`)
	// Admins see how sessions went, in counts only.
	numbers := s.call("owner", "GET", "/integrations/ai/numbers?days=7", "", 200)
	s.check(numbers, true, `{"topic":"session","name":"sub sessions","count":1}`, `{"topic":"place","name":"Sub place","count":1}`, `"topic":"lookup","name":"general"`)
	s.check(numbers, false, "Go through every open item")
	s.call("member", "GET", "/integrations/ai/numbers?days=7", "", 403)

	// The parent's next answer reads the result.
	script(scripted("end_turn", block{"text", "As found.", ""}))
	ask("what did it find?")
	posted()
	if all := sent(); !strings.Contains(all[len(all)-1], "finished:") {
		t.Fatal("the next answer did not read the result")
	}

	// The limits refuse.
	s.exec("UPDATE pilot_settings SET reasoning_at_once=0")
	script(scripted("tool_use", block{"tool", "open_sub_session", `{"task":"Think hard about TST","reasoning":true}`}), scripted("end_turn", block{"text", "No.", ""}))
	ask("think hard about it on your own")
	posted()
	if all := sent(); !strings.Contains(all[len(all)-1], "reasoning lookups already run") {
		t.Fatal("the limit of reasoning lookups did not refuse")
	}
	s.exec("UPDATE pilot_settings SET sub_sessions=0")
	script(scripted("tool_use", open), scripted("end_turn", block{"text", "No.", ""}))
	ask("go through TST again")
	posted()
	if all := sent(); !strings.Contains(all[len(all)-1], "Sub sessions are turned off") {
		t.Fatal("sub sessions that are off still started")
	}
	s.exec("UPDATE pilot_settings SET sub_sessions=5,reasoning_at_once=3")
	testEmptyAnswers(t, s, script, sent, ask, posted)
	// A sub session goes with its parent.
	s.exec("DELETE FROM pilot_sessions WHERE id=$1", parent)
	if n := s.number("SELECT count(*) FROM pilot_sessions WHERE surface='sub'"); n != 0 {
		t.Fatal("the sub session stayed after its parent")
	}
}

// testEmptyAnswers asks once more after an answer that only looked things up and then said nothing, and ends it as
// failed with a reason, and as ended without an answer on its page, when it says nothing again.
func testEmptyAnswers(t *testing.T, s suggestionTest, script func(...string), sent func() []string, ask func(string), posted func() assistant.Post) {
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
	if n := s.number("SELECT count(*) FROM pilot_requests WHERE session_id=$1 AND status='failed'", post.Session); n != 1 {
		t.Fatalf("%d failed requests", n)
	}
	numbers := s.call("owner", "GET", "/integrations/ai/numbers?days=7", "", 200)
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
	s.check(s.call("member", "GET", "/ai/chats/"+post.Session.String(), "", 200), false, `"role":"note"`)
}
