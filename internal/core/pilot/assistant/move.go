package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"kam/internal/core/items"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// MoveField is the field of a suggestion that moves the item to another project (ATL-268): Old is the item's key, New
// the target project's key. The other fields of that suggestion are what it takes there.
const MoveField = "project"

var moveProperties = map[string]any{
	"key":             text("Work item key, such as ATL-42"),
	"project":         text("Key of the project to move it to"),
	"status":          text("Name of a status there. Leave out for the one of the same name or group"),
	"labels":          texts("Names of labels there. Leave out for those of the same name"),
	"assignees":       texts("Names of people there. Leave out to keep the current ones who can see that project"),
	"cycle":           text("Name of a cycle there"),
	"module":          text("Name of a module there"),
	"skip_relations":  flag("Drop its links to other work. They are kept unless asked"),
	"leave_sub_items": flag("Keep its sub-items where they are, without this parent. They move along unless asked"),
}

var moveTool = Tool{Name: "suggest_move", Description: "Prepare moving a work item to another project, where it gets a new key; the old key still leads to it. The person sees a card and decides whether to move it. Nothing is saved by this.",
	Properties: moveProperties, Required: []string{"key", "project"}, run: suggestMove}

// MoveChange moves at once, for a connected agent.
var MoveChange = Change{Right: "items.change", Overwrites: true, Tool: Tool{Name: "move_item",
	Description: "Move a work item to another project, where it gets a new key; the old key still leads to it. It is saved at once, in the name of the connected person, who needs the right to change work in both projects. Its sub-items move along, comments, history and files stay with it.",
	Properties:  moveProperties, Required: []string{"key", "project"}, run: moveNow}}

func suggestMove(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	made, err := t.move(ctx, who, raw)
	if err != nil {
		return "", err
	}
	who.saw(made.Project)
	who.Suggest([]Suggestion{made})
	return "The person now sees a card to move " + made.Fields[0].OldText + " to " + made.Fields[0].New + ". Nothing is saved yet.", nil
}

func moveNow(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	made, err := t.move(ctx, who, raw)
	if err != nil {
		return "", err
	}
	return who.save(ctx, []Suggestion{made}, nil)
}

// move checks what the model asked for and fills in what it left out the way the dialog does.
func (t Tools) move(ctx context.Context, who Caller, raw json.RawMessage) (Suggestion, error) {
	var input struct {
		Key, Project, Status, Cycle, Module string
		Labels, Assignees                   []string
		SkipRelations                       bool `json:"skip_relations"`
		LeaveSubItems                       bool `json:"leave_sub_items"`
	}
	if err := readSuggestions(raw, &input); err != nil {
		return Suggestion{}, err
	}
	item, err := t.toChange(ctx, who, input.Key)
	if err != nil {
		return Suggestion{}, err
	}
	target := strings.ToUpper(strings.TrimSpace(input.Project))
	if err := who.maySuggest(target); err != nil {
		return Suggestion{}, err
	}
	if target == item.ProjectKey {
		return Suggestion{}, inputError("The work item is in " + target + " already.")
	}
	rows, err := items.MoveChoices(ctx, t.DB, items.MoveChoicesParams{Key: item.ProjectKey, ItemID: item.ID, Actor: who.Person, Target: target})
	if err != nil {
		return Suggestion{}, err
	}
	if len(rows) == 0 {
		return Suggestion{}, ErrNotFound
	}
	key := fmt.Sprintf("%s-%d", item.ProjectKey, item.Number)
	fields := []Field{{Name: MoveField, Old: key, OldText: key, New: target}}
	// pick finds the named ones of a kind, or those the move picks when none are named.
	pick := func(kind, what string, named []string, given bool) ([]items.MoveChoicesRow, error) {
		var out []items.MoveChoicesRow
		for _, row := range rows {
			if row.Kind == kind && (!given && row.Picked || given && slices.ContainsFunc(named, func(name string) bool { return strings.EqualFold(strings.TrimSpace(name), row.Name) })) {
				out = append(out, row)
			}
		}
		if given && len(out) != len(named) {
			return nil, inputError(fmt.Sprintf("Some of these are not a %s in %s: %s.", what, target, strings.Join(named, ", ")))
		}
		return out, nil
	}
	states, err := pick("state", "status", []string{input.Status}, input.Status != "")
	if err != nil || len(states) == 0 {
		return Suggestion{}, inputError("Name a status of " + target + ".")
	}
	fields = append(fields, Field{Name: "state", Old: item.StateID.String(), OldText: item.State, New: states[0].ID.String(), NewText: states[0].Name})
	for _, set := range []struct {
		kind, field, what string
		named             []string
	}{{"label", "label", "label", input.Labels}, {"person", "assignee", "person who can see it", input.Assignees}} {
		chosen, err := pick(set.kind, set.what, set.named, set.named != nil)
		if err != nil {
			return Suggestion{}, err
		}
		for _, row := range chosen {
			fields = append(fields, Field{Name: set.field, New: row.ID.String(), NewText: row.Name})
		}
	}
	for _, one := range []struct{ kind, name string }{{"cycle", input.Cycle}, {"module", input.Module}} {
		if one.name == "" {
			continue
		}
		chosen, err := pick(one.kind, one.kind, []string{one.name}, true)
		if err != nil {
			return Suggestion{}, err
		}
		fields = append(fields, Field{Name: one.kind, New: chosen[0].ID.String(), NewText: chosen[0].Name})
	}
	if input.SkipRelations {
		fields = append(fields, Field{Name: "relations", New: "skip", NewText: "Dropped"})
	}
	if input.LeaveSubItems {
		fields = append(fields, Field{Name: "sub-items", New: "leave", NewText: "Stay, without this parent"})
	}
	return Suggestion{Project: item.ProjectKey, Item: pgtype.UUID{Bytes: item.ID, Valid: true}, Fields: fields}, nil
}

// MoveOf reads a move from the fields of a suggestion. ok is false when the suggestion is no move.
func MoveOf(fields []Field) (move items.MoveToProject, ok bool, err error) {
	id := func(value string) (uuid.UUID, error) { return uuid.Parse(value) }
	for _, field := range fields {
		var parsed uuid.UUID
		switch field.Name {
		case MoveField:
			move.Target, ok = field.New, true
		case "state":
			move.StateID, err = id(field.New)
		case "label", "assignee":
			if parsed, err = id(field.New); field.Name == "label" {
				move.LabelIDs = append(move.LabelIDs, parsed)
			} else {
				move.AssigneeIDs = append(move.AssigneeIDs, parsed)
			}
		case "cycle", "module":
			parsed, err = id(field.New)
			value := pgtype.UUID{Bytes: parsed, Valid: true}
			if field.Name == "cycle" {
				move.CycleID = value
			} else {
				move.ModuleID = value
			}
		case "relations":
			move.SkipRelations = true
		case "sub-items":
			move.LeaveSubItems = true
		}
		if err != nil {
			return move, ok, err
		}
	}
	return move, ok, nil
}
