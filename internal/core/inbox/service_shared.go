package inbox

import (
	"context"

	"kam/internal/core/inbox/queries"
)

// PageSize is how many entries one page of an inbox holds at most.
const PageSize = 100

// ListInbox reads one page of a person's inbox, as the inbox shows it. It never marks an entry read.
func ListInbox(ctx context.Context, db queries.DBTX, arg ListParams) ([]Entry, error) {
	return queries.New(db).ListInbox(ctx, arg)
}

// ReminderEntry is a run of one of the person's own reminders, as the inbox shows it.
type ReminderEntry = queries.ReminderEntriesRow

// ReminderParams picks a page of the person's reminder runs.
type ReminderParams = queries.ReminderEntriesParams

// ListReminders reads one page of the runs of a person's own reminders in their inbox, none while their role has no
// reminders. It never marks a run read.
func ListReminders(ctx context.Context, db queries.DBTX, arg ReminderParams) ([]ReminderEntry, error) {
	return queries.New(db).ReminderEntries(ctx, arg)
}
