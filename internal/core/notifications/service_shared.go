package notifications

import (
	"context"
	"time"

	"github.com/google/uuid"

	"kam/internal/core/notifications/decide"
	"kam/internal/core/notifications/queries"
)

// SystemSender is named as the one who did what kam does by its own rules, such as a reminder. Nobody signs in as it.
var SystemSender = uuid.MustParse("00000000-0000-4000-8000-000000000003")

// TellOnly has the notification job tell these people of a change, as their rules say, in the transaction that made
// it, such as whoever switched on what a held merge did not complete.
func TellOnly(ctx context.Context, db queries.DBTX, activity int64, people []uuid.UUID) error {
	return queries.New(db).QueueFor(ctx, queries.QueueForParams{ActivityID: activity, Recipients: people})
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
		if err := TellOnly(ctx, tx, change, reminded[change]); err != nil {
			return 0, err
		}
	}
	return sent, tx.Commit(ctx)
}
