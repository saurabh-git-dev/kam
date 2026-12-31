package notifications

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"kam/internal/core/notifications/decide"
	"kam/internal/core/notifications/queries"
)

// SystemSender is named as the one who did what kam does by its own rules, such as a reminder. Nobody signs in as it.
var SystemSender = uuid.MustParse("00000000-0000-4000-8000-000000000003")

// QueueForPeople has the notification job tell these people of a change, as their rules say, in the transaction that made
// it, such as an assignee reminded that work is due.
func QueueForPeople(ctx context.Context, db queries.DBTX, activity int64, people []uuid.UUID) error {
	return queries.New(db).QueueFor(ctx, queries.QueueForParams{ActivityID: activity, Recipients: people})
}

// CancelUndone drops the notifications of undone changes, and of the changes that undid them for whoever was not told
// of the first.
func CancelUndone(ctx context.Context, db queries.DBTX, undone, reverted []int64) error {
	return queries.New(db).CancelUndoneMessages(ctx, queries.CancelUndoneMessagesParams{Undone: undone, Reverted: reverted})
}

// SendReminders tells the assignees of work due tomorrow or today, or overdue up to three days, once each by their
// own day, and says how many it reminded. The notification job tells them as their rules say.
func SendReminders(ctx context.Context, db Starter) (int, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }() // After Commit this does nothing.
	q := queries.New(tx)
	rows, err := q.ReminderCandidates(ctx)
	if err != nil {
		return 0, err
	}
	reminded := map[int64][]uuid.UUID{}
	var order []int64
	sent := 0
	for _, r := range rows {
		local := r.Now.Time.In(decide.Zone(r.TimeZone))
		today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
		kind, ok := decide.ReminderKind(r.DueDate.Time, today)
		if !ok {
			continue
		}
		added, err := q.AddReminder(ctx, queries.AddReminderParams{ItemID: r.ItemID, PersonID: r.PersonID, Kind: kind, DueOn: r.DueDate})
		if err != nil {
			return 0, err
		}
		if added == 0 {
			continue
		}
		change, err := q.ReminderChange(ctx, queries.ReminderChangeParams{ItemID: r.ItemID, Kind: kind, DueOn: r.DueDate, Actor: SystemSender})
		if err != nil {
			return 0, err
		}
		if reminded[change] == nil {
			order = append(order, change)
		}
		reminded[change] = append(reminded[change], r.PersonID)
		sent++
	}
	for _, change := range order {
		if err := QueueForPeople(ctx, tx, change, reminded[change]); err != nil {
			return 0, err
		}
	}
	return sent, tx.Commit(ctx)
}

// TakeBackUnread takes back what tells of a change that was undone before it was read, such as a reaction taken back:
// the job that would tell of it, what waits for the inbox or another channel, and every unread inbox entry. Entries
// already read stay, and so does the change itself.
func TakeBackUnread(ctx context.Context, db queries.DBTX, activity int64) error {
	return queries.New(db).TakeBackUnread(ctx, activity)
}

// SendEntry has the person's entry, of a note kind, go to these channels at that time, or at once without one, each
// tried afresh. What waited for it in other channels goes. Quiet hours do not apply: its area chose the time.
func SendEntry(ctx context.Context, db DB, person uuid.UUID, entry int64, channels []string, at *time.Time) error {
	add := queries.SendEntryParams{Entry: entry, Person: person, Providers: channels}
	if channels == nil {
		add.Providers = []string{}
	}
	if at != nil {
		add.DueAt = pgtype.Timestamptz{Time: *at, Valid: true}
	}
	return queries.New(db).SendEntry(ctx, add)
}
