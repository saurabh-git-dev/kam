package notifications

import (
	"context"

	"github.com/google/uuid"

	"kam/internal/core/notifications/queries"
)

type (
	DuePushRow = queries.DuePushRow
)

func DuePush(ctx context.Context, db queries.DBTX) ([]DuePushRow, error) {
	return queries.New(db).DuePush(ctx)
}

func ExpireNotifications(ctx context.Context, db queries.DBTX) error {
	return queries.New(db).ExpireNotifications(ctx)
}

// SystemSender is named as the one who did what kam does by its own rules, such as a reminder. Nobody signs in as it.
var SystemSender = uuid.MustParse("00000000-0000-4000-8000-000000000003")

// Sends the reminders that are due, once each, and says how many.
func SendReminders(ctx context.Context, db queries.DBTX) (int32, error) {
	return queries.New(db).SendReminders(ctx)
}
