package assistant

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestSaysMoreIsRequiredOfPilotOnly(t *testing.T) {
	for _, name := range saysMoreTools {
		i := slices.IndexFunc(List, func(tool Tool) bool { return tool.Name == name })
		if i < 0 || !slices.Contains(List[i].Required, SaysMore) || List[i].Properties[SaysMore] == nil {
			t.Errorf("Pilot's %s does not require %s", name, SaysMore)
		}
	}
	for _, change := range ReminderChanges {
		if slices.Contains(change.Required, SaysMore) || change.Properties[SaysMore] != nil {
			t.Errorf("over MCP, %s asks for %s", change.Name, SaysMore)
		}
	}
	// The tool itself never reads it, and it refuses fields it does not know.
	input := withoutSaysMore("create_reminder", json.RawMessage(`{"body":"x","text_says_more":false}`))
	if string(input) != `{"body":"x"}` {
		t.Errorf("the flag reached the tool: %s", input)
	}
}

func TestOnlyRepeats(t *testing.T) {
	call := func(name, input string) Call { return Call{Name: name, Input: json.RawMessage(input)} }
	for _, c := range []struct {
		calls []Call
		want  bool
	}{
		{nil, false},
		{[]Call{call("search_items", `{"query":"x"}`)}, false},
		{[]Call{call("search_items", `{}`), call("suggest_changes", `{"do":true,"text_says_more":false}`)}, true},
		{[]Call{call("suggest_changes", `{"text_says_more":false}`), call("create_reminder", `{"text_says_more":false}`)}, true},
		{[]Call{call("suggest_changes", `{"text_says_more":false}`), call("create_reminder", `{"text_says_more":true}`)}, false},
		// A call that leaves it out keeps the text.
		{[]Call{call("suggest_new_items", `{"project":"ATL"}`)}, false},
	} {
		if got := OnlyRepeats(c.calls); got != c.want {
			t.Errorf("%v: %v, want %v", c.calls, got, c.want)
		}
	}
	saved := Message{Role: "assistant", Content: json.RawMessage(`[{"kind":"text","text":"Done."},{"kind":"call","id":"a","name":"suggest_changes","input":{"text_says_more":false}}]`)}
	if calls := CallsIn([]Message{{Role: "user", Content: json.RawMessage(`[]`)}, saved}); len(calls) != 1 || !OnlyRepeats(calls) {
		t.Errorf("the calls of a saved answer: %v", calls)
	}
}
