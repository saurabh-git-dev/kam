package items

import (
	"context"
	"errors"

	"kam/internal/core/items/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// revert puts back what each change replaced: labels and assignees one by one, so that others stay as they are, then
// the status, then the priority and the due date together, and last it deletes the comments.
func revert(ctx context.Context, tx pgx.Tx, p UndoParams, changes []UndoneChange) error {
	q := queries.New(tx)
	var state, priority string
	var due *string
	for _, c := range changes {
		switch c.Field {
		case "label":
			for _, l := range []struct {
				name     string
				selected bool
			}{{c.NewValue, false}, {c.OldValue, true}} {
				if l.name == "" {
					continue
				}
				label, err := q.ProjectLabelNamed(ctx, queries.ProjectLabelNamedParams{Key: p.Key, Name: l.name})
				if errors.Is(err, pgx.ErrNoRows) {
					continue // A label that is gone stays gone.
				}
				if err != nil {
					return err
				}
				if _, err := ToggleItemLabel(ctx, tx, ToggleItemLabelParams{Key: p.Key, Actor: p.Actor, ItemID: p.Item, LabelID: label, Selected: l.selected}); err != nil {
					return err
				}
			}
		case "assignee":
			for _, a := range []struct {
				person   string
				selected bool
			}{{c.NewValue, false}, {c.OldValue, true}} {
				if a.person == "" || a.selected && a.person == c.NewValue {
					continue
				}
				person, err := uuid.Parse(a.person)
				if err != nil {
					return err
				}
				if _, err := ToggleItemAssignee(ctx, tx, ToggleItemAssigneeParams{Key: p.Key, Actor: p.Actor, ItemID: p.Item, PersonID: person, Selected: a.selected}); err != nil {
					return err
				}
			}
		case "state":
			if state == "" {
				state = c.OldValue
			}
		case "priority":
			if priority == "" {
				priority = c.OldValue
			}
		case "due date":
			if due == nil {
				due = &c.OldValue
			}
		}
	}
	if state != "" {
		id, err := uuid.Parse(state)
		if err != nil {
			return err
		}
		count, err := MoveItems(ctx, tx, queries.MoveItemsParams{Key: p.Key, Actor: p.Actor, ItemIds: []uuid.UUID{p.Item}, StateID: id}, false)
		if err != nil {
			return err
		}
		if count != 1 {
			return ErrStatusGone
		}
	}
	if priority != "" || due != nil {
		count, err := BulkEditItemProperties(ctx, tx, BulkEditItemPropertiesParams{Key: p.Key, Actor: p.Actor, ItemIds: []uuid.UUID{p.Item}, Priority: priority, DueDate: due})
		if err != nil {
			return err
		}
		if count != 1 {
			return pgx.ErrNoRows
		}
	}
	for _, c := range changes {
		if c.Field != "comment" {
			continue
		}
		// A comment and its entry in the log share one id.
		if _, err := DeleteOwnComment(ctx, tx, DeleteOwnCommentParams{ID: c.ID, ProjectKey: p.Key, ItemID: p.Item, Actor: p.Actor}); err != nil {
			return err
		}
	}
	return nil
}
