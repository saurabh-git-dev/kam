package integration

import (
	"os"
	"testing"

	"kam/internal/core/access"
	"kam/internal/core/app"
	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// A sign-in or a proof counts for ten minutes, whichever came later, and a new proof counts again.
func TestStepUp(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_STEPUP_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_STEPUP_DATABASE_URL to an empty test database")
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
	s := access.NewStepUp(&app.App{DB: db})
	var grant uuid.UUID
	if err := db.QueryRow(ctx, `WITH p AS (INSERT INTO people(email,name) VALUES('ann@example.test','Ann') RETURNING id)
 INSERT INTO oauth_grants(app_id,person_id) SELECT 'web',id FROM p RETURNING id`).Scan(&grant); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		signedIn, proved string
		recent           bool
	}{
		{"0 minutes", "", true},
		{"9 minutes", "", true},
		{"11 minutes", "", false},
		{"11 minutes", "9 minutes", true},
		{"30 minutes", "11 minutes", false},
	} {
		proved := "NULL"
		if step.proved != "" {
			proved = "now()-interval '" + step.proved + "'"
		}
		if _, err := db.Exec(ctx, "UPDATE oauth_grants SET created_at=now()-$1::interval, proved_at="+proved+" WHERE id=$2", step.signedIn, grant); err != nil {
			t.Fatal(err)
		}
		if got, err := s.Recent(ctx, grant); err != nil || got != step.recent {
			t.Errorf("signed in %s ago, proved %q ago: recent %v (%v)", step.signedIn, step.proved, got, err)
		}
	}
	if err := s.Prove(ctx, grant); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Recent(ctx, grant); err != nil || !got {
		t.Errorf("a new proof does not count: %v", err)
	}
}
