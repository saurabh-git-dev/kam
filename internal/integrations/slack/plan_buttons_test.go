package slack

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/assistant"

	"github.com/google/uuid"
)

// A plan shows every step with what it does. The steps that wait are ticked checkboxes with one Apply and Dismiss.
func TestPlanShowsStepsToTick(t *testing.T) {
	session, first, second, third := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	plan := []assistant.Step{{ID: first, Line: "New item TST-2 · Fix the login", State: "applied", Direct: true},
		{ID: second, Line: "TST-1 · Login page", Details: "Priority: None → High", State: "open", Note: "Looks like TST-3."},
		{ID: third, Line: "New item in Test work · Dark mode", State: "open"}, {ID: uuid.New(), Line: "TST-1 · Login page", Details: "Comment: “Done”", State: "waiting"}}
	blocks := planMessage("https://kam.test", session, assistant.Decided{Plan: plan}, uuid.Nil, true, time.Now())
	raw, _ := json.Marshal(blocks)
	for _, want := range []string{"2 changes to confirm", "Fix the login", "Priority: None → High Looks like TST-3.", "Apply", "Dismiss", "/pilot?chat=" + session.String(),
		`"type":"checkboxes"`, `"initial_options"`, `"value":"` + third.String() + `"`, "Comment: “Done”"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the plan misses %q: %s", want, raw)
		}
	}
	// The two steps that wait are one group, and the buttons name the first of them, beside Undo for the step done.
	if !strings.Contains(string(raw), "Undo") || strings.Count(string(raw), `"type":"checkboxes"`) != 1 || strings.Count(string(raw), `"type":"actions"`) != 2 ||
		!strings.Contains(string(raw), `\"a\":\"`+second.String()) {
		t.Errorf("the open steps should be one group with one row of buttons: %s", raw)
	}
	// Ticks come back with the press, whatever block they are in.
	var state FormState
	if err := json.Unmarshal([]byte(`{"values":{"x":{"pilot_plan:pick":{"selected_options":[{"value":"`+third.String()+`"}]}},"y":{"other":{}}}}`), &state); err != nil {
		t.Fatal(err)
	}
	if got, has := ticked(state); !has || len(got) != 1 || got[0] != third {
		t.Errorf("the ticked step was not read: %v %v", got, has)
	}
	if _, has := ticked(FormState{}); has {
		t.Error("a plan without checkboxes was read as one with none ticked")
	}
	// With nothing open, the last step done can be undone.
	plan[1].State, plan[2].State = "dismissed", "dismissed"
	raw, _ = json.Marshal(planMessage("https://kam.test", session, assistant.Decided{Plan: plan}, uuid.Nil, true, time.Now()))
	if !strings.Contains(string(raw), "Undo") || strings.Contains(string(raw), "Apply") || strings.Contains(string(raw), "checkboxes") || strings.Contains(string(raw), "Undo all") {
		t.Errorf("the applied step should offer Undo: %s", raw)
	}
	// A press that did nothing says why, with what the person can do instead.
	decided := assistant.Decided{Plan: plan, Problem: "TST-1 has been changed since: comment by Casey.", Offer: "undo_anyway"}
	raw, _ = json.Marshal(planMessage("https://kam.test", session, decided, first, true, time.Now()))
	if !strings.Contains(string(raw), "changed since") || !strings.Contains(string(raw), "Undo anyway") {
		t.Errorf("the refusal and its offer are missing: %s", raw)
	}
	decided.Offer = "ask_again"
	raw, _ = json.Marshal(planMessage("https://kam.test", session, decided, first, false, time.Now()))
	if !strings.Contains(string(raw), "Ask Pilot again") || strings.Contains(string(raw), `"type":"actions"`) {
		t.Errorf("without buttons, the plan only says what to do: %s", raw)
	}
}

// Several steps done are taken back with one Undo all, the last first.
func TestUndoAll(t *testing.T) {
	session, first, second := uuid.New(), uuid.New(), uuid.New()
	plan := []assistant.Step{{ID: first, Line: "New item TST-2 · Plan look", State: "applied", Direct: true},
		{ID: second, Line: "TST-3 · Basket", Details: "Priority: None → High", State: "applied", Direct: true}}
	raw, _ := json.Marshal(planBlocks("https://kam.test", session, assistant.Decided{Plan: plan}, uuid.Nil, true, time.Now()))
	want := `\"all\":[\"` + second.String() + `\",\"` + first.String() + `\"]`
	if !strings.Contains(string(raw), "Undo all") || !strings.Contains(string(raw), want) || strings.Contains(string(raw), "to confirm") {
		t.Errorf("two steps done should offer Undo all, the last first: %s", raw)
	}
}

// What Pilot added by itself waits unticked beside what it did, and is not counted as a change to confirm.
func TestOfferedStepStartsUnticked(t *testing.T) {
	session, done, offered := uuid.New(), uuid.New(), uuid.New()
	plan := []assistant.Step{{ID: done, Line: "PCK-1 · Nightly export", Details: "Comment: “Works now.”", State: "applied", Direct: true},
		{ID: offered, Line: "PCK-1 · Nightly export", Details: "State: Backlog → Completed", State: "open", Offered: true}}
	raw, _ := json.Marshal(planBlocks("https://kam.test", session, assistant.Decided{Plan: plan}, uuid.Nil, true, time.Now()))
	if !strings.Contains(string(raw), "Also: PCK-1") || strings.Contains(string(raw), "initial_options") || strings.Contains(string(raw), "to confirm") ||
		!strings.Contains(string(raw), "Apply") || !strings.Contains(string(raw), `"Undo"`) {
		t.Errorf("the offer should wait unticked beside Undo: %s", raw)
	}
}
