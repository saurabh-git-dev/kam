package reminders

import (
	"context"
	"time"

	"kam/internal/core/notifications"
	"kam/internal/core/notifications/decide"
	"kam/internal/core/reminders/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Snoozes are the choices a run can be snoozed for.
var Snoozes = []string{"10m", "1h", "3h", "tomorrow"}

// SnoozeRun puts one of the person's runs away until later: it leaves the inbox, comes back unread, and goes to the
// reminder's channels again at that time, as they are then chosen. The reminder's schedule stays as it is.
func (s Service) SnoozeRun(ctx context.Context, person uuid.UUID, id int64, choice string) (time.Time, error) {
	run, err := s.Queries.RunOf(ctx, queries.RunOfParams{ID: id, Person: person})
	if err == pgx.ErrNoRows {
		return time.Time{}, ErrNotFound
	}
	if err != nil {
		return time.Time{}, err
	}
	name := run.TimeZone
	if name == "" {
		name = run.OwnerZone
	}
	until, ok := snoozeUntil(choice, time.Now(), decide.Zone(name))
	if !ok {
		return time.Time{}, Refusal{Field: "for", Detail: "Snooze for 10m, 1h, 3h or tomorrow."}
	}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return time.Time{}, err
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	channels, err := s.deliverTo(ctx, q, person, run.Channels, run.Places)
	if err != nil {
		return time.Time{}, err
	}
	entry, err := q.SnoozeRun(ctx, queries.SnoozeRunParams{ID: id, Person: person, Until: tz(until)})
	if err == pgx.ErrNoRows {
		return time.Time{}, ErrNotFound
	}
	if err != nil {
		return time.Time{}, err
	}
	if err := notifications.SendEntry(ctx, tx, person, entry, channels, &until); err != nil {
		return time.Time{}, err
	}
	return until, tx.Commit(ctx)
}

// snoozeUntil is when a snooze of this choice ends: tomorrow is 09:00 of the next day in the zone.
func snoozeUntil(choice string, now time.Time, zone *time.Location) (time.Time, bool) {
	switch choice {
	case "10m":
		return now.Add(10 * time.Minute), true
	case "1h":
		return now.Add(time.Hour), true
	case "3h":
		return now.Add(3 * time.Hour), true
	case "tomorrow":
		day := decide.WallClock(now, zone).Truncate(day).AddDate(0, 0, 1)
		return decide.InZone(day.Add(9*time.Hour), zone), true
	}
	return time.Time{}, false
}

func tz(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

// Move moves one of the person's one-time reminders to later from now, by a snooze's choice. A repeating one keeps its
// schedule, which only the reminder's own form changes.
func (s Service) Move(ctx context.Context, person, id uuid.UUID, choice string) (Reminder, error) {
	r, err := s.Get(ctx, person, id)
	if err != nil {
		return Reminder{}, err
	}
	if r.Schedule.Kind != "once" {
		return Reminder{}, Refusal{Field: "schedule", Detail: "Only a one-time reminder moves from here. Change its schedule on the Reminders page."}
	}
	zone, err := s.zone(ctx, person, r.TimeZone)
	if err != nil {
		return Reminder{}, err
	}
	until, ok := snoozeUntil(choice, time.Now(), zone)
	if !ok {
		return Reminder{}, Refusal{Field: "for", Detail: "Move it by 10m, 1h, 3h or tomorrow."}
	}
	schedule := Schedule{Kind: "once", At: until.In(zone).Format(onceLayout)}
	return s.Edit(ctx, person, id, Change{Schedule: &schedule})
}
