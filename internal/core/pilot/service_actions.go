package pilot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"kam/internal/core/items"
	"kam/internal/core/notifications"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// RefusedAction is why an action can't be carried out, in words for the person.
type RefusedAction string

func (r RefusedAction) Error() string { return string(r) }

// Offered is a refusal with what the person can do instead: ask_again starts a new request, show_current shows the
// card again with today's values.
type Offered struct {
	Refused RefusedAction
	Offer   string
}

func (o Offered) Error() string { return string(o.Refused) }

func (o Offered) Unwrap() error { return o.Refused }

// OfferOf is what a refusal offers the person instead, if anything.
func OfferOf(err error) string {
	if offered, ok := errors.AsType[Offered](err); ok {
		return offered.Offer
	}
	return ""
}

type ShownAction struct {
	ID   uuid.UUID `json:"id"`
	Call string    `json:"call"`
	// Request is the answer whose plan the action is part of.
	Request     *int64 `json:"request"`
	Kind        string `json:"kind" enum:"create_item,update_item,comment"`
	New         bool   `json:"new"`
	Item        string `json:"item"`
	Title       string `json:"title"`
	Project     string `json:"project"`
	ProjectName string `json:"projectName"`
	Status      string `json:"status" enum:"open,waiting,applied,dismissed,cancelled,failed,undone,expired"`
	// Direct is an action that Pilot did itself, or carried out after an earlier step, without a card.
	Direct  bool              `json:"direct"`
	Needs   []uuid.UUID       `json:"needs"`
	Reason  string            `json:"reason,omitempty"`
	Failure string            `json:"failure,omitempty"`
	Fields  []assistant.Field `json:"fields"`
}

func (s Service) SessionActions(ctx context.Context, session uuid.UUID) ([]ShownAction, error) {
	rows, err := s.Queries.Actions(ctx, session)
	if err != nil {
		return nil, err
	}
	shown := make([]ShownAction, 0, len(rows))
	for _, row := range rows {
		action := ShownAction{ID: row.ID, Call: row.CallID, Request: row.RequestID, Kind: row.Kind, New: row.Kind == "create_item", Title: row.Title, Project: row.ProjectKey, ProjectName: row.ProjectName,
			Status: row.Status, Direct: !row.NeedsApproval, Needs: row.Needs, Reason: row.Reason, Failure: row.Failure}
		if row.Number > 0 {
			action.Item = fmt.Sprintf("%s-%d", row.ProjectKey, row.Number)
		}
		if err := json.Unmarshal(row.Input, &action.Fields); err != nil {
			return nil, err
		}
		shown = append(shown, action)
	}
	return shown, nil
}

func (s Service) EarlierActions(ctx context.Context, session uuid.UUID) ([]string, error) {
	actions, err := s.SessionActions(ctx, session)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, action := range actions[max(0, len(actions)-40):] {
		what := "Changes to " + action.Item
		if action.New {
			what = "New work item"
			for _, field := range action.Fields {
				if field.Name == "title" {
					what += fmt.Sprintf(" %q", field.New)
				}
			}
		}
		became := map[string]string{"open": "not decided yet", "waiting": "waiting for an earlier step", "applied": "applied by the person", "dismissed": "dismissed by the person",
			"cancelled": "cancelled, because an earlier step did not happen", "failed": "failed: " + action.Failure, "undone": "applied, then undone by the person",
			"expired": "expired without a decision"}[action.Status]
		if action.New && action.Item != "" {
			became += ", as " + action.Item
		}
		lines = append(lines, "- "+what+": "+became)
	}
	return lines, nil
}

type Deciding struct {
	Q      *queries.Queries
	Tx     pgx.Tx
	Actor  uuid.UUID
	key    string
	Take   []int
	Chosen bool
	// undoing puts back a status that the item had before, also when something blocks it by now.
	undoing bool
	// fresh skips the check that what a card changes is as it was: the card is younger than card_refresh_minutes.
	fresh bool
	// anyway undoes also what others changed since, once the person said yes to that.
	anyway bool
	Files  Copier
	// copies are the files copied so far, to delete when the transaction fails.
	copies []uuid.UUID
}

