package reminders

import (
	"context"
	"time"

	"kam/internal/core/notifications/decide"
	"kam/internal/core/reminders/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Snoozes are the choices a run can be snoozed for.
var Snoozes = []string{"10m", "1h", "3h", "tomorrow"}

// SnoozeRun puts one of the person's runs away until later: it leaves the inbox, comes back unread, and goes to the
// reminder's channels again. The reminder's schedule stays as it is.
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
		return time.Time{}, Refusal{"for", "Snooze for 10m, 1h, 3h or tomorrow."}
	}
	channels, err := s.deliverTo(ctx, s.Queries, person, run.Channels, run.Places)
	if err != nil {
		return time.Time{}, err
	}
	n, err := s.Queries.SnoozeRun(ctx, queries.SnoozeRunParams{ID: id, Person: person, Until: tz(until), Pending: nonNil(channels)})
	if err == nil && n == 0 {
		err = ErrNotFound
	}
	return until, err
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
