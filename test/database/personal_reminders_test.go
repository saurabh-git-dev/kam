package database

import (
	"context"
	"errors"
	"os"
	"testing"

	"kam/internal/core/app"
	"kam/internal/core/reminders"
	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestPersonalReminders checks that a note reminder runs once for each time it is due, moves on to its next time, and
// stays its owner's alone.
func TestPersonalReminders(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_INBOX_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_INBOX_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	owner, other := uuid.New(), uuid.New()
	if _, err := db.Exec(ctx, `WITH x(id,email,name) AS (VALUES ($1::uuid,'pr-owner@example.test','Pia'),($2,'pr-other@example.test','Ole')),
 p AS (INSERT INTO people(id,email,name) SELECT id,email,name FROM x) INSERT INTO members(person_id,role) SELECT id,'member' FROM x`, owner, other); err != nil {
		t.Fatal(err)
	}
	s := reminders.NewService(&app.App{DB: db})
	schedule, err := reminders.ParseSchedule([]byte(`{"kind":"day","at":"09:00"}`))
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Create(ctx, owner, reminders.Input{Kind: reminders.Note, Title: "Water the plants", Body: "The *ficus* too", Schedule: schedule})
	if err != nil {
		t.Fatal(err)
	}
	if !r.NextAt.Valid {
		t.Fatal("a new daily reminder has no next run")
	}
	runs := func() int {
		t.Helper()
		var n int
		if err := db.QueryRow(ctx, "SELECT count(*) FROM reminder_runs WHERE reminder_id=$1", r.ID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	due := func() {
		t.Helper()
		if _, err := db.Exec(ctx, "UPDATE reminders SET next_at=now()-interval '1 minute' WHERE id=$1", r.ID); err != nil {
			t.Fatal(err)
		}
	}

	due()
	people, err := s.RunDue(ctx)
	if err != nil || len(people) != 1 || people[0] != owner || runs() != 1 {
		t.Fatalf("ran for %v, %d runs: %v", people, runs(), err)
	}
	if again, err := s.RunDue(ctx); err != nil || len(again) != 0 || runs() != 1 {
		t.Fatalf("ran again: %v %v", again, err)
	}
	after, err := s.Get(ctx, owner, r.ID)
	if err != nil || !after.NextAt.Valid || !after.NextAt.Time.After(r.NextAt.Time.AddDate(0, 0, -1)) || after.LastStatus != "sent" {
		t.Fatalf("after its run: %+v %v", after, err)
	}

	// Nobody else reads, changes, removes or runs it.
	if _, err := s.Get(ctx, other, r.ID); !errors.Is(err, reminders.ErrNotFound) {
		t.Error("another person read it:", err)
	}
	title := "Mine now"
	if _, err := s.Edit(ctx, other, r.ID, reminders.Change{Title: &title}); !errors.Is(err, reminders.ErrNotFound) {
		t.Error("another person changed it:", err)
	}
	if _, err := s.Remove(ctx, other, r.ID); !errors.Is(err, reminders.ErrNotFound) {
		t.Error("another person removed it:", err)
	}
	if _, err := s.RunNow(ctx, other, r.ID); !errors.Is(err, reminders.ErrNotFound) {
		t.Error("another person ran it:", err)
	}

	// Paused or removed, it does not run; restored, it runs again.
	paused := true
	if _, err := s.Edit(ctx, owner, r.ID, reminders.Change{Paused: &paused}); err != nil {
		t.Fatal(err)
	}
	due()
	if _, err := s.RunDue(ctx); err != nil || runs() != 1 {
		t.Fatalf("a paused reminder ran: %d %v", runs(), err)
	}
	if _, err := s.Remove(ctx, owner, r.ID); err != nil {
		t.Fatal(err)
	}
	if list, err := s.List(ctx, owner, false); err != nil || len(list) != 0 {
		t.Fatalf("a removed reminder is listed: %+v %v", list, err)
	}
	if _, err := s.RunDue(ctx); err != nil || runs() != 1 {
		t.Fatalf("a removed reminder ran: %d %v", runs(), err)
	}
	paused = false
	if _, err := s.Restore(ctx, owner, r.ID); err != nil {
		t.Fatal(err)
	}
	back, err := s.Edit(ctx, owner, r.ID, reminders.Change{Paused: &paused})
	if err != nil || !back.NextAt.Valid {
		t.Fatalf("restored and on again: %+v %v", back, err)
	}

	// A Pilot reminder past the cap is refused.
	s.PilotCap = func(context.Context) int { return 0 }
	var refusal reminders.Refusal
	if _, err := s.Create(ctx, owner, reminders.Input{Kind: reminders.Pilot, Title: "Today", Body: "My tasks due today", Schedule: schedule}); !errors.As(err, &refusal) {
		t.Error("a Pilot reminder past the cap was made:", err)
	}
}
