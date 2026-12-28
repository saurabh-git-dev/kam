package pilot

import (
	"testing"

	"kam/internal/core/pilot/assistant"
	"kam/internal/platform/product"
)

// A step names its work item and says each change with its values, and long text by its first words.
func TestStepLine(t *testing.T) {
	for _, c := range []struct {
		kind, item, title string
		fields            []assistant.Field
		line, details     string
	}{
		{"update_item", "TST-3", "Login page", []assistant.Field{{Name: "priority", Old: "none", New: "high"}, {Name: "state", Old: "a", New: "b", OldText: "Todo", NewText: "In Progress"}},
			"TST-3 · Login page", "Priority: None → High · State: Todo → In Progress"},
		{"create_item", "", "", []assistant.Field{{Name: "title", New: "Dark mode"}, {Name: "state", New: "b", NewText: "Backlog"}}, "New item in Test work · Dark mode", "State: Backlog"},
		{"create_item", "TST-9", "Dark mode", []assistant.Field{{Name: "title", New: "Dark mode"}}, "New item TST-9 · Dark mode", ""},
		{"update_item", "TST-3", "Login page", []assistant.Field{{Name: "state", Old: "a", New: "b", NewText: "Done", Optional: true}, {Name: "comment", New: "It works"}},
			"TST-3 · Login page", "Comment: “It works” · 1 more option in " + product.Name},
		{"comment", "TST-3", "Login page", []assistant.Field{{Name: "comment", New: "It works\nnow, on every browser that we checked this week and the one before."}},
			"TST-3 · Login page", "Comment: “It works now, on every browser that we checked this week an…”"},
	} {
		line, details := stepLine(c.kind, "Test work", c.item, c.title, c.fields)
		if line != c.line || details != c.details {
			t.Errorf("%s %s: got %q and %q, want %q and %q", c.kind, c.item, line, details, c.line, c.details)
		}
	}
}
