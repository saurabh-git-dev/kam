package slack

import (
	"context"
	"encoding/json"
	"errors"
	"unicode/utf8"

	"kam/internal/contracts/chat"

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

func (h Hub) createSlackWorkItem(ctx context.Context, tx pgx.Tx, key string, actor uuid.UUID, payload InteractionPayload) (uuid.UUID, int64, error) {
	var item uuid.UUID
	var number int64
	var metadata CreateMetadata
	if err := json.Unmarshal([]byte(payload.View.Metadata), &metadata); err != nil || (metadata.Project != "" && metadata.Project != key) {
		return item, number, ItemFieldError{"project", "Wait for the project fields to load, then try again."}
	}
	projects, err := h.core.WritableProjects(ctx, tx, actor, key)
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
	description, priority := payload.Input("description"), payload.Input("priority")
	if utf8.RuneCountInString(description) > 3000 {
		return item, number, ItemFieldError{"description", "Use up to 3,000 characters."}
	}
	if priority == "" {
		priority = "none"
	}
	if !h.core.ValidPriority(priority) {
		return item, number, ItemFieldError{"priority", "Choose a priority from the list."}
	}
	due := payload.Input("due")
	if !h.core.ValidDay(&due) {
		return item, number, ItemFieldError{"due", "Choose a day from the calendar."}
	}
	assignee, err := slackItemChoice(payload, "assignee_"+key)
	if err != nil {
		return item, number, err
	}
	email, err := h.slackAssigneeEmail(ctx, tx, key, actor, assignee)
	if err != nil {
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
	item, number, err = h.core.AddItem(ctx, tx, actor, chat.NewItem{Key: key, State: state, Title: title, Classification: classificationKey(itemType), Parent: parentID})
	if err != nil {
		return item, number, err
	}
	if description != "" || priority != "none" || assignee.Valid || due != "" {
		err = h.core.EditItem(ctx, tx, actor, key, item, chat.ItemEdit{Title: title, Description: &description, Priority: priority, Email: email, Due: &due})
		if err != nil {
			return item, number, err
		}
	}
	if module.Valid || cycle.Valid {
		err = h.core.PlanItem(ctx, tx, actor, key, item, module, cycle)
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
		err = h.core.AddLabel(ctx, tx, actor, key, item, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return item, number, ItemFieldError{field, "One of the selected labels is no longer available."}
		}
		if err != nil {
			return item, number, err
		}
	}
	return item, number, nil
}

func (h Hub) slackAssigneeEmail(ctx context.Context, tx pgx.Tx, key string, actor uuid.UUID, assignee pgtype.UUID) (string, error) {
	if !assignee.Valid {
		return "", nil
	}
	email, err := h.core.AssigneeEmail(ctx, tx, actor, key, assignee.Bytes)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ItemFieldError{"assignee_" + key, "This person is no longer assignable in the project."}
	}
	return email, err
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
