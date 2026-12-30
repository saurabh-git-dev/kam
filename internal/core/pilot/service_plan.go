package pilot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// The actions of one answer are a plan: each press on a card is checked by fixed rules, and Apply goes on with the
// steps after it.

// check holds the fixed rules for a button: the card is still open and not expired, nothing it needed was dropped,
// and the person may still change the project.
func (d *Deciding) check(ctx context.Context, row queries.LockActionRow, action string) error {
	want := map[string][]string{"apply": {"open"}, "refresh": {"open"}, "dismiss": {"open", "waiting", "expired"}, "undo": {"applied"}, "undo_anyway": {"applied"}}[action]
	if slices.Contains(want, row.Status) {
		if action == "apply" && row.Mode != "propose" && row.Mode != "act" && row.ProjectKey != "" {
			return RefusedAction(noRight)
		}
		return nil
	}
	switch row.Status {
	case "expired":
		return Offered{"This card has expired.", "ask_again"}
	case "cancelled":
		return Offered{RefusedAction(d.dropped(ctx, row)), "ask_again"}
	case "failed":
		return Offered{RefusedAction(row.Failure), "ask_again"}
	case "waiting":
		return RefusedAction("This step waits for an earlier one.")
	}
	return RefusedAction(map[string]string{"applied": "This was already applied.", "dismissed": "This was already dismissed.", "undone": "This was already undone.",
		"open": "This has not been applied."}[row.Status])
}

// dropped says which earlier step a cancelled one needed.
func (d *Deciding) dropped(ctx context.Context, row queries.LockActionRow) string {
	needed, err := d.Q.Needed(ctx, row.Needs)
	if err != nil {
		return "This step needed an earlier one, which did not happen."
	}
	for _, one := range needed {
		if one.Status == "applied" {
			continue
		}
		var fields []engine.Field
		// A step that can't be read is named in general words below.
		_ = json.Unmarshal(one.Input, &fields)
		if one.Kind == "create_item" {
			for _, field := range fields {
				if field.Name == "title" {
					return fmt.Sprintf("This step needed the work item %q, which was not created.", field.New)
				}
			}
		}
		break
	}
	return "This step needed an earlier one, which did not happen."
}

// carryOut applies an action and saves what it did. It returns the key of the work item.
func (d *Deciding) carryOut(ctx context.Context, row queries.LockActionRow, ticked []engine.Field) (string, error) {
	if len(row.Needs) > 0 {
		needed, err := d.Q.Needed(ctx, row.Needs)
		if err != nil {
			return "", err
		}
		for _, one := range needed {
			var result struct {
				Item pgtype.UUID `json:"item"`
				Key  string      `json:"key"`
			}
			if one.Kind == "create_item" && json.Unmarshal(one.Result, &result) == nil {
				fillNeeded(ticked, slices.Index(row.Needs, one.ID), result.Item, result.Key)
			}
		}
	}
	save := queries.SaveActionParams{ID: row.ID, Status: "applied"}
	fields, id, err := d.apply(ctx, row, ticked)
	if err != nil {
		return "", err
	}
	save.ItemID = id
	if save.Input, err = json.Marshal(fields); err != nil {
		return "", err
	}
	if save.Activity, err = d.Q.ActivityJustAdded(ctx, queries.ActivityJustAddedParams{ItemID: id.Bytes, Actor: d.Actor}); err != nil {
		return "", err
	}
	if move, ok, _ := engine.MoveOf(fields); ok {
		d.key = move.Target
	}
	item, err := d.current(ctx, id)
	if err != nil {
		return "", err
	}
	key := fmt.Sprintf("%s-%d", d.key, item.Number)
	if save.Result, err = json.Marshal(map[string]any{"item": item.ID, "key": key}); err != nil {
		return "", err
	}
	return key, d.Q.SaveAction(ctx, save)
}

