package pilot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"kam/internal/core/items"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// RefusedSuggestion is a reason for the person why nothing was saved.
type RefusedSuggestion string

func (r RefusedSuggestion) Error() string { return string(r) }

type ShownSuggestion struct {
	ID          uuid.UUID         `json:"id"`
	Call        string            `json:"call"`
	New         bool              `json:"new"`
	Item        string            `json:"item"`
	Title       string            `json:"title"`
	Project     string            `json:"project"`
	ProjectName string            `json:"projectName"`
	Status      string            `json:"status" enum:"open,applied,dismissed,undone,expired"`
	Fields      []assistant.Field `json:"fields"`
}

func (s Service) ChatSuggestions(ctx context.Context, chat uuid.UUID) ([]ShownSuggestion, error) {
	rows, err := s.Queries.Suggestions(ctx, chat)
	if err != nil {
		return nil, err
	}
	shown := make([]ShownSuggestion, 0, len(rows))
	for _, row := range rows {
		suggestion := ShownSuggestion{ID: row.ID, Call: row.CallID, New: row.IsNew, Title: row.Title, Project: row.ProjectKey, ProjectName: row.ProjectName, Status: row.Status}
		if row.Number > 0 {
			suggestion.Item = fmt.Sprintf("%s-%d", row.ProjectKey, row.Number)
		}
		if err := json.Unmarshal(row.Fields, &suggestion.Fields); err != nil {
			return nil, err
		}
		shown = append(shown, suggestion)
	}
	return shown, nil
}

// EarlierSuggestions tells the model what became of its suggestions, the latest ones only.
func (s Service) EarlierSuggestions(ctx context.Context, chat uuid.UUID) ([]string, error) {
	suggestions, err := s.ChatSuggestions(ctx, chat)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, suggestion := range suggestions[max(0, len(suggestions)-40):] {
		what := "Changes to " + suggestion.Item
		if suggestion.New {
			what = "New work item"
			for _, field := range suggestion.Fields {
				if field.Name == "title" {
					what += fmt.Sprintf(" %q", field.New)
				}
			}
		}
		became := map[string]string{"open": "not decided yet", "applied": "applied by the person", "dismissed": "dismissed by the person", "undone": "applied, then undone by the person", "expired": "expired without a decision"}[suggestion.Status]
		if suggestion.New && suggestion.Item != "" {
			became += ", as " + suggestion.Item
		}
		lines = append(lines, "- "+what+": "+became)
	}
	return lines, nil
}

// Deciding is one decision in one transaction, with the access of the person who clicked.
type Deciding struct {
	Q *queries.Queries
	// Tx is the transaction that Q is in, for the items that a decision changes.
	Tx     pgx.Tx
	Actor  uuid.UUID
	key    string
	Take   []int
	Chosen bool
	// undoing puts back a status that the item had before, also when something blocks it by now.
	undoing bool
	// Files copies the files that a suggestion attaches. Without it, none can be.
	Files Copier
	// copies are the files copied so far, to delete when the transaction fails.
	copies []uuid.UUID
}

// Failed deletes what a decision copied, after its transaction did not commit.
func (d *Deciding) Failed(ctx context.Context) {
	if len(d.copies) > 0 && d.Files != nil {
		d.Files.Forget(ctx, d.copies)
	}
	d.copies = nil
}

// NotSaved is the reason why something could not be saved, or nothing when it is a fault of kam.
func NotSaved(err error) string {
	var refused RefusedSuggestion
	var broken *pgconn.PgError
	switch {
	case errors.As(err, &refused):
		return string(refused)
	case errors.Is(err, pgx.ErrNoRows):
		return "You can't change this work any more, or it was deleted."
	case items.WrongDates(err):
		return "The due date can't be before the start date."
	case errors.As(err, &broken) && broken.Code == "23503":
		return "Something that this suggestion uses was deleted."
	}
	return ""
}

