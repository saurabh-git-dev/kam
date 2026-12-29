package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/contracts/provider"
	"kam/internal/core/services"
)

var planPlace sync.Once

// testPilotPlan answers at a place with buttons: what the answer changes comes as its plan, and a press on a step
// comes back through the contract and goes through the same rules as a card on the web. An answer the place refuses
// stays in the session, marked as not posted.
func testPilotPlan(t *testing.T, s suggestionTest, script func(...string)) {
	posts, refuse := make(chan pilotpoint.Post, 10), make(chan bool, 10)
	planPlace.Do(func() {
		pilotpoint.Surfaces.Implement("planplace", pilotpoint.Surface{Label: "Plan place", Shows: pilotpoint.Shows{Buttons: true, Markup: "markdown"},
			Post: func(*provider.Plug) func(context.Context, pilotpoint.Post) (json.RawMessage, error) {
				return func(_ context.Context, post pilotpoint.Post) (json.RawMessage, error) {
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
	s.call("owner", "POST", "/projects/TST/pilot", `{"mode":"propose"}`, 204)
	ask := func(text string) {
		t.Helper()
		run, err := pilot.Ask(ctx, pilotpoint.Message{Asker: pilotpoint.Asker{ID: s.owner, Name: "Casey"}, Text: text, Surface: "planplace", PlaceKey: "plans",
			Origin: json.RawMessage(`{}`), Ongoing: true})
		if err != nil {
			t.Fatal(err)
		}
		run(ctx)
	}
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

	script(scripted("tool_use", block{"tool", "suggest_changes", `{"changes":[{"key":"TST-1","priority":"low"}]}`}), scripted("end_turn", block{"text", "Lower it?", ""}))
	ask("lower TST-1")
	post := posted()
	if len(post.Answer.Plan) != 1 || post.Answer.Plan[0].State != "open" || post.Answer.Plan[0].Line != "TST-1 · My title" || post.Answer.Plan[0].Details != "Priority: Urgent → Low" {
		t.Fatalf("the answer should carry its plan: %+v", post.Answer.Plan)
	}
	if post.Answer.Plan[0].OnlySuggests != "TST work" || post.Answer.Number == 0 {
		t.Fatalf("a step that waits because the project lets Pilot only suggest should say so: %+v", post)
	}
	step := post.Answer.Plan[0].ID
	if _, err := pilot.Decide(ctx, s.member, pilotpoint.Pressed{Session: post.Session, Step: step, Press: "apply"}); err == nil {
		t.Fatal("someone else pressed a step of the plan")
	}
	decided, err := pilot.Decide(ctx, s.owner, pilotpoint.Pressed{Session: post.Session, Step: step, Press: "apply"})
	if err != nil || decided.Problem != "" || decided.Plan[0].State != "applied" {
		t.Fatalf("Apply did not apply: %+v %v", decided, err)
	}
	if n := s.number("SELECT count(*) FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=1 AND w.priority='low'"); n != 1 {
		t.Fatal("the change was not saved")
	}
	if decided, err = pilot.Decide(ctx, s.owner, pilotpoint.Pressed{Session: post.Session, Step: step, Press: "apply"}); err != nil || decided.Problem == "" {
		t.Fatalf("a step applied twice: %+v %v", decided, err)
	}
	if decided, err = pilot.Decide(ctx, s.owner, pilotpoint.Pressed{Session: post.Session, Step: step, Press: "undo"}); err != nil || decided.Plan[0].State != "undone" {
		t.Fatalf("Undo did not undo: %+v %v", decided, err)
	}

	testPilotActs(t, s, script, ask, posted)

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

// testPilotActs answers where the project lets Pilot act: a change the person named is done at once, and the answer is
// its steps alone, done, with Undo. What Pilot adds by itself waits unticked, and a change much like open work asks.
func testPilotActs(t *testing.T, s suggestionTest, script func(...string), ask func(string), posted func() pilotpoint.Post) {
	ctx := t.Context()
	pilot := services.New(&s.server).Pilot
	s.call("owner", "POST", "/projects/TST/pilot", `{"mode":"act"}`, 204)
	defer s.call("owner", "POST", "/projects/TST/pilot", `{"mode":"propose"}`, 204)
	script(scripted("tool_use", block{"tool", "suggest_changes", `{"do":true,"changes":[{"key":"TST-1","priority":"high"}]}`}), scripted("end_turn"))
	ask("set the priority of TST-1 to high")
	post := posted()
	if post.Answer.Text != "" || len(post.Answer.Plan) != 1 || post.Answer.Plan[0].State != "applied" || !post.Answer.Plan[0].Direct || post.Answer.Plan[0].OnlySuggests != "" {
		t.Fatalf("a clear change should be done at once, with no text around it: %+v", post.Answer)
	}
	if n := s.number("SELECT count(*) FROM work_items w JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=1 AND w.priority='high'"); n != 1 {
		t.Fatal("the change was not saved")
	}
	// The answer is given back as it is now, to draw it again, only to the person who asked.
	shown, err := pilot.Shown(ctx, s.owner, post.Session, post.Answer.Number)
	if err != nil || shown.Answer.Text != "" || len(shown.Answer.Plan) != 1 || shown.Answer.Asked != "set the priority of TST-1 to high" {
		t.Fatalf("the answer was not given back: %+v %v", shown.Answer, err)
	}
	if _, err := pilot.Shown(ctx, s.member, post.Session, post.Answer.Number); err == nil {
		t.Fatal("someone else read the answer")
	}
	// New work much like open work asks first, even here.
	script(scripted("tool_use", block{"tool", "suggest_new_items", `{"do":true,"project":"TST","items":[{"title":"My title"}]}`}), scripted("end_turn"))
	ask("create a work item in TST: My title")
	if plan := posted().Answer.Plan; len(plan) != 1 || plan[0].State != "open" || plan[0].Note == "" || plan[0].OnlySuggests != "" {
		t.Fatalf("similar work should ask, with why: %+v", plan)
	}
	// New work starts in the backlog, and in a to-do status when the message says how it will be done.
	for ready, title := range map[bool]string{false: "Rotate the export key", true: "Cache cart totals in Redis"} {
		script(scripted("tool_use", block{"tool", "suggest_new_items", fmt.Sprintf(`{"do":true,"project":"TST","items":[{"title":%q,"ready":%t}]}`, title, ready)}),
			scripted("end_turn"))
		ask("create a task: " + title)
		plan := posted().Answer.Plan
		group := map[bool]string{false: "backlog", true: "unstarted"}[ready]
		if len(plan) != 1 || plan[0].State != "applied" || !plan[0].Made || plan[0].Item == "" ||
			s.number("SELECT count(*) FROM work_items w JOIN project_states x ON x.id=w.state_id WHERE w.title=$1 AND x.state_group=$2", title, group) != 1 {
			t.Fatalf("new work should start in %s: %+v", group, plan)
		}
	}
	// The person's words are saved as the comment; the status Pilot added is offered, and taken whole when applied.
	script(scripted("tool_use", block{"tool", "suggest_changes", `{"do":true,"changes":[{"key":"TST-1","comment":"Checked today: it works now.","status":"Completed","optional":["status"]}]}`}),
		scripted("end_turn"))
	ask("TST-1 works now, I checked it today")
	post = posted()
	plan := post.Answer.Plan
	if len(plan) != 2 || plan[0].State != "applied" || plan[1].State != "open" || !plan[1].Offered || !strings.Contains(plan[1].Details, "Completed") {
		t.Fatalf("the comment should be done and the status offered: %+v", plan)
	}
	if n := s.number("SELECT count(*) FROM work_items w JOIN project_states x ON x.id=w.state_id JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=1 AND x.name='Completed'"); n != 0 {
		t.Fatal("the status Pilot only offered was saved")
	}
	decided, err := pilot.Decide(ctx, s.owner, pilotpoint.Pressed{Session: post.Session, Step: plan[1].ID, Press: "apply"})
	if err != nil || decided.Problem != "" || decided.Plan[1].State != "applied" {
		t.Fatalf("the offered status was not applied: %+v %v", decided, err)
	}
	// A report of how the work goes saves the person's words as a comment at once, and offers the status that fits,
	// unticked. Where its text only repeats the steps, the place shows the steps alone.
	report := "The gift card 500 fix is merged, it's waiting for review now."
	script(scripted("tool_use", block{"tool", "suggest_changes", `{"do":true,"text_says_more":false,"changes":[{"key":"TST-1","comment":"` + report + `","status":"Review","optional":["status"]}]}`}),
		scripted("end_turn", block{"text", "Saved your comment on TST-1.", ""}))
	ask("the gift card 500 fix in TST-1 is merged, it's waiting for review now")
	post = posted()
	plan = post.Answer.Plan
	if len(plan) != 2 || plan[0].State != "applied" || !strings.Contains(plan[0].Details, "gift card 500") || plan[1].State != "open" || !plan[1].Offered || !strings.Contains(plan[1].Details, "Review") {
		t.Fatalf("the report should be a comment, with the review status offered: %+v", plan)
	}
	if n := s.number("SELECT count(*) FROM work_items w JOIN project_states x ON x.id=w.state_id JOIN projects p ON p.id=w.project_id WHERE p.key='TST' AND w.number=1 AND x.name='Review'"); n != 0 {
		t.Fatal("the review status was saved without the person")
	}
	if post.Answer.Text != "" {
		t.Fatalf("the answer repeats its steps: %q", post.Answer.Text)
	}
	// Pilot names the work items its answer is about, which the place shows as themselves.
	script(scripted("tool_use", block{"tool", "show_items", `{"keys":["TST-1"],"total":3}`}), scripted("end_turn", block{"text", "3 items are open.", ""}))
	ask("which items are open?")
	if answer := posted().Answer; len(answer.Items) != 1 || answer.Items[0] != "TST-1" || answer.Total != 3 || answer.Text != "3 items are open." {
		t.Fatalf("the items were not named: %+v", answer)
	}
}