func (d *Deciding) Failed(ctx context.Context) {
	if len(d.copies) > 0 && d.Files != nil {
		d.Files.Forget(ctx, d.copies)
	}
	d.copies = nil
}

func NotSaved(err error) string {
	var refused RefusedAction
	var broken *pgconn.PgError
	switch {
	case errors.As(err, &refused):
		return string(refused)
	case errors.Is(err, pgx.ErrNoRows):
		return noRight
	case items.WrongDates(err):
		return "The due date can't be before the start date."
	case errors.As(err, &broken) && broken.Code == "23503":
		return "Something that this action uses was deleted."
	}
	return ""
}

const noRight = "You can't change this project any more."

// SaveFor stores what an agent changes for a person, all of it or nothing. History names the app.
func (s Service) SaveFor(ctx context.Context, person uuid.UUID, app string, made []assistant.Suggestion) (keys []string, problem string, err error) {
	d := Deciding{Actor: person, Files: s}
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		d.Q, d.Tx = q, tx
		if err := q.MarkAppSource(ctx, app); err != nil {
			return err
		}
		created := make([]pgtype.UUID, len(made))
		for i, one := range made {
			d.key = one.Project
			fields := slices.Clone(one.Fields)
			for _, n := range one.Needs {
				fillParent(fields, created[n], keys[n])
			}
			_, id, err := d.apply(ctx, queries.LockActionRow{Kind: one.Kind(), ItemID: one.Item}, fields)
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
			created[i] = id
			keys = append(keys, fmt.Sprintf("%s-%d", d.key, item.Number))
		}
		return nil
	})
	if err != nil {
		d.Failed(ctx)
	}
	if problem = NotSaved(err); problem != "" {
		return nil, problem, nil
	}
	return keys, "", err
}

// fillParent gives a parent that an earlier step creates its work item, once there is one.
func fillParent(fields []assistant.Field, item pgtype.UUID, key string) {
	for i, field := range fields {
		if field.Name == "parent" && field.New == "" && item.Valid {
			fields[i].New, fields[i].NewText = uuid.UUID(item.Bytes).String(), key
		}
	}
}

func (d *Deciding) Lock(ctx context.Context, session, id uuid.UUID) (queries.LockActionRow, []assistant.Field, error) {
	row, err := d.Q.LockAction(ctx, queries.LockActionParams{ID: id, SessionID: session})
	if errors.Is(err, pgx.ErrNoRows) {
		return row, nil, RefusedAction("This card is no longer available.")
	}
	if err != nil {
		return row, nil, err
	}
	d.key, d.fresh = row.ProjectKey, row.Fresh
	var fields []assistant.Field
	return row, fields, json.Unmarshal(row.Input, &fields)
}

// Decide carries out a press on Apply, Dismiss, Undo or Show current values. Each press is checked first by the same
// rules, and a refusal says why and what the person can do instead.
func (d *Deciding) Decide(ctx context.Context, session, id uuid.UUID, action string) error {
	row, fields, err := d.Lock(ctx, session, id)
	if err != nil {
		return err
	}
	if err := d.check(ctx, row, action); err != nil {
		return err
	}
	save := queries.SaveActionParams{ID: id, Input: row.Input, ItemID: row.ItemID, Activity: row.Activity}
	switch action {
	case "dismiss":
		save.Status = "dismissed"
		if err := d.Q.SaveAction(ctx, save); err != nil {
			return err
		}
		return d.Q.CancelAfter(ctx, queries.CancelAfterParams{ID: id, SessionID: session})
	case "refresh":
		return d.refresh(ctx, row, fields)
	}
	if err := d.Q.MarkPilotSource(ctx); err != nil {
		return err
	}
	if action == "undo" || action == "undo_anyway" {
		save.Status, d.fresh, d.anyway = "undone", false, action == "undo_anyway"
		if err := d.undo(ctx, row, fields); err != nil {
			return err
		}
		return d.Q.SaveAction(ctx, save)
	}
	ticked := []assistant.Field{}
	// A step that is only what Pilot offered is taken whole, as its one checkbox was ticked.
	offered := !slices.ContainsFunc(fields, func(f assistant.Field) bool { return !f.Optional })
	for i, field := range fields {
		required := row.Kind == "create_item" && (field.Name == "title" || field.Name == "state" || field.Name == "parent" && field.New == "") ||
			slices.ContainsFunc(fields, isMove) && (field.Name == assistant.MoveField || field.Name == "state")
		if required || d.Chosen && slices.Contains(d.Take, i) || !d.Chosen && (!field.Optional || offered) {
			ticked = append(ticked, field)
		}
	}
	if len(ticked) == 0 {
		return RefusedAction("Tick at least one change first.")
	}
	if _, err := d.carryOut(ctx, row, ticked); err != nil {
		return err
	}
	return d.next(ctx, session, id)
}

