package slack

import (
	"context"
	"encoding/json"
	"errors"
	"kam/internal/contracts/host"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type ItemFieldError struct{ Field, Message string }

func (e ItemFieldError) Error() string { return e.Message }

func slackItemChoice(payload InteractionPayload, field string) (pgtype.UUID, error) {
	value := payload.Input(field)
	if value == "" || value == "clear" {
		return pgtype.UUID{}, nil
	}
	id, err := uuid.Parse(value)
	if err != nil || id == uuid.Nil {
		return pgtype.UUID{}, ItemFieldError{field, "Choose a value from the list."}
	}
	return pgtype.UUID{Bytes: id, Valid: true}, nil
}

func (h Service) createSlackWorkItem(ctx context.Context, work host.Tx, key string, actor uuid.UUID, payload InteractionPayload, description string) (uuid.UUID, int64, error) {
	var item uuid.UUID
	var number int64
	var metadata CreateMetadata
	if err := json.Unmarshal([]byte(payload.View.Metadata), &metadata); err != nil || (metadata.Project != "" && metadata.Project != key) {
		return item, number, ItemFieldError{"project", "Wait for the project fields to load, then try again."}
	}
	projects, err := work.As(actor).Items.WritableProjects(ctx, key)
	if err != nil {
		return item, number, err
	}
	if len(projects) != 1 {
		return item, number, pgx.ErrNoRows
	}
	state := projects[0].StateID
	stateChoice, err := slackItemChoice(payload, "status_"+key)
	if err != nil {
		return item, number, err
	}
	if stateChoice.Valid {
		state = stateChoice.Bytes
	}
	parent, err := slackItemChoice(payload, "parent_"+key)
	if err != nil {
		return item, number, err
	}
	var parentID string
	if parent.Valid {
		parentID = uuid.UUID(parent.Bytes).String()
	}
	priority := payload.Input("priority")
	if priority == "" {
		priority = "none"
	}
	if !h.items.ValidPriority(priority) {
		return item, number, ItemFieldError{"priority", "Choose a priority from the list."}
	}
	due := payload.Input("due")
	if !h.items.ValidDay(&due) {
		return item, number, ItemFieldError{"due", "Choose a day from the calendar."}
	}
	assignee, err := slackItemChoice(payload, "assignee_"+key)
	if err != nil {
		return item, number, err
	}
	if err := slackAssignable(ctx, work.As(actor).People, key, assignee); err != nil {
		return item, number, err
	}
	module, err := slackItemChoice(payload, "module_"+key)
	if err != nil {
		return item, number, err
	}
	cycle, err := slackItemChoice(payload, "cycle_"+key)
	if err != nil {
		return item, number, err
	}
	title, itemType := payload.Input("title"), payload.Input("type")
	item, number, err = work.As(actor).Edits.AddItem(ctx, host.NewItem{Key: key, State: state, Title: title, Classification: classificationKey(itemType), Parent: parentID})
	if err != nil {
		return item, number, err
	}
	if description != "" || priority != "none" || assignee.Valid || due != "" {
		err = work.As(actor).Edits.EditItem(ctx, key, item, host.ItemEdit{Title: title, Description: &description, Priority: priority, Assignee: assignee, Due: &due})
		if err != nil {
			return item, number, err
		}
	}
	if module.Valid || cycle.Valid {
		err = work.As(actor).Edits.PlanItem(ctx, key, item, module, cycle)
		if err != nil {
			return item, number, err
		}
	}
	field := "labels_" + key
	for _, option := range payload.View.State.Values[field][field].Selections {
		id, err := uuid.Parse(option.Value)
		if err != nil || id == uuid.Nil {
			return item, number, ItemFieldError{field, "Choose labels from the list."}
		}
		err = work.As(actor).Edits.AddLabel(ctx, key, item, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return item, number, ItemFieldError{field, "One of the selected labels is no longer available."}
		}
		if err != nil {
			return item, number, err
		}
	}
	return item, number, nil
}

// slackAssignable says whether people, bound to the actor, may give assignee work in the project.
func slackAssignable(ctx context.Context, people host.ActingPeople, key string, assignee pgtype.UUID) error {
	if !assignee.Valid {
		return nil
	}
	err := people.Assignable(ctx, key, assignee.Bytes)
	if errors.Is(err, pgx.ErrNoRows) {
		return ItemFieldError{"assignee_" + key, "This person is no longer assignable in the project."}
	}
	return err
}

// classificationKey is the default label of a type of work. Older story and epic intents mean a feature request.
func classificationKey(intent string) string {
	switch intent {
	case "bug":
		return "bug"
	case "story", "epic", "feature":
		return "features"
	case "improvement":
		return "improvements"
	}
	return ""
}
