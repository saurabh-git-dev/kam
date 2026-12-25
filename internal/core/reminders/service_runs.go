package reminders

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"kam/internal/core/notifications/decide"
	"kam/internal/core/reminders/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// RunDue runs the reminders whose time has come, and says whose they were. Each claim, its run and the move to the next
// time are one transaction, so a reminder runs once for each time even with several kam processes. Missed times are
// not caught up: the next run is the first one after now.
func (s Service) RunDue(ctx context.Context) ([]uuid.UUID, error) {
	var people []uuid.UUID
	for {
		ran, err := s.runBatch(ctx)
		for _, one := range ran {
			if !slices.Contains(people, one) {
				people = append(people, one)
			}
		}
		if err != nil || len(ran) == 0 {
			return people, err
		}
	}
}

func (s Service) runBatch(ctx context.Context) ([]uuid.UUID, error) {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	due, err := q.ClaimDue(ctx, []string{Note})
	if err != nil || len(due) == 0 {
		return nil, err
	}
	now := time.Now()
	people := make([]uuid.UUID, len(due))
	for i, r := range due {
		if err := s.run(ctx, q, r, now); err != nil {
			return nil, err
		}
		people[i] = r.PersonID
	}
	return people, tx.Commit(ctx)
}

func (s Service) run(ctx context.Context, q *queries.Queries, r queries.ClaimDueRow, now time.Time) error {
	var schedule Schedule
	if err := json.Unmarshal(r.Schedule, &schedule); err != nil {
		return err
	}
	zone := decide.Zone(r.OwnerZone)
	if r.TimeZone != "" {
		zone = decide.Zone(r.TimeZone)
	}
	var ends *time.Time
	if r.EndsOn.Valid {
		ends = &r.EndsOn.Time
	}
	next := pgtype.Timestamptz{}
	if at, ok := schedule.Next(now, zone, ends); ok {
		next = pgtype.Timestamptz{Time: at, Valid: true}
	}
	if err := q.MoveNext(ctx, queries.MoveNextParams{ID: r.ID, NextAt: next}); err != nil {
		return err
	}
	return s.sendNote(ctx, q, sending{id: r.ID, person: r.PersonID, due: r.DueAt.Time, body: r.Body, channels: r.Channels, zone: zone, ignoreQuiet: r.IgnoreQuiet})
}

// sending is a run about to be recorded.
type sending struct {
	id, person  uuid.UUID
	due         time.Time
	body        string
	channels    []string
	zone        *time.Location
	ignoreQuiet bool
}

// sendNote records a note's run: the inbox shows it at once, and the channels get it from the delivery round, after
// the person's quiet hours unless the reminder ignores them. The channels are read now, so a change to the person's
// defaults counts for every reminder that names none.
func (s Service) sendNote(ctx context.Context, q *queries.Queries, run sending) error {
	channels, err := s.Usable(ctx, q, run.person, run.channels)
	if err != nil {
		return err
	}
	at, err := deliverAt(ctx, q, run.person, time.Now(), run.zone, run.ignoreQuiet)
	if err != nil {
		return err
	}
	_, err = q.AddRun(ctx, queries.AddRunParams{Reminder: run.id, Person: run.person, DueAt: pgtype.Timestamptz{Time: run.due, Valid: true},
		Status: "sent", Body: run.body, Pending: nonNil(channels), DeliverAt: pgtype.Timestamptz{Time: at, Valid: true}})
	if err == pgx.ErrNoRows {
		return nil
	}
	return err
}

// RunNow runs one of the person's reminders at once, besides its schedule.
func (s Service) RunNow(ctx context.Context, person, id uuid.UUID) (Reminder, error) {
	r, err := s.Get(ctx, person, id)
	if err != nil {
		return Reminder{}, err
	}
	if r.DeletedAt.Valid {
		return Reminder{}, Refusal{"id", "That reminder is deleted. Restore it first."}
	}
	if r.Kind != Note {
		return Reminder{}, Refusal{"kind", "Pilot reminders can't run yet."}
	}
	zone, err := s.zone(ctx, person, r.TimeZone)
	if err != nil {
		return Reminder{}, err
	}
	// Run now is asked for while the person is there: it does not wait for quiet hours.
	run := sending{id: r.ID, person: person, due: time.Now(), body: r.Body, channels: r.Channels, zone: zone, ignoreQuiet: true}
	if err := s.sendNote(ctx, s.Queries, run); err != nil {
		return Reminder{}, err
	}
	return s.Get(ctx, person, id)
}
