package database

import (
	"os"
	"testing"

	"kam/internal/database/migration"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// The saved fields of an action say session, not chat, for a file that came from the session, and taking the
// migration back says chat again.
func TestPilotFileSessionMove(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_PILOT_FILE_MOVE_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_PILOT_FILE_MOVE_DATABASE_URL to an empty test database")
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
	query := func(sql string, args ...any) string {
		t.Helper()
		var got string
		if err := db.QueryRow(ctx, sql, args...).Scan(&got); err != nil {
			t.Fatal(err)
		}
		return got
	}
	moved := "SELECT EXISTS(SELECT FROM schema_history WHERE owner='core' AND name='0056_pilot_actions_file_session.sql')::text"
	takeBack := func() {
		t.Helper()
		for query(moved) == "true" {
			if err := migration.Run(ctx, db, true); err != nil {
				t.Fatal(err)
			}
		}
	}
	takeBack()

	person, session, action := uuid.New(), uuid.New(), uuid.New()
	if _, err := db.Exec(ctx, "INSERT INTO people(id,email,name) VALUES ($1,'owner@example.test','Casey')", person); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO pilot_sessions(id,person_id) VALUES ($1,$2)", session, person); err != nil {
		t.Fatal(err)
	}
	old := `[{"name": "title", "new": "Fix login", "old": ""}, {"file": {"chat": "` + session.String() + `", "size": 7, "mediaType": "image/png"}, "name": "file", "new": "f1", "old": ""}, {"file": {"item": "i1", "size": 3, "project": "TST", "mediaType": "text/plain"}, "name": "file", "new": "f2", "old": ""}]`
	if _, err := db.Exec(ctx, "INSERT INTO pilot_actions(id,session_id,call_id,position,input,expires_at) VALUES ($1,$2,'c1',0,$3,now()+interval '1 day')", action, session, old); err != nil {
		t.Fatal(err)
	}
	input := "SELECT input::text FROM pilot_actions WHERE id=$1"

	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	want := `[{"new": "Fix login", "old": "", "name": "title"}, {"new": "f1", "old": "", "file": {"size": 7, "session": "` + session.String() + `", "mediaType": "image/png"}, "name": "file"}, {"new": "f2", "old": "", "file": {"item": "i1", "size": 3, "project": "TST", "mediaType": "text/plain"}, "name": "file"}]`
	if got := query(input, action); got != want {
		t.Fatalf("the fields moved as\n%s, want\n%s", got, want)
	}
	takeBack()
	if got, back := query(input, action), query("SELECT $1::jsonb::text", old); got != back {
		t.Fatalf("the fields came back as\n%s, want\n%s", got, back)
	}
}
