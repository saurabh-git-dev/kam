package notifications

// What other parts of kam may read and change in notifications. Each runs on db: the database, or the transaction
// of the caller's change.

import (
	"context"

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

// Sends the reminders that are due, once each, and says how many.
func SendReminders(ctx context.Context, db queries.DBTX) (int32, error) {
	return queries.New(db).SendReminders(ctx)
}
