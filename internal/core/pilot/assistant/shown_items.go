package assistant

import (
	"context"
	"encoding/json"
	"fmt"
)

// ShownItems are at most this many work items an answer shows; the rest are counted.
const ShownItems = 5

// showItems lets Pilot name the work items its answer is about, so that a place that can show them draws each as
// itself, with its buttons, instead of a list in words.
var showItems = Tool{Name: "show_items", Description: "Only where the context says work items can be shown. Show the work items your answer is about, such as the items that match a question like \"which items are overdue?\", each with its status and buttons. Give their keys in the order to show, at most 5, and the total when more match. Only items you looked up. Then write only one short line that says what they are, with the count once, such as \"Three items are in review.\"; don't list or describe the items. Not for a question about one item that needs explaining: answer that in words.",
	Properties: map[string]any{"keys": texts("Up to 5 work item keys, such as ATL-42"), "total": map[string]any{"type": "integer", "description": "How many items match in all, when more than the keys"}},
	Required:   []string{"keys"}, run: showKeys}

func showKeys(_ context.Context, _ Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		Keys  []string
		Total int
	}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if len(input.Keys) == 0 || len(input.Keys) > ShownItems {
		return "", inputError(fmt.Sprintf("Give 1 to %d keys.", ShownItems))
	}
	for _, key := range input.Keys {
		if !itemKey.MatchString(key) {
			return "", inputError(key + " is not a work item key.")
		}
	}
	if who.ShowItems == nil || who.Shared || who.Scheduled {
		return "This place can't show work items. Name them in your text.", nil
	}
	who.ShowItems(input.Keys, max(input.Total, len(input.Keys)))
	return "The person sees these work items under your answer, each with its status and buttons. Write one short line at most, with the count once, and don't list them.", nil
}
