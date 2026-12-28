package slack

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/assistant"

	"github.com/google/uuid"
)

// A plan shows every step, and the controls of one step at a time.
func TestPlanShowsOneStepsControls(t *testing.T) {
	session, first, second := uuid.New(), uuid.New(), uuid.New()
	plan := []assistant.Step{{ID: first, Line: "Create TST-2 “Fix the login”", State: "applied", Direct: true},
		{ID: second, Line: "Change TST-1: priority", State: "open", Note: "Looks like TST-3."}, {ID: uuid.New(), Line: "Comment on TST-1", State: "waiting"}}
	blocks := planMessage("https://kam.test", session, assistant.Decided{Plan: plan}, uuid.Nil, true, time.Now())
	raw, _ := json.Marshal(blocks)
	for _, want := range []string{"Fix the login", "done by Pilot", "Looks like TST-3.", "Apply", "Dismiss", "/pilot?chat=" + session.String()} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the plan misses %q: %s", want, raw)
		}
	}
	if strings.Contains(string(raw), "Undo") || strings.Count(string(raw), `"type":"actions"`) != 1 || !strings.Contains(string(raw), second.String()) {
		t.Errorf("only the open step should have controls: %s", raw)
	}
	// With nothing open, the last step done can be undone.
	plan[1].State = "dismissed"
	raw, _ = json.Marshal(planMessage("https://kam.test", session, assistant.Decided{Plan: plan}, uuid.Nil, true, time.Now()))
	if !strings.Contains(string(raw), "Undo") || strings.Contains(string(raw), "Apply") {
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
