package database

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"kam/internal/contracts/assistant"
	"kam/internal/contracts/provider"
	"kam/internal/core/services"
)

var planPlace sync.Once

// testPilotPlan answers at a place with buttons: what the answer changes comes as its plan, and a press on a step
// comes back through the contract and goes through the same rules as a card on the web. An answer the place refuses
// stays in the session, marked as not posted.
func testPilotPlan(t *testing.T, s suggestionTest, script func(...string)) {
	posts, refuse := make(chan assistant.Post, 10), make(chan bool, 10)
	planPlace.Do(func() {
		assistant.Surfaces.Implement("planplace", assistant.Surface{Label: "Plan place", Shows: assistant.Shows{Buttons: true, Markup: "markdown"},
			Post: func(*provider.Plug) func(context.Context, assistant.Post) (json.RawMessage, error) {
				return func(_ context.Context, post assistant.Post) (json.RawMessage, error) {
					if len(refuse) > 0 && <-refuse {
						return nil, errors.New("the place is down")
					}
					posts <- post
					return nil, nil
				}
			}})
	})
	ctx := t.Context()
	pilot := services.New(&s.server).Pilot
	s.call("owner", "POST", "/projects/TST/ai", `{"mode":"propose"}`, 204)
	ask := func(text string) {
		t.Helper()
		run, err := pilot.Ask(ctx, assistant.Message{Asker: assistant.Asker{ID: s.owner, Name: "Casey"}, Text: text, Surface: "planplace", PlaceKey: "plans",
			Origin: json.RawMessage(`{}`), Ongoing: true})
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

	script(scripted("tool_use", block{"tool", "suggest_changes", `{"changes":[{"key":"TST-1","priority":"low"}]}`}), scripted("end_turn", block{"text", "Lower it?", ""}))
	ask("lower TST-1")
	post := posted()
	if len(post.Answer.Plan) != 1 || post.Answer.Plan[0].State != "open" || !strings.Contains(post.Answer.Plan[0].Line, "Change TST-1: priority") {
		t.Fatalf("the answer should carry its plan: %+v", post.Answer.Plan)
	}
	step := post.Answer.Plan[0].ID
	if _, err := pilot.Decide(ctx, s.member, assistant.Pressed{Session: post.Session, Step: step, Press: "apply"}); err == nil {
		t.Fatal("someone else pressed a step of the plan")
	}
	decided, err := pilot.Decide(ctx, s.owner, assistant.Pressed{Session: post.Session, Step: step, Press: "apply"})
	if err != nil || decided.Problem != "" || decided.Plan[0].State != "applied" {
		t.Fatalf("Apply did not apply: %+v %v", decided, err)
	}
	if n := s.number("SELECT count(*) FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=1 AND w.priority='low'"); n != 1 {
		t.Fatal("the change was not saved")
	}
	if decided, err = pilot.Decide(ctx, s.owner, assistant.Pressed{Session: post.Session, Step: step, Press: "apply"}); err != nil || decided.Problem == "" {
		t.Fatalf("a step applied twice: %+v %v", decided, err)
	}
	if decided, err = pilot.Decide(ctx, s.owner, assistant.Pressed{Session: post.Session, Step: step, Press: "undo"}); err != nil || decided.Plan[0].State != "undone" {
		t.Fatalf("Undo did not undo: %+v %v", decided, err)
	}

	// A place that refuses is not tried again when the team says so, and the answer says it was not posted.
	s.exec("UPDATE pilot_settings SET post_retry_minutes=0")
	refuse <- true
	script(scripted("end_turn", block{"text", "Fine.", ""}))
	ask("thanks")
	for range 100 {
		if s.number("SELECT count(*) FROM pilot_requests WHERE failure='The answer could not be posted there.' AND status='done'") == 1 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if n := s.number("SELECT count(*) FROM pilot_requests WHERE failure='The answer could not be posted there.' AND status='done'"); n != 1 {
		t.Fatal("an answer that was not posted is not marked")
	}
	s.exec("UPDATE pilot_settings SET post_retry_minutes=5")
}