// SaveFor stores what an agent changes for a person, all of it or nothing. History names the app.
func (s Service) SaveFor(ctx context.Context, person uuid.UUID, app string, made []assistant.Suggestion) (keys []string, problem string, err error) {
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if err := q.MarkAppSource(ctx, app); err != nil {
			return err
		}
		for _, one := range made {
			d := Deciding{Q: q, Tx: tx, Actor: person, key: one.Project}
			_, id, err := d.apply(ctx, queries.LockSuggestionRow{IsNew: !one.Item.Valid, ItemID: one.Item}, one.Fields)
			if err != nil {
				return err
			}
			if move, ok, _ := assistant.MoveOf(one.Fields); ok {
				d.key = move.Target
			}
			item, err := d.current(ctx, id)
			if err != nil {
				return err
			}
			keys = append(keys, fmt.Sprintf("%s-%d", d.key, item.Number))
		}
		return nil
	})
	if problem = NotSaved(err); problem != "" {
		return nil, problem, nil
	}
	return keys, "", err
}

func (d *Deciding) Lock(ctx context.Context, chat, id uuid.UUID) (queries.LockSuggestionRow, []assistant.Field, error) {
	row, err := d.Q.LockSuggestion(ctx, queries.LockSuggestionParams{ID: id, ChatID: chat})
	if errors.Is(err, pgx.ErrNoRows) {
		return row, nil, RefusedSuggestion("This suggestion is no longer available.")
	}
	if err != nil {
		return row, nil, err
	}
	d.key = row.ProjectKey
	var fields []assistant.Field
	return row, fields, json.Unmarshal(row.Fields, &fields)
}

func (d *Deciding) Decide(ctx context.Context, chat, id uuid.UUID, action string) error {
	row, fields, err := d.Lock(ctx, chat, id)
	if err != nil {
		return err
	}
	save := queries.SaveSuggestionParams{ID: id, Fields: row.Fields, ItemID: row.ItemID, Activity: row.Activity}
	expected := map[string]string{"apply": "open", "dismiss": "open", "undo": "applied"}[action]
	if row.Status != expected && !(action == "dismiss" && row.Status == "expired") {
		return RefusedSuggestion(map[string]string{"applied": "This was already applied.", "dismissed": "This was already dismissed.", "undone": "This was already undone.",
			"expired": "This suggestion is more than a day old. Ask Pilot for a new one.", "open": "This has not been applied."}[row.Status])
	}
	if action == "dismiss" {
		save.Status = "dismissed"
		return d.Q.SaveSuggestion(ctx, save)
	}
	if err := d.Q.MarkPilotSource(ctx); err != nil {
		return err
	}
	if action == "undo" {
		save.Status = "undone"
		if err := d.undo(ctx, row, fields); err != nil {
			return err
		}
		return d.Q.SaveSuggestion(ctx, save)
	}
	if row.Mode != "propose" {
		return RefusedSuggestion("Suggestions from Pilot are now turned off in this project.")
	}
	ticked := []assistant.Field{}
	for i, field := range fields {
		// A move takes its target and status.
		required := row.IsNew && (field.Name == "title" || field.Name == "state") || slices.ContainsFunc(fields, isMove) && (field.Name == assistant.MoveField || field.Name == "state")
		if required || d.Chosen && slices.Contains(d.Take, i) || !d.Chosen && !field.Optional {
			ticked = append(ticked, field)
		}
	}
	if len(ticked) == 0 {
		return RefusedSuggestion("Tick at least one change first.")
	}
	if fields, save.ItemID, err = d.apply(ctx, row, ticked); err != nil {
		return err
	}
	if save.Fields, err = json.Marshal(fields); err != nil {
		return err
	}
	save.Status = "applied"
	if save.Activity, err = d.Q.ActivityJustAdded(ctx, queries.ActivityJustAddedParams{ItemID: save.ItemID.Bytes, Actor: d.Actor}); err != nil {
		return err
	}
	return d.Q.SaveSuggestion(ctx, save)
}

func (d *Deciding) current(ctx context.Context, id pgtype.UUID) (queries.ItemToChangeRow, error) {
	item, err := d.Q.ItemToChange(ctx, queries.ItemToChangeParams{Key: d.key, ItemID: id, Actor: d.Actor})
	if err == nil && item.Archived {
		err = RefusedSuggestion("This work item is archived.")
	}
	return item, err
}