// next goes on with the plan after an action was applied: what needs approval opens its card, the rest is carried
// out at once, with no model call. A step that fails is marked failed and the ones after it are cancelled.
func (d *Deciding) next(ctx context.Context, session, done uuid.UUID) error {
	following, err := d.Q.NextActions(ctx, queries.NextActionsParams{SessionID: session, ID: done})
	if err != nil {
		return err
	}
	for _, one := range following {
		if one.NeedsApproval {
			if err := d.Q.OpenAction(ctx, one.ID); err != nil {
				return err
			}
			continue
		}
		row, fields, err := d.Lock(ctx, session, one.ID)
		if err != nil {
			return err
		}
		if err := d.alone(ctx, func() error {
			_, err := d.carryOut(ctx, row, fields)
			return err
		}); err != nil {
			problem := NotSaved(err)
			if problem == "" {
				return err
			}
			if err := d.Q.SaveAction(ctx, queries.SaveActionParams{ID: one.ID, Status: "failed", Input: row.Input, ItemID: row.ItemID, Activity: row.Activity, Failure: problem}); err != nil {
				return err
			}
			if err := d.Q.CancelAfter(ctx, queries.CancelAfterParams{ID: one.ID, SessionID: session}); err != nil {
				return err
			}
			continue
		}
		if err := d.next(ctx, session, one.ID); err != nil {
			return err
		}
	}
	return nil
}

// alone runs one step in a savepoint, so that its failure leaves the steps before it saved.
func (d *Deciding) alone(ctx context.Context, step func() error) error {
	outer, q := d.Tx, d.Q
	inner, err := outer.Begin(ctx)
	if err != nil {
		return err
	}
	d.Tx, d.Q = inner, q.WithTx(inner)
	defer func() { d.Tx, d.Q = outer, q }()
	if err := step(); err != nil {
		// The step's own error says what went wrong; a failed rollback ends with the outer transaction.
		_ = inner.Rollback(ctx)
		return err
	}
	return inner.Commit(ctx)
}

// refresh shows the card again with the values that the work item has now, and checks it again from now on.
func (d *Deciding) refresh(ctx context.Context, row queries.LockActionRow, fields []engine.Field) error {
	if row.Kind == "create_item" {
		return d.Q.RenewAction(ctx, queries.RenewActionParams{ID: row.ID, Input: row.Input})
	}
	item, err := d.current(ctx, row.ItemID)
	if err != nil {
		return err
	}
	now := engine.Values(item)
	for i, field := range fields {
		if value, ok := now[field.Name]; ok && !field.Several() {
			fields[i].Old, fields[i].OldText = value, shownValue(item, field.Name, value)
		}
	}
	input, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	return d.Q.RenewAction(ctx, queries.RenewActionParams{ID: row.ID, Input: input})
}

// shownValue is a value as the person reads it.
func shownValue(item queries.ItemToChangeRow, field, value string) string {
	switch field {
	case "state":
		return item.State
	case "module":
		return item.Module
	case "cycle":
		return item.Cycle
	}
	return value
}

// changedSince says who changed a field since the card was made, for the person to decide again.
func (d *Deciding) changedSince(ctx context.Context, item queries.ItemToChangeRow, field string) error {
	name, err := d.Q.ChangedBy(ctx, queries.ChangedByParams{ItemID: item.ID, Field: field, Actor: d.Actor})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	label := strings.Replace(field, "state", "status", 1)
	label = strings.ToUpper(label[:1]) + label[1:]
	text := label + " was changed"
	if value := shownValue(item, field, engine.Values(item)[field]); value != "" && field != "description" && field != "parent" {
		text += " to " + value
	}
	if name != "" {
		text += " by " + name
	}
	return Offered{RefusedAction(text + " since."), "show_current"}
}

// othersChanged asks before an undo that would also undo what others did since: it names their changes.
func (d *Deciding) othersChanged(ctx context.Context, item queries.ItemToChangeRow, own []int64) error {
	after := int64(0)
	if len(own) > 0 {
		after = slices.Max(own)
	}
	changes, err := d.Q.ChangesSince(ctx, queries.ChangesSinceParams{ItemID: item.ID, Actor: d.Actor, After: after})
	if err != nil {
		return err
	}
	var lines []string
	for _, change := range changes {
		line := strings.Replace(change.Field, "state", "status", 1)
		if change.Name != "" {
			line += " by " + change.Name
		}
		if !slices.Contains(lines, line) {
			lines = append(lines, line)
		}
	}
	text := fmt.Sprintf("%s-%d has been changed since", d.key, item.Number)
	if len(lines) > 0 {
		text += ": " + strings.Join(lines, ", ")
	}
	return Offered{RefusedAction(text + "."), "undo_anyway"}
}
