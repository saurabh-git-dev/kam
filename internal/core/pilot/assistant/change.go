package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Change is a tool that saves something at once. Only agents that a person connected have these, and that person decides
// which of them. Pilot has the tools in suggest.go instead, where the person decides about each change.
type Change struct {
	Tool
	// Right is what the person has to allow the app.
	Right string
	// Overwrites means that something that was there before can get lost.
	Overwrites bool
}

// Changes have the same fields and checks as Pilot's suggestions, so both follow the same rules.
var Changes = func() []Change {
	suggest := suggestTools()
	items, changes := suggest[0].Properties["items"], maps.Clone(suggest[1].Properties["changes"].(map[string]any))
	entry := maps.Clone(changes["items"].(map[string]any))
	fields := maps.Clone(entry["properties"].(map[string]any))
	delete(fields, "comment")
	delete(fields, "optional")
	entry["properties"], changes["items"] = fields, entry
	return []Change{
		{Right: "items.create", Name: "create_items", Description: "Create work items in a project. They are saved at once, in the name of the connected person. Search first, so that nothing is created twice.",
			Properties: map[string]any{"project": suggest[0].Properties["project"], "items": items}, Required: []string{"project", "items"}, run: createItems},
		{Right: "items.change", Overwrites: true, Name: "update_items", Description: "Change existing work items: title, description, status, priority, people, labels, module, cycle and dates. The changes are saved at once, in the name of the connected person. Read an item first, and give only the fields that should change. Nothing is saved when one of the changes is not possible.",
			Properties: map[string]any{"changes": changes}, Required: []string{"changes"}, run: changeItems},
		{Right: "comments.write", Name: "comment_on_item", Description: "Add a comment to a work item. It is posted at once, in the name of the connected person, and people who follow the item are notified.",
			Properties: map[string]any{"key": text("Work item key, such as ATL-42"), "comment": text("The comment in Markdown. Write @Full Name to mention a project member, who is then notified")},
			Required:   []string{"key", "comment"}, run: commentOnItem},
		MoveChange,
		reactToComment,
	}
}()

// Change saves what an agent asked for. The second result reports whether it failed.
func (t Tools) Change(ctx context.Context, who Caller, change Change, input json.RawMessage) (string, bool) {
	return outcome(change.run(ctx, t, who, input))
}

// save stores all of it or nothing, and tells the agent what there is now.
func (c Caller) save(ctx context.Context, made []Suggestion, same []string) (string, error) {
	keys, problem, err := c.Save(ctx, made)
	if err != nil {
		return "", err
	}
	if problem != "" {
		return "", inputError(problem + " Nothing was saved.")
	}
	var out strings.Builder
	out.WriteString("Saved.\n")
	for _, key := range keys {
		out.WriteString(key)
		if project, _, ok := strings.Cut(key, "-"); ok && c.Address != "" {
			fmt.Fprintf(&out, " · %s/projects/%s?item=%s", c.Address, project, key)
		}
		out.WriteString("\n")
	}
	if len(same) > 0 {
		out.WriteString("Already like this, so not changed: " + strings.Join(same, ", ") + "\n")
	}
	return out.String(), nil
}

func createItems(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	_, made, err := newItems(ctx, t, who, raw)
	if err != nil {
		return "", err
	}
	return who.save(ctx, made, nil)
}

func changeItems(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	_, made, same, err := changes(ctx, t, who, raw)
	if err != nil {
		return "", err
	}
	for _, one := range made {
		// A comment needs a right of its own.
		if slices.ContainsFunc(one.Fields, func(f Field) bool { return f.Name == "comment" }) {
			return "", inputError("This tool cannot comment. Use comment_on_item, if you have it.")
		}
	}
	return who.save(ctx, made, same)
}

func commentOnItem(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Key, Comment string }
	if err := readSuggestions(raw, &input); err != nil {
		return "", err
	}
	if strings.TrimSpace(input.Comment) == "" {
		return "", inputError("Write a comment.")
	}
	one, err := json.Marshal(map[string]any{"changes": []any{map[string]string{"key": input.Key, "comment": input.Comment}}})
	if err != nil {
		return "", err
	}
	_, made, _, err := changes(ctx, t, who, one)
	if err != nil {
		return "", err
	}
	return who.save(ctx, made, nil)
}
