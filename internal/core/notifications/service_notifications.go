package notifications

import (
	"context"
	"strings"

	"kam/internal/core/inbox"
	"kam/internal/core/notifications/queries"

	"github.com/google/uuid"
)

func (s Service) ClaimAlerts(ctx context.Context, person uuid.UUID, push bool) ([]inbox.Entry, error) {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	ids, err := q.ClaimWebNotifications(ctx, person)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.Inbox.List(ctx, tx, inbox.ListParams{Actor: person, WebOnly: true, Ids: ids})
	if err != nil {
		return nil, err
	}
	batch := queries.FinishWebNotificationsParams{PersonID: person, Ids: ids}
	if push {
		err = q.LeasePush(ctx, queries.LeasePushParams(batch))
	} else {
		err = q.FinishWebNotifications(ctx, batch)
	}
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return rows, nil
}

func LegacyWebAction(row inbox.Entry) string {
	before, after := strings.TrimSpace(row.OldValue), strings.TrimSpace(row.NewValue)
	name, own := strings.CutPrefix(row.Field, "field:")
	if own {
		row.Field = "own field"
	}
	switch row.Field {
	case "own field", "state", "priority", "module", "cycle", "start date", "due date":
		field := row.Field
		if own {
			field = name
		}
		if field == "state" {
			field = "status"
		}
		if after == "" {
			return "Cleared " + field
		}
		if before == "" {
			return "Set " + field + " to " + after
		}
		return "Changed " + field + " " + before + " → " + after
	case "assignee", "also assigned":
		if after != "" {
			return "Assigned " + after
		}
		if before != "" {
			return "Unassigned " + before
		}
		return "Updated assignees"
	case "created":
		return "Created and assigned this to you"
	case "comment":
		if row.Mentioned {
			return "Mentioned you — " + strings.Join(strings.Fields(after), " ")
		}
		if row.Reply {
			return "Replied — " + strings.Join(strings.Fields(after), " ")
		}
		return "Commented — " + strings.Join(strings.Fields(after), " ")
	case "label":
		if after != "" {
			return "Added label " + after
		}
		return "Removed label " + before
	case "moved":
		return "Moved from " + before + " to " + after
	case "archive":
		if after != "" {
			return "Archived this item"
		}
		return "Restored this item"
	case "blocked":
		if after == "unblocked" {
			return "Nothing blocks this item any more"
		}
		return "This item is blocked"
	case "merge":
		return "Merged, but other work still blocks this item"
	case "reminder":
		if after == "overdue" {
			return "Reminder: this was due " + before + " and is not done yet"
		}
		return "Reminder: this is due " + before
	case "snooze":
		if after != "" {
			return "Snoozed this item"
		}
		return "Removed the snooze"
	case "title", "description":
		if row.Mentioned {
			return "Mentioned you in the description"
		}
		return "Updated the " + row.Field
	default:
		return "Updated this item"
	}
}
