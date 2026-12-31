package inbox

import (
	"cmp"
	"context"
	"slices"

	"kam/internal/core/inbox/queries"
	"kam/internal/core/notifications/decide"

	"github.com/google/uuid"
)

// PageSize is how many entries one page of an inbox holds at most.
const PageSize = 100

// ListInbox reads one page of a person's inbox, as the inbox shows it. It never marks an entry read.
func ListInbox(ctx context.Context, db queries.DBTX, arg ListParams) ([]Entry, error) {
	rows, err := queries.New(db).ListInbox(ctx, arg)
	withRuns(rows, arg.Actor)
	return rows, err
}

// withRuns gives each entry the old value of the run of changes it ends: the unread changes of one field that one line
// tells of, from the old value of the first to the new value of the last. An entry read, or alone, starts its own.
func withRuns(rows []Entry, recipient uuid.UUID) {
	var unread []int
	for i := range rows {
		rows[i].RunOldValue, rows[i].RunOldColor, rows[i].RunOldIcon = rows[i].OldValue, rows[i].OldColor, rows[i].OldIcon
		if !rows[i].Seen {
			unread = append(unread, i)
		}
	}
	slices.SortFunc(unread, func(a, b int) int { return cmp.Compare(rows[a].ActivityID, rows[b].ActivityID) })
	changes := make([]decide.Change, len(unread))
	for j, i := range unread {
		r := rows[i]
		changes[j] = decide.Change{ID: r.ActivityID, Item: r.ItemID, Field: r.Field, Old: r.OldValue, New: r.NewValue}
		if r.Mentioned {
			changes[j].Mentions = []uuid.UUID{recipient}
		}
	}
	for j, start := range decide.Runs(changes, recipient) {
		first := rows[unread[start]]
		rows[unread[j]].RunOldValue, rows[unread[j]].RunOldColor, rows[unread[j]].RunOldIcon = first.OldValue, first.OldColor, first.OldIcon
	}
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
