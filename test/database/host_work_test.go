package database

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/core/app"
	hostservice "kam/internal/core/host"
	projectsq "kam/internal/core/projects/queries"
	"kam/internal/core/reminders"
	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// A unit of work of the host services commits what its function did when it answers nil, and rolls it back on an
// error, a panic or a failed commit. A part of it fails alone, and is undone when the unit fails.
func TestHostWork(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_HOST_WORK_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_HOST_WORK_DATABASE_URL to an empty test database")
	}
	ctx := t.Context()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	var initialized bool
	if err := db.QueryRow(ctx, "SELECT to_regclass('people') IS NOT NULL").Scan(&initialized); err != nil || initialized {
		t.Fatalf("need an empty test database: %v", err)
	}
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	owner := uuid.New()
	if _, err := db.Exec(ctx, `WITH p AS (INSERT INTO people(id,email,name) VALUES ($1,'owner@example.test','Casey') RETURNING id)
 INSERT INTO members(person_id,role) SELECT id,'member' FROM p`, owner); err != nil {
		t.Fatal(err)
	}
	project, err := newTestQueries(db).CreateProject(ctx, projectsq.CreateProjectParams{Key: "TST", Name: "Test work", CreatorID: owner})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO work_items(id,project_id,number,title,state_id,created_by) SELECT $1,$2,1,'Start',id,$3 FROM project_states WHERE project_id=$2 ORDER BY position LIMIT 1",
		uuid.New(), project.ID, owner); err != nil {
		t.Fatal(err)
	}
	core := hostservice.NewService(&app.App{DB: db})
	services := core.Services("chatkind")
	title := func() string {
		t.Helper()
		var got string
		if err := db.QueryRow(ctx, "SELECT title FROM work_items WHERE number=1").Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	rename := func(work host.Work, to string) error {
		_, err := work.Tx().Exec(ctx, "UPDATE work_items SET title=$1 WHERE number=1", to)
		return err
	}
	failed := errors.New("refused")

	if err := services.InTx(ctx, func(work host.Work) error { return rename(work, "Committed") }); err != nil || title() != "Committed" {
		t.Fatalf("a unit that answers nil commits: %v, %s", err, title())
	}
	err = services.InTx(ctx, func(work host.Work) error {
		if err := rename(work, "Refused"); err != nil {
			return err
		}
		return failed
	})
	if !errors.Is(err, failed) || title() != "Committed" {
		t.Fatalf("a unit that answers an error rolls back and answers it: %v, %s", err, title())
	}
	func() {
		defer func() {
			if recover() != "boom" {
				t.Fatal("a unit that panics panics again")
			}
		}()
		_ = services.InTx(ctx, func(work host.Work) error {
			if err := rename(work, "Panicked"); err != nil {
				return err
			}
			panic("boom")
		})
	}()
	if title() != "Committed" {
		t.Fatalf("a unit that panics rolls back: %s", title())
	}
	err = services.InTx(ctx, func(work host.Work) error {
		if err := rename(work, "Broken"); err != nil {
			return err
		}
		_, _ = work.Tx().Exec(ctx, "SELECT 1/0") // fails the transaction, and the unit does not say so
		return nil
	})
	if err == nil || title() != "Committed" {
		t.Fatalf("a failed commit is answered: %v, %s", err, title())
	}

	err = services.InTx(ctx, func(work host.Work) error {
		if err := rename(work, "Outer"); err != nil {
			return err
		}
		inner := work.InTx(ctx, func(part host.Work) error {
			if err := rename(part, "Inner"); err != nil {
				return err
			}
			return failed
		})
		if !errors.Is(inner, failed) {
			t.Errorf("a failed part answers its error: %v", inner)
		}
		item, err := work.As(owner).Items.Item(ctx, "TST", 1)
		if err != nil || item.Title != "Outer" {
			t.Errorf("a lookup in the unit sees its writes, without the failed part's: %v, %s", err, item.Title)
		}
		return nil
	})
	if err != nil || title() != "Outer" {
		t.Fatalf("a failed part leaves the unit's writes, and the unit commits: %v, %s", err, title())
	}
	err = services.InTx(ctx, func(work host.Work) error {
		if err := work.InTx(ctx, func(part host.Work) error { return rename(part, "Part") }); err != nil {
			return err
		}
		return failed
	})
	if !errors.Is(err, failed) || title() != "Outer" {
		t.Fatalf("a part that succeeded is undone when the unit fails: %v, %s", err, title())
	}

	err = services.InTx(ctx, func(work host.Work) error {
		return work.InTx(ctx, func(part host.Work) error {
			var via string
			if err := part.Tx().QueryRow(ctx, "SELECT current_setting('app.via',true)").Scan(&via); err != nil {
				return err
			}
			if via != "chat:chatkind" {
				t.Errorf("what a unit changes shows as made in the provider's service, also in a part: %q", via)
			}
			return nil
		})
	})
	if err != nil {
		t.Fatal(err)
	}

	err = services.InTx(ctx, func(work host.Work) error {
		if _, err := work.People().Sender(ctx, owner); err != nil {
			return err
		}
		other, err := db.Begin(ctx)
		if err != nil {
			return err
		}
		defer other.Rollback(ctx)
		if _, err := other.Exec(ctx, "SET LOCAL lock_timeout='100ms'"); err != nil {
			return err
		}
		if _, err := other.Exec(ctx, "UPDATE people SET active=false WHERE id=$1", owner); err == nil {
			t.Error("the sender in a unit is kept as they are until it ends")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if sender, err := services.People.Sender(ctx, owner); err != nil || sender.ID != owner {
		t.Fatalf("the sender outside a unit is a lookup: %v, %v", err, sender)
	}

	later := time.Now().UTC().Add(48 * time.Hour).Format("2006-01-02T15:04")
	reminder, err := core.Reminders.Create(ctx, owner, reminders.Input{Kind: reminders.Note, Title: "Water the plants", Body: "Water them.",
		Schedule: reminders.Schedule{Kind: "once", Every: 1, At: later}, TimeZone: "UTC"})
	if err != nil {
		t.Fatal(err)
	}
	err = services.InTx(ctx, func(work host.Work) error {
		if _, err := work.As(owner).Reminders.CancelReminder(ctx, reminder.ID); err != nil {
			return err
		}
		return failed
	})
	if kept, getErr := services.As(owner).Reminders.Reminder(ctx, reminder.ID); !errors.Is(err, failed) || getErr != nil || kept.Removed {
		t.Fatalf("a reminder changed in a unit that fails is kept: %v, %v, %+v", err, getErr, kept)
	}

	err = services.InTx(ctx, func(work host.Work) error {
		_, err := work.As(uuid.Nil).Items.Item(ctx, "TST", 1)
		return err
	})
	if !errors.Is(err, host.ErrNoActor) {
		t.Fatalf("services bound to nobody in a unit answer ErrNoActor: %v", err)
	}
	if err := (host.Services{}).InTx(context.Background(), func(host.Work) error { return nil }); !errors.Is(err, host.ErrNoHost) {
		t.Fatalf("a Plug without host services runs no unit: %v", err)
	}
}