func (d *Deciding) current(ctx context.Context, id pgtype.UUID) (queries.ItemToChangeRow, error) {
	item, err := d.Q.ItemToChange(ctx, queries.ItemToChangeParams{Key: d.key, ItemID: id, Actor: d.Actor})
	if errors.Is(err, pgx.ErrNoRows) {
		err = RefusedAction(noRight)
	}
	if err == nil && item.Archived {
		err = RefusedAction(fmt.Sprintf("%s-%d no longer exists.", d.key, item.Number))
	}
	return item, err
}

func isMove(field assistant.Field) bool { return field.Name == assistant.MoveField }

func (d *Deciding) apply(ctx context.Context, row queries.LockActionRow, fields []assistant.Field) ([]assistant.Field, pgtype.UUID, error) {
	id := row.ItemID
	if move, ok, err := assistant.MoveOf(fields); ok || err != nil {
		if err != nil {
			return nil, id, err
		}
		move.Key, move.ItemID, move.Actor = d.key, id.Bytes, d.Actor
		_, err := items.MoveItemToProject(ctx, d.Tx, move)
		var refused items.MoveRefused
		if errors.As(err, &refused) {
			return nil, id, RefusedAction(string(refused))
		}
		return fields, id, err
	}
	isNew := row.Kind == "create_item"
	if isNew {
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
			return nil, id, RefusedAction("You can't create this any more. Your access changed, or its status or parent was deleted.")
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
	saved, err := d.write(ctx, item, fields, isNew)
	if isNew {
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
		if field.Name == "parent" && isNew {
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
				return nil, RefusedAction(fmt.Sprintf("%s can no longer be chosen in this project.", field.OldText+field.NewText))
			}
			if err != nil {
				return nil, err
			}
			saved = append(saved, field)
			continue
		}
		if field.Name == "relation" {
			if err := d.relate(ctx, item, field); err != nil {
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
			comment, err = items.CommentItem(ctx, d.Tx, items.CommentItemParams{Key: d.key, Actor: d.Actor, ItemID: item.ID, Body: field.New, ReplyTo: field.ReplyTo})
			if errors.Is(err, pgx.ErrNoRows) && field.ReplyTo != nil {
				return nil, RefusedAction("There is no comment with that ID on this work item any more, so nothing was saved. list_comments gives the IDs.")
			}
			if err != nil {
				return nil, err
			}
			saved = append(saved, field)
			continue
		}
		if now[field.Name] == field.New {
			continue
		}
		if !isNew && !d.fresh && !d.anyway && now[field.Name] != field.Old {
			if d.undoing {
				return nil, d.othersChanged(ctx, item, nil)
			}
			return nil, d.changedSince(ctx, item, field.Name)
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
		case "parent":
			err := items.SetParent(ctx, d.Tx, items.SetItemParentParams{Key: d.key, Actor: d.Actor, ItemID: item.ID, Parent: value})
			if errors.Is(err, items.ErrCircularParent) {
				return nil, RefusedAction(fmt.Sprintf("%s can't be the parent of %s-%d, because it is that work item or a part of it.", field.NewText, d.key, item.Number))
			}
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, RefusedAction(fmt.Sprintf("The parent of %s-%d can't be changed. You can't change work where the old parent is, or the new one was deleted.", d.key, item.Number))
			}
			if err != nil {
				return nil, err
			}
		case "state":
			id, err := uuid.Parse(value)
			if err != nil {
				return nil, err
			}
			count, err := items.MoveItems(ctx, d.Tx, items.MoveItemsParams{Key: d.key, Actor: d.Actor, ItemIds: []uuid.UUID{item.ID}, StateID: id}, d.undoing)
			if blocked, ok := errors.AsType[*items.BlockedWork](err); ok {
				return nil, RefusedAction(blocked.Error() + " Nothing was saved. You can change the status in the item itself.")
			}
			if err != nil {
				return nil, err
			}
			if count != 1 {
				return nil, RefusedAction("That status no longer exists in this project.")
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

func (d *Deciding) relate(ctx context.Context, item queries.ItemToChangeRow, field assistant.Field) error {
	id, err := uuid.Parse(field.Old + field.New)
	if err != nil {
		return err
	}
	if field.New == "" {
		err = items.Unrelate(ctx, d.Tx, items.RemoveItemRelationParams{Key: d.key, Actor: d.Actor, ItemID: item.ID, RelationID: id})
	} else {
		_, err = items.Relate(ctx, d.Tx, items.RelateParams{Key: d.key, Actor: d.Actor, ItemID: item.ID, OtherID: id, Kind: field.Relation})
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return RefusedAction(fmt.Sprintf("The relation of %s-%d with %s can't be changed. You can't change work there, or it is gone.", d.key, item.Number, field.OldText+field.NewText))
	}
	return err
}

func (d *Deciding) undo(ctx context.Context, row queries.LockActionRow, fields []assistant.Field) error {
	if slices.ContainsFunc(fields, isMove) {
		return RefusedAction("A move is not undone here. Move the work back from its panel.")
	}
	item, err := d.current(ctx, row.ItemID)
	if err != nil {
		return err
	}
	if row.Kind == "create_item" {
		others, err := d.Q.OthersWorkedOn(ctx, queries.OthersWorkedOnParams{ItemID: item.ID, Actor: d.Actor})
		if err != nil {
			return err
		}
		if others && !d.anyway {
			return d.othersChanged(ctx, item, row.Activity)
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
			if _, err := items.DeleteOwnComment(ctx, d.Tx, items.DeleteOwnCommentParams{ID: id, ProjectKey: d.key, ItemID: item.ID, Actor: d.Actor}); err != nil {
				return err
			}
		}
	}
	reverted, err := d.Q.ActivityJustAdded(ctx, queries.ActivityJustAddedParams{ItemID: item.ID, Actor: d.Actor})
	if err != nil {
		return err
	}
	return notifications.CancelUndone(ctx, d.Tx, row.Activity, reverted)
}

// act carries out what Pilot does itself where the project lets it act. Each change is kept as an applied action of
// the session, so that it has Undo like a card. All of them or none.
func (a *Answer) act(ctx context.Context, call string, made []assistant.Suggestion) (keys []string, problem string, err error) {
	d := Deciding{Actor: a.Who.Person, Files: a.Service}
	err = a.Service.Tx(ctx, func(tx pgx.Tx) error {
		d.Q, d.Tx = a.Service.Queries.WithTx(tx), tx
		if err := d.Q.MarkPilotSource(ctx); err != nil {
			return err
		}
		ids := make([]uuid.UUID, len(made))
		for i := range ids {
			ids[i] = uuid.New()
		}
		for i, one := range made {
			input, err := json.Marshal(one.Fields)
			if err != nil {
				return err
			}
			needs := []uuid.UUID{}
			for _, n := range one.Needs {
				needs = append(needs, ids[n])
			}
			if err := d.Q.AddAction(ctx, queries.AddActionParams{ID: ids[i], SessionID: a.Chat, RequestID: a.Asking.Request(), CallID: call, Position: int32(i), ItemID: one.Item,
				Kind: one.Kind(), Input: input, Needs: needs, Key: one.Project}); err != nil {
				return err
			}
			row, fields, err := d.Lock(ctx, a.Chat, ids[i])
			if err != nil {
				return err
			}
			key, err := d.carryOut(ctx, row, fields)
			if err != nil {
				return err
			}
			keys = append(keys, key)
		}
		return nil
	})
	if err != nil {
		d.Failed(ctx)
	}
	if problem = NotSaved(err); problem != "" {
		return nil, problem, nil
	}
	return keys, "", err
}
