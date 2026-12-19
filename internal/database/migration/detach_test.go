package migration

import (
	"bytes"
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// An integration out of the build gives up its ties to core's tables and gets them back when it returns; dropped, it
// leaves nothing behind.
func TestDetach(t *testing.T) {
	url := os.Getenv("KAM_TEST_DETACH_DATABASE_URL")
	if url == "" {
		t.Skip("KAM_TEST_DETACH_DATABASE_URL is not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	count := func(sql string, args ...any) int {
		t.Helper()
		var n int
		if err := db.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	ties := func() (on, keys int) {
		return count(`SELECT count(*) FROM pg_trigger t JOIN pg_class c ON c.oid=t.tgrelid
WHERE t.tgname LIKE 'slack\_%' AND c.relname NOT LIKE 'slack\_%' AND t.tgenabled<>'D'`),
			count(`SELECT count(*) FROM pg_constraint con JOIN pg_class s ON s.oid=con.conrelid JOIN pg_class d ON d.oid=con.confrelid
WHERE con.contype='f' AND s.relname LIKE 'slack\_%' AND d.relname NOT LIKE 'slack\_%'`)
	}
	on, keys := ties()
	if on == 0 || keys == 0 {
		t.Fatal("Slack has no ties to core to test with", on, keys)
	}
	step := func(fn func(context.Context, pgx.Tx, string) error) {
		t.Helper()
		tx, err := db.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if err := fn(ctx, tx, "slack"); err != nil {
			t.Fatal(err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}
	step(detach)
	step(detach)
	if a, b := ties(); a != 0 || b != 0 {
		t.Fatal("still tied to core", a, b)
	}
	if n := count("SELECT count(*) FROM schema_detached WHERE owner='slack'"); n != on+keys {
		t.Fatal("kept", n, "of", on+keys)
	}
	if n := count("SELECT count(*) FROM admin_notices WHERE kind='integration_removed:slack' AND dismissed_at IS NULL"); n != 1 {
		t.Fatal("notices", n)
	}
	if err := Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	if a, b := ties(); a != on || b != keys || count("SELECT count(*) FROM schema_detached") != 0 {
		t.Fatal("not put back", a, b)
	}
	if n := count("SELECT count(*) FROM admin_notices WHERE kind='integration_removed:slack' AND dismissed_at IS NULL"); n != 0 {
		t.Fatal("the notice stays", n)
	}

	// An integration that is gone for good: its tables, a trigger on core's and a foreign key into core's.
	if _, err := db.Exec(ctx, `CREATE TABLE gone_things (person_id uuid REFERENCES people(id), note text);
CREATE FUNCTION gone_touch() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NULL; END $$;
CREATE TRIGGER gone_touch AFTER UPDATE ON people FOR EACH ROW EXECUTE FUNCTION gone_touch();
INSERT INTO gone_things(note) VALUES ('kept in the file');
INSERT INTO schema_history(owner,number,name,checksum,down) VALUES ('gone',1,'0001_gone_tables.sql','x','DROP TABLE gone_things')`); err != nil {
		t.Fatal(err)
	}
	if err := Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	if n := count("SELECT count(*) FROM schema_detached WHERE owner='gone'"); n != 2 {
		t.Fatal("gone kept", n)
	}
	if err := Drop(ctx, db, "slack", &bytes.Buffer{}); err == nil {
		t.Fatal("an integration of the build was dropped")
	}
	var backup bytes.Buffer
	if err := Drop(ctx, db, "gone", &backup); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(backup.String(), "kept in the file") {
		t.Fatal("backup:", backup.String())
	}
	if n := count(`SELECT (SELECT count(*) FROM pg_class WHERE relname LIKE 'gone\_%')+(SELECT count(*) FROM pg_proc WHERE proname LIKE 'gone\_%')
 +(SELECT count(*) FROM pg_trigger WHERE tgname LIKE 'gone\_%')+(SELECT count(*) FROM schema_history WHERE owner='gone')
 +(SELECT count(*) FROM schema_detached)`); n != 0 {
		t.Fatal("left of gone:", n)
	}
}
