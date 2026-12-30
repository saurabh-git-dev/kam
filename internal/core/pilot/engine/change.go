package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"kam/internal/platform/product"
)

// Change is a tool that saves something at once. Only agents that a person connected have these, and that person decides
// which of them. Pilot has the tools in suggest.go instead, where the person decides about each change.
type Change struct {
	Tool
	Right      string
	Overwrites bool
}

const referHelp = "Write #ATL-42 to link to another work item"

// Changes have the same fields and checks as Pilot's suggestions, so both follow the same rules.
var Changes = func() []Change {
	suggest := suggestTools()
	files := texts("IDs of files to attach: one that upload_file led to, or one from get_item, which is attached as a copy. Only when the person asks for files")
	items, changes := suggest[0].Properties["items"].(map[string]any), maps.Clone(suggest[1].Properties["changes"].(map[string]any))
	created := items["items"].(map[string]any)["properties"].(map[string]any)
	entry := maps.Clone(changes["items"].(map[string]any))
	fields := maps.Clone(entry["properties"].(map[string]any))
	delete(fields, "comment")
	delete(fields, "optional")
	fields["parent"] = text("Key of the work item in the same project that this is a part of, or empty for no parent. It replaces the current parent")
	fields["add_relations"] = relationList("Relations to add. For a part of a larger work item use parent instead"+duplicateHelp, changedKinds)
	for _, one := range []struct {
		in   map[string]any
		name string
	}{{fields, "description"}, {fields, "add_to_description"}, {created, "description"}} {
		one.in[one.name] = text(one.in[one.name].(map[string]any)["description"].(string) + ". " + mentionHelp + ". " + referHelp)
	}
	created["assignees"], fields["add_assignees"], fields["remove_assignees"] = texts(assigneeHelp), texts(assigneeHelp), texts(assigneeHelp)
	fields["files"], created["files"] = files, files
	entry["properties"], changes["items"] = fields, entry
	return []Change{
		{Right: "items.write", Name: "create_items", Description: "Create work items in a project. They are saved at once, in the name of the connected person. Search first, so that nothing is created twice.",
			Properties: map[string]any{"project": suggest[0].Properties["project"], "items": items}, Required: []string{"project", "items"}, run: createItems},
		{Right: "items.write", Overwrites: true, Name: "update_items", Description: "Change existing work items: title, description, status, priority, people, labels, module, cycle, dates, parent, relations and files to add. The changes are saved at once, in the name of the connected person. Read an item first, and give only the fields that should change. Nothing is saved when one of the changes is not possible.",
			Properties: map[string]any{"changes": changes}, Required: []string{"changes"}, run: changeItems},
		{Right: "comments.write", Name: "comment_on_item", Description: "Add a comment to a work item. It is posted at once, in the name of the connected person, and people who follow the item are notified.",
			Properties: map[string]any{"key": text("Work item key, such as ATL-42"), "comment": text("The comment in Markdown. " + mentionHelp + ". " + referHelp), "files": files,
				"reply_to": map[string]any{"type": "integer", "description": "The ID of the comment to answer in its thread, from list_comments. Leave out for a new thread"}},
			Required: []string{"key", "comment"}, run: commentOnItem},
		MoveChange,
		uploadFile,
		reactToComment,
	}
}()

// AgentChanges are the tools that save at once for an agent: those on work, and those on the person's own reminders.
var AgentChanges = slices.Concat(Changes, ReminderChanges, MemoryChanges)

func (t Tools) Change(ctx context.Context, who Caller, change Change, input json.RawMessage) (string, bool) {
	return outcome(change.run(ctx, t, who, input))
}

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
		if slices.ContainsFunc(one.Fields, func(f Field) bool { return f.Name == "comment" }) {
			return "", inputError("This tool cannot comment. Use comment_on_item, if you have it.")
		}
	}
	return who.save(ctx, made, same)
}

func commentOnItem(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		Key, Comment string
		Files        []string
		ReplyTo      *int64 `json:"reply_to"`
	}
	if err := readSuggestions(raw, &input); err != nil {
		return "", err
	}
	if strings.TrimSpace(input.Comment) == "" {
		return "", inputError("Write a comment.")
	}
	if len(input.Files) > 0 && !who.Attaches {
		return "", inputError("This connection may comment, but not attach files. The person can also allow it to work on items under Linked Apps in their " + product.Name + " settings.")
	}
	one, err := json.Marshal(map[string]any{"changes": []any{map[string]any{"key": input.Key, "comment": input.Comment, "files": input.Files}}})
	if err != nil {
		return "", err
	}
	_, made, _, err := changes(ctx, t, who, one)
	if err != nil {
		return "", err
	}
	for i := range made[0].Fields {
		if field := &made[0].Fields[i]; field.Name == "comment" {
			field.ReplyTo = input.ReplyTo
		}
	}
	return who.save(ctx, made, nil)
}
