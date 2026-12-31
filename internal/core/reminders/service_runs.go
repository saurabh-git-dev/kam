package reminders

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"kam/internal/core/notifications"
	"kam/internal/core/notifications/decide"
	"kam/internal/core/reminders/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// RunDue runs the reminders whose time has come, and says whose they were. Each claim, its run and the move to the next
// time are one transaction, so a reminder runs once for each time even with several kam processes. Missed times are
// not caught up: the next run is the first one after now. Pilot answers its reminders after their claim is committed,
// one at a time.
func (s Service) RunDue(ctx context.Context) ([]uuid.UUID, error) {
	var people []uuid.UUID
	for {
		ran, pilot, err := s.runBatch(ctx)
		for _, one := range ran {
			if !slices.Contains(people, one) {
				people = append(people, one)
			}
		}
		for _, p := range pilot {
			if err := s.runPilot(ctx, p); err != nil {
				return people, err
			}
		}
		if err != nil || len(ran) == 0 {
			return people, err
		}
	}
}

func (s Service) runBatch(ctx context.Context) ([]uuid.UUID, []pilotRun, error) {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	due, err := q.ClaimDue(ctx, []string{Note, Pilot})
	if err != nil || len(due) == 0 {
		return nil, nil, err
	}
	now := time.Now()
	people := make([]uuid.UUID, len(due))
	var pilot []pilotRun
	for i, r := range due {
		run, err := s.run(ctx, tx, r, now)
		if err != nil {
			return nil, nil, err
		}
		if run != 0 {
			pilot = append(pilot, pilotRun{run: run, row: r})
		}
		people[i] = r.PersonID
	}
	return people, pilot, tx.Commit(ctx)
}

// run moves the reminder on to its next time and records this one. A Pilot run starts as running, and its number is
// returned to be answered after the claim; 0 is none.
func (s Service) run(ctx context.Context, tx pgx.Tx, r queries.ClaimDueRow, now time.Time) (int64, error) {
	q := s.Queries.WithTx(tx)
	var schedule Schedule
	if err := json.Unmarshal(r.Schedule, &schedule); err != nil {
		return 0, err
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
		return 0, err
	}
	if r.Kind == Pilot {
		added, err := q.AddRun(ctx, queries.AddRunParams{Reminder: r.ID, Person: r.PersonID, DueAt: r.DueAt, Status: "running"})
		if err == pgx.ErrNoRows {
			return 0, nil
		}
		return added.ID, err
	}
	if err := s.sendNote(ctx, tx, sending{id: r.ID, person: r.PersonID, due: r.DueAt.Time, body: r.Body, channels: r.Channels, places: r.Places}); err != nil {
		return 0, err
	}
	if next.Valid {
		return 0, nil
	}
	return 0, q.FinishReminder(ctx, r.ID)
}

// sending is a run about to be recorded.
type sending struct {
	id, person uuid.UUID
	due        time.Time
	body       string
	channels   []string
	places     []byte
}

// sendNote records a note's run in db: the inbox shows it at once, and the notification service sends it to its
// channels now. A reminder is something the person asked for at that time, so quiet hours do not hold it. The channels
// are read now, so a change to the person's defaults counts for every reminder that names none.
func (s Service) sendNote(ctx context.Context, db queries.DBTX, run sending) error {
	q := queries.New(db)
	channels, err := s.deliverTo(ctx, q, run.person, run.channels, run.places)
	if err != nil {
		return err
	}
	added, err := q.AddRun(ctx, queries.AddRunParams{Reminder: run.id, Person: run.person, DueAt: pgtype.Timestamptz{Time: run.due, Valid: true},
		Status: "sent", Body: run.body})
	if err == pgx.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	return notifications.SendEntry(ctx, db, run.person, added.EntryID, channels, nil)
}

// RunNow runs one of the person's reminders at once, besides its schedule.
func (s Service) RunNow(ctx context.Context, person, id uuid.UUID) (Reminder, error) {
	r, err := s.Get(ctx, person, id)
	if err != nil {
		return Reminder{}, err
	}
	if r.DeletedAt.Valid {
		return Reminder{}, Refusal{Field: "id", Detail: "That reminder is deleted. Restore it first."}
	}
	if r.Kind == Pilot {
		// Pilot answers in the background round, as at the reminder's own time.
		n, err := s.Queries.StartNow(ctx, queries.StartNowParams{ID: id, Person: person})
		if err == nil && n == 0 {
			err = Refusal{Field: "paused", Detail: "Turn the reminder on first."}
		}
		if err != nil {
			return Reminder{}, err
		}
		return s.Get(ctx, person, id)
	}
	places, err := json.Marshal(r.stored)
	if err != nil {
		return Reminder{}, err
	}
	run := sending{id: r.ID, person: person, due: time.Now(), body: r.Body, channels: r.Channels, places: places}
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return Reminder{}, err
	}
	defer tx.Rollback(ctx)
	if err := s.sendNote(ctx, tx, run); err != nil {
		return Reminder{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Reminder{}, err
	}
	return s.Get(ctx, person, id)
}
