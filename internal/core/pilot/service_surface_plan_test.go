package pilot

import (
	"testing"

	"kam/internal/core/pilot/engine"
	"kam/internal/platform/product"
)

// A step names its work item and says each change with its values, and long text by its first words.
func TestStepLine(t *testing.T) {
	for _, c := range []struct {
		kind, item, title string
		fields            []engine.Field
		line, details     string
	}{
		{"update_item", "TST-3", "Login page", []engine.Field{{Name: "priority", Old: "none", New: "high"}, {Name: "state", Old: "a", New: "b", OldText: "Todo", NewText: "In Progress"}},
			"TST-3 · Login page", "Priority: None → High · State: Todo → In Progress"},
		{"create_item", "", "", []engine.Field{{Name: "title", New: "Dark mode"}, {Name: "state", New: "b", NewText: "Backlog"}}, "New item in Test work · Dark mode", "State: Backlog"},
		{"create_item", "TST-9", "Dark mode", []engine.Field{{Name: "title", New: "Dark mode"}}, "New item TST-9 · Dark mode", ""},
		{"update_item", "TST-3", "Login page", []engine.Field{{Name: "state", Old: "a", New: "b", NewText: "Done", Optional: true}, {Name: "comment", New: "It works"}},
			"TST-3 · Login page", "Comment: “It works” · 1 more option in " + product.Name},
		{"comment", "TST-3", "Login page", []engine.Field{{Name: "comment", New: "It works\nnow, on every browser that we checked this week and the one before."}},
			"TST-3 · Login page", "Comment: “It works now, on every browser that we checked this week an…”"},
		// One owner in place of another is one change; one added or taken away says which.
		{"update_item", "TST-3", "Login page", []engine.Field{{Name: "assignee", Old: "max", OldText: "Max Member"}, {Name: "assignee", New: "nora", NewText: "Nora Shah"}},
			"TST-3 · Login page", "Assignee: Max Member → Nora Shah"},
		{"update_item", "TST-3", "Login page", []engine.Field{{Name: "assignee", New: "nora", NewText: "Nora Shah"}}, "TST-3 · Login page", "Assignee: + Nora Shah"},
		{"update_item", "TST-3", "Login page", []engine.Field{{Name: "assignee", Old: "max", OldText: "Max Member"}}, "TST-3 · Login page", "Assignee: − Max Member"},
		{"update_item", "TST-3", "Login page", []engine.Field{{Name: "label", Old: "a", OldText: "Bug"}, {Name: "label", Old: "b", OldText: "UI"}, {Name: "label", New: "c", NewText: "Docs"}},
			"TST-3 · Login page", "Label: − Bug · Label: − UI · Label: + Docs"},
		{"update_item", "TST-3", "Login page", []engine.Field{{Name: "relation", New: "a", NewText: "OPS-12", Relation: "blocked_by"}, {Name: "relation", New: "b", NewText: "TST-4", Relation: "related"},
			{Name: "relation", Old: "c", OldText: "TST-5", Relation: "blocks"}}, "TST-3 · Login page", "Blocked by OPS-12 · Related to TST-4 · − Blocks TST-5"},
		{"update_item", "TST-3", "Login page", []engine.Field{{Name: "relation", New: "a", NewText: "TST-4", Relation: "duplicate_of"}}, "TST-3 · Login page", "Duplicate of TST-4 (closes it with the Duplicate label)"},
	} {
		line, details := stepLine(c.kind, "Test work", c.item, c.title, c.fields)
		if line != c.line || details != c.details {
			t.Errorf("%s %s: got %q and %q, want %q and %q", c.kind, c.item, line, details, c.line, c.details)
		}
	}
}
