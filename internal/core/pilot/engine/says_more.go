package engine

import (
	"encoding/json"
	"kam/internal/contracts/points/inference"
	"maps"
	"slices"
)

// SaysMore is the flag that Pilot gives with each tool that prepares or does a change, or makes or changes a
// reminder: whether the text of its answer says more than what the change or the reminder shows. Where the steps are
// shown with their own buttons, an answer whose every such call says no shows only them, which no wording of the
// rules made the model do every time.
const SaysMore = "text_says_more"

const saysMoreHelp = "Required. true only when the text you write in this answer also answers a question of the person, or says something this can't show, such as work that looks the same or why you could not do part of it. " +
	"false when your text would only tell what this prepares or does, such as that something was created, changed, commented on, moved or set, or when it runs."

// saysMoreTools are Pilot's tools that take the flag. Over MCP the same reminder tools take none.
var saysMoreTools = []string{"suggest_new_items", "suggest_changes", "suggest_move", "create_reminder", "edit_reminder", "remove_reminder", "restore_reminder"}

// withSaysMore gives Pilot's tools that change something the flag, as a required field.
func withSaysMore(tools []Tool) []Tool {
	out := slices.Clone(tools)
	for i, tool := range out {
		if !slices.Contains(saysMoreTools, tool.Name) {
			continue
		}
		tool.Properties = maps.Clone(tool.Properties)
		tool.Properties[SaysMore] = flag(saysMoreHelp)
		tool.Required = append(slices.Clone(tool.Required), SaysMore)
		out[i] = tool
	}
	return out
}

// withoutSaysMore is a call's input without the flag, which the tool itself does not read.
func withoutSaysMore(name string, input json.RawMessage) json.RawMessage {
	if !slices.Contains(saysMoreTools, name) {
		return input
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(input, &fields) != nil {
		return input
	}
	if _, ok := fields[SaysMore]; !ok {
		return input
	}
	delete(fields, SaysMore)
	out, err := json.Marshal(fields)
	if err != nil {
		return input
	}
	return out
}

// OnlyRepeats reports whether the text of an answer with these calls only repeats what its steps and reminders show:
// it has calls that take the flag, and each says no. A call that leaves it out keeps the text.
func OnlyRepeats(calls []Call) bool {
	flagged := false
	for _, call := range calls {
		if !slices.Contains(saysMoreTools, call.Name) {
			continue
		}
		var input map[string]json.RawMessage
		if json.Unmarshal(call.Input, &input) != nil || string(input[SaysMore]) != "false" {
			return false
		}
		flagged = true
	}
	return flagged
}

// CallsIn are the calls of these messages, such as those of one saved answer.
func CallsIn(messages []Message) []Call {
	var calls []Call
	for _, message := range messages {
		if message.Role != "assistant" {
			continue
		}
		blocks, err := inference.Unpack(message.Content)
		if err != nil {
			continue
		}
		for _, block := range blocks {
			if block.Kind == inference.KindCall {
				calls = append(calls, Call{ID: block.ID, Name: block.Name, Input: block.Input})
			}
		}
	}
	return calls
}
