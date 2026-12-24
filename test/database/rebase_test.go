package database

import (
	"os"
	"strings"
	"testing"

	"kam/internal/database/migration"

	"github.com/jackc/pgx/v5/pgxpool"
)

// A database the migrations before the last fold made moves onto today's: the functions are written
// again and the history lists today's migrations. One that differs from what today's make is left as it is.
func TestRebase(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_REBASE_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_REBASE_DATABASE_URL to an empty test database")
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
	if moved, err := migration.Rebase(ctx, db); err != nil || moved {
		t.Fatal("a database on today's migrations moved:", moved, err)
	}
	// The old migrations made what the fold makes, without the migrations after it.
	for {
		done, err := migration.Applied(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		if len(done) == 0 {
			break
		}
		if err := migration.Run(ctx, db, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := migration.RunFold(ctx, db); err != nil {
		t.Fatal(err)
	}
	folded, err := migration.Applied(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	// As before the fold: the same tables, with changed files and later ones in the history.
	if _, err := db.Exec(ctx, `UPDATE schema_history SET checksum='old', down='SELECT 1';
INSERT INTO schema_history (owner, number, name, checksum, down) VALUES ('core', 22, '0022_accounts_bots.sql', 'old', 'SELECT 1'), ('core', 23, '0023_codehosts_bots.sql', 'old', 'SELECT 1');
CREATE OR REPLACE FUNCTION touch_item() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM 'before the fold'; RETURN NULL; END $$;
ALTER TABLE people ADD COLUMN not_today text`); err != nil {
		t.Fatal(err)
	}
	if err := migration.Run(ctx, db, false); err == nil {
		t.Fatal("migration up took the history of before the fold")
	}
	if _, err := migration.Rebase(ctx, db); err == nil || !strings.Contains(err.Error(), "not_today") {
		t.Fatal("a database that is not what today's migrations make moved:", err)
	}
	var left int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM schema_history WHERE checksum='old'").Scan(&left); err != nil || left != len(folded)+2 {
		t.Fatal("the history changed:", left, err)
	}
	if _, err := db.Exec(ctx, "ALTER TABLE people DROP COLUMN not_today"); err != nil {
		t.Fatal(err)
	}
	if moved, err := migration.Rebase(ctx, db); err != nil || !moved {
		t.Fatal("did not move:", moved, err)
	}
	if again, err := migration.Applied(ctx, db); err != nil || strings.Join(again, " ") != strings.Join(folded, " ") {
		t.Fatal("history:", again, err)
	}
	var body string
	if err := db.QueryRow(ctx, "SELECT prosrc FROM pg_proc WHERE proname='touch_item'").Scan(&body); err != nil || strings.Contains(body, "before the fold") {
		t.Fatal("touch_item was not written again:", body, err)
	}
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
}
