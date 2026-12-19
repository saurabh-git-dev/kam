package slack

import (
	"context"
	"errors"

	"kam/internal/contracts/chat"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (h Hub) SaveWorkItemUpdate(ctx context.Context, tx pgx.Tx, actor uuid.UUID, metadata UpdateMetadata, payload InteractionPayload) (uuid.UUID, error) {
	key := metadata.Project
	stateField, assigneeField, moduleField, cycleField := "status_"+key, "assignee_"+key, "module_"+key, "cycle_"+key
	priority := payload.Input("priority")
	setAssignee, setModule, setCycle := payload.Input(assigneeField) != "", payload.Input(moduleField) != "", payload.Input(cycleField) != ""
	var due *string
	if value := payload.Input("due"); value != "" {
		due = &value
	}
	if !h.core.ValidDay(due) {
		return uuid.Nil, ItemFieldError{"due", "Choose a day from the calendar."}
	}
	status, err := slackItemChoice(payload, stateField)
	if err != nil {
		return uuid.Nil, err
	}
	if priority == "" && !setAssignee && !setModule && !setCycle && !status.Valid && due == nil {
		return uuid.Nil, ItemFieldError{"priority", "Choose at least one field to change."}
	}
	if priority != "" && !h.core.ValidPriority(priority) {
		return uuid.Nil, ItemFieldError{"priority", "Choose a priority from the list."}
	}
	id, err := h.core.WritableItem(ctx, tx, actor, key, metadata.Number)
	if err != nil {
		return uuid.Nil, err
	}
	if status.Valid {
		count, err := h.core.MoveItem(ctx, tx, actor, key, id, status.Bytes, false)
		if blocked, ok := errors.AsType[*chat.BlockedWork](err); ok {
			if blocked.Rule == "strict" {
				return uuid.Nil, ItemFieldError{stateField, blocked.Error() + " Finish that first."}
			}
			return uuid.Nil, ItemFieldError{stateField, blocked.Error() + " To complete it anyway, use the status menu on its card."}
		}
		if err != nil {
			return uuid.Nil, err
		}
		if count != 1 {
			return uuid.Nil, ItemFieldError{stateField, "That status is no longer available in this project."}
		}
	}
	if priority != "" || setAssignee || due != nil {
		assignee, err := slackItemChoice(payload, assigneeField)
		if err != nil {
			return uuid.Nil, err
		}
		email, err := h.slackAssigneeEmail(ctx, tx, key, actor, assignee)
		if err != nil {
			return uuid.Nil, err
		}
		count, err := h.core.BulkEdit(ctx, tx, actor, key, id, priority, setAssignee, email, due)
		if h.core.WrongDates(err) {
			return uuid.Nil, ItemFieldError{"due", "The due date can't be before the start date."}
		}
		if err != nil {
			return uuid.Nil, err
		}
		if count != 1 {
			return uuid.Nil, pgx.ErrNoRows
		}
	}
	if setModule || setCycle {
		current, err := h.core.Item(ctx, tx, actor, key, metadata.Number)
		if err != nil {
			return uuid.Nil, err
		}
		if setModule {
			current.ModuleID, err = slackItemChoice(payload, moduleField)
			if err != nil {
				return uuid.Nil, err
			}
		}
		if setCycle {
			current.CycleID, err = slackItemChoice(payload, cycleField)
			if err != nil {
				return uuid.Nil, err
			}
		}
		err = h.core.PlanItem(ctx, tx, actor, key, id, current.ModuleID, current.CycleID)
		if err != nil {
			return uuid.Nil, err
		}
	}
	return id, nil
}