func isMove(field assistant.Field) bool { return field.Name == assistant.MoveField }

func (d *Deciding) apply(ctx context.Context, row queries.LockSuggestionRow, fields []assistant.Field) ([]assistant.Field, pgtype.UUID, error) {
	id := row.ItemID
	if move, ok, err := assistant.MoveOf(fields); ok || err != nil {
		if err != nil {
			return nil, id, err
		}
		move.Key, move.ItemID, move.Actor = d.key, id.Bytes, d.Actor
		_, err := items.MoveItemToProject(ctx, d.Tx, move)
		var refused items.MoveRefused
		if errors.As(err, &refused) {
			return nil, id, RefusedSuggestion(string(refused))
		}
		return fields, id, err
	}
	if row.IsNew {
		add := items.AddItemParams{Key: d.key, Actor: d.Actor}
		var err error
		for _, field := range fields {
			switch field.Name {
			case "title":
				add.Title = field.New
			case "state":
				add.StateID, err = uuid.Parse(field.New)
			case "parent":
				add.Parent = field.New
			}
		}
		if err != nil {
			return nil, id, err
		}
		item, err := items.AddItem(ctx, d.Tx, add)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, id, RefusedSuggestion("You can't create this any more. Your access changed, or its status or parent was deleted.")
		}
		if err != nil {
			return nil, id, err
		}
		id = pgtype.UUID{Bytes: item.ID, Valid: true}
	}
	item, err := d.current(ctx, id)
	if err != nil {
		return nil, id, err
	}
	saved, err := d.write(ctx, item, fields, row.IsNew)
	if row.IsNew {
		// Undoing new work archives it, so its fields stay as they were suggested.
		saved = fields
	}
	return saved, id, err
}

// write saves fields and returns the ones that really changed something. Work that someone changed in the meantime is
// left alone, except for new work, which nobody else has seen yet.
func (d *Deciding) write(ctx context.Context, item queries.ItemToChangeRow, fields []assistant.Field, isNew bool) ([]assistant.Field, error) {
	now := assistant.Values(item)
	edit := items.EditItemParams{Key: d.key, Actor: d.Actor, ItemID: item.ID, Title: item.Title, Priority: item.Priority}
	plan := items.PlanItemParams{Key: d.key, Actor: d.Actor, ItemID: item.ID, ModuleID: item.ModuleID, CycleID: item.CycleID}
	edits, plans := false, false
	saved := []assistant.Field{}
	var files []assistant.Field
	var comment int64
	for _, field := range fields {
		if field.Name == "parent" {
			continue
		}
		if field.Name == "file" {
			files = append(files, field)
			continue
		}
		if field.Several() {
			id, err := uuid.Parse(field.Old + field.New)
			if err != nil {
				return nil, err
			}
			adding := field.New != ""
			has := item.Labels
			if field.Name == "assignee" {
				has = item.Assignees
			}
			if slices.Contains(has, id) == adding {
				continue
			}
			if field.Name == "assignee" {
				_, err = items.ToggleItemAssignee(ctx, d.Tx, items.ToggleItemAssigneeParams{Key: d.key, Actor: d.Actor, ItemID: item.ID, PersonID: id, Selected: adding})
			} else {
				_, err = items.ToggleItemLabel(ctx, d.Tx, items.ToggleItemLabelParams{Key: d.key, Actor: d.Actor, ItemID: item.ID, LabelID: id, Selected: adding})
			}
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, RefusedSuggestion(fmt.Sprintf("%s can no longer be chosen in this project.", field.OldText+field.NewText))
			}
			if err != nil {
				return nil, err
			}
			saved = append(saved, field)
			continue
		}
		if field.Name == "comment" {
			if field.New == "" {
				continue // An undo removes the comment itself.
			}
			var err error
			if comment, err = items.CommentItem(ctx, d.Tx, items.CommentItemParams{Key: d.key, Actor: d.Actor, ItemID: item.ID, Body: field.New}); err != nil {
				return nil, err
			}
			saved = append(saved, field)
			continue
		}
		if now[field.Name] == field.New {
			continue
		}
		if !isNew && now[field.Name] != field.Old {
			return nil, RefusedSuggestion(fmt.Sprintf("The %s of %s-%d changed in the meantime, so nothing was saved.", strings.Replace(field.Name, "state", "status", 1), d.key, item.Number))
		}
		saved = append(saved, field)
		value := field.New
		switch field.Name {
		case "title":
			edit.Title, edits = value, true
		case "description":
			edit.Description, edits = &value, true
		case "priority":
			edit.Priority, edits = value, true
		case "start date":
			edit.StartDate, edits = &value, true
		case "due date":
			edit.DueDate, edits = &value, true
		case "module", "cycle":
			target := pgtype.UUID{}
			if value != "" {
				id, err := uuid.Parse(value)
				if err != nil {
					return nil, err
				}
				target = pgtype.UUID{Bytes: id, Valid: true}
			}
			if plans = true; field.Name == "module" {
				plan.ModuleID = target
			} else {
				plan.CycleID = target
			}
		case "state":
			id, err := uuid.Parse(value)
			if err != nil {
				return nil, err
			}
			count, err := items.MoveItems(ctx, d.Tx, items.MoveItemsParams{Key: d.key, Actor: d.Actor, ItemIds: []uuid.UUID{item.ID}, StateID: id}, d.undoing)
			if blocked, ok := errors.AsType[*items.BlockedWork](err); ok {
				return nil, RefusedSuggestion(blocked.Error() + " Nothing was saved. You can change the status in the item itself.")
			}
			if err != nil {
				return nil, err
			}
			if count != 1 {
				return nil, RefusedSuggestion("That status no longer exists in this project.")
			}
		default:
			return nil, fmt.Errorf("unknown field %q", field.Name)
		}
	}
	if edits {
		if _, err := items.EditItem(ctx, d.Tx, edit); err != nil {
			return nil, err
		}
	}
	if plans {
		if _, err := items.PlanItem(ctx, d.Tx, plan); err != nil {
			return nil, err
		}
	}
	attached, err := d.attach(ctx, item.ID, files, comment)
	return append(saved, attached...), err
}

