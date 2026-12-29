package assistant

import (
	"context"
	"encoding/json"
	"slices"
)

// The main model says what kind of question it was asked, with its first step, so that the team can see where Pilot
// spends its time. The person never sees it.

// QuestionKinds are the kinds a question can be.
var QuestionKinds = []string{"greeting", "lookup", "list", "change", "reminder", "earlier", "investigation", "planning"}

const kindTool = "question_kind"

var questionKind = Tool{Name: kindTool, Description: "Say what kind of question this is, once, together with your first other tool call. The person does not see it. greeting: thanks or small talk; lookup: one item or fact; list: several items by a filter; change: work to create or change; reminder: a reminder or a memory; earlier: what was said or found before; investigation: much reading across items, history or code; planning: a plan or a judgement on a hard question.",
	Properties: map[string]any{"kind": map[string]any{"type": "string", "enum": QuestionKinds}}, Required: []string{"kind"}, run: setKind}

func setKind(_ context.Context, _ Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Kind string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if !slices.Contains(QuestionKinds, input.Kind) {
		return "", inputError("Give one of the kinds listed.")
	}
	if who.Kind != nil {
		who.Kind(input.Kind)
	}
	return "Noted.", nil
}

// Quiet reports whether a tool call is bookkeeping: it is not shown as a step and does not count as a lookup.
func Quiet(name string) bool { return name == kindTool }
