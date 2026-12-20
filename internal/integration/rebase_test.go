package integration

import (
	"os"
	"strings"
	"testing"

	"kam/internal/database/migration"

	"github.com/jackc/pgx/v5/pgxpool"
)

// A database the migrations before the fold made, or the first fold into one file a owner, moves onto today's grouped
// migrations: item_activity takes its new name, the functions are written again and the history lists today's
// migrations. One that differs from what today's make is left as it is.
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
	toFold := func() {
		t.Helper()
		for {
			done, err := migration.Applied(ctx, db)
			if err != nil {
				t.Fatal(err)
			}
			if len(done) <= 24 {
				return
			}
			if err := migration.Run(ctx, db, true); err != nil {
				t.Fatal(err)
			}
		}
	}
	toFold()
	// As before the fold: the old name, a function that reads it by that name, and the old history.
	old := func(extra string) {
		t.Helper()
		if _, err := db.Exec(ctx, `ALTER TABLE item_activities RENAME TO item_activity;
ALTER SEQUENCE item_activities_id_seq RENAME TO item_activity_id_seq;
ALTER TABLE item_activity RENAME CONSTRAINT item_activities_pkey TO item_activity_pkey;
CREATE OR REPLACE FUNCTION touch_item() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM 1 FROM item_activity; RETURN NULL; END $$;
DELETE FROM schema_history; INSERT INTO schema_history (owner, number, name, checksum, down) VALUES ('core', 54, '0054_items_table_names.sql', 'old', 'SELECT 1');`+extra); err != nil {
			t.Fatal(err)
		}
	}
	old("ALTER TABLE people ADD COLUMN not_today text")
	if _, err := migration.Rebase(ctx, db); err == nil || !strings.Contains(err.Error(), "not_today") {
		t.Fatal("a database that is not what today's migrations make moved:", err)
	}
	var left string
	if err := db.QueryRow(ctx, "SELECT name FROM schema_history").Scan(&left); err != nil || left != "0054_items_table_names.sql" {
		t.Fatal("the history changed:", left, err)
	}
	if _, err := db.Exec(ctx, "ALTER TABLE people DROP COLUMN not_today"); err != nil {
		t.Fatal(err)
	}
	if moved, err := migration.Rebase(ctx, db); err != nil || !moved {
		t.Fatal("did not move:", moved, err)
	}
	grouped, err := migration.Applied(ctx, db)
	if err != nil || len(grouped) != 24 || grouped[0] != "core/0001" || grouped[23] != "slack/0002" {
		t.Fatal("history:", grouped, err)
	}
	var body string
	if err := db.QueryRow(ctx, "SELECT prosrc FROM pg_proc WHERE proname='touch_item'").Scan(&body); err != nil || strings.Contains(body, "FROM item_activity;") {
		t.Fatal("touch_item was not written again:", body, err)
	}
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}

	// As after the first fold, one file a owner (b34919cf): the names of today, another history.
	toFold()
	if _, err := db.Exec(ctx, `DELETE FROM schema_history; INSERT INTO schema_history (owner, number, name, checksum, down) VALUES
 ('core', 1, '0001_core_tables.sql', 'single', 'SELECT 1'), ('github', 1, '0001_github_tables.sql', 'single', 'SELECT 1'),
 ('slack', 1, '0001_slack_tables.sql', 'single', 'SELECT 1')`); err != nil {
		t.Fatal(err)
	}
	if err := migration.Run(ctx, db, false); err == nil {
		t.Fatal("migration up took the single-file history")
	}
	if moved, err := migration.Rebase(ctx, db); err != nil || !moved {
		t.Fatal("the single-file history did not move:", moved, err)
	}
	if again, err := migration.Applied(ctx, db); err != nil || strings.Join(again, " ") != strings.Join(grouped, " ") {
		t.Fatal("history:", again, err)
	}
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
}