// undo takes back what was applied, unless someone has changed it since.
func (d *Deciding) undo(ctx context.Context, row queries.LockSuggestionRow, fields []assistant.Field) error {
	if slices.ContainsFunc(fields, isMove) {
		return RefusedSuggestion("A move is not undone here. Move the work back from its panel.")
	}
	item, err := d.current(ctx, row.ItemID)
	if err != nil {
		return err
	}
	if row.IsNew {
		others, err := d.Q.OthersWorkedOn(ctx, queries.OthersWorkedOnParams{ItemID: item.ID, Actor: d.Actor})
		if err != nil {
			return err
		}
		if others {
			return RefusedSuggestion(fmt.Sprintf("Someone else has worked on %s-%d since, so it stays.", d.key, item.Number))
		}
		if _, err := items.ArchiveItems(ctx, d.Tx, items.ArchiveItemsParams{Key: d.key, Actor: d.Actor, ItemIds: []uuid.UUID{item.ID}, Archived: true}); err != nil {
			return err
		}
	} else {
		reversed := make([]assistant.Field, 0, len(fields))
		for _, field := range fields {
			reversed = append(reversed, field.Reverse())
		}
		d.undoing = true
		if _, err := d.write(ctx, item, reversed, false); err != nil {
			return err
		}
		// Only entries that are comments are removed.
		for _, id := range row.Activity {
			if _, err := d.Q.DeleteOwnComment(ctx, queries.DeleteOwnCommentParams{ID: id, ProjectKey: d.key, ItemID: item.ID, Actor: d.Actor}); err != nil {
				return err
			}
		}
	}
	reverted, err := d.Q.ActivityJustAdded(ctx, queries.ActivityJustAddedParams{ItemID: item.ID, Actor: d.Actor})
	if err != nil {
		return err
	}
	return d.Q.CancelUndoneMessages(ctx, queries.CancelUndoneMessagesParams{Undone: row.Activity, Reverted: reverted})
}
