package database

import (
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"kam/internal/core/ai"
	"kam/internal/core/app"
	"kam/internal/core/notifications"
	"kam/internal/database/migration"
	"kam/internal/integrations/all"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// beforeFold is the database the migrations before the next fold make, schema and first rows, as pg_dump wrote it.
// Write it with KAM_WRITE_BEFORE_FOLD=1 bash scripts/test-db.sh -run TestFold ./test/database just before the old
// migrations are deleted. Until then today's migrations make that database.
var beforeFold = filepath.Join("testdata", "before-fold.sql")

// foldPrepare is what an existing database runs before kam migration rebase: the deletes of rows the fold no longer
// makes. TestFold runs it on Old when Old comes from beforeFold.
var foldPrepare = filepath.Join("..", "..", "scripts", "fold-prepare.sql")

// foldGenerated are the columns of first rows whose value is made anew on each install: left out (""), or shown by
// what they point at. A fresh install and an old database may make them in another order or at another time.
var foldGenerated = map[string]string{
	"ai_models.id":                     "",
	"ai_models.updated_at":             "",
	"backup_settings.changed_at":       "",
	"notification_channel_settings.id": "",
	"notification_rules.place_id":      "(SELECT coalesce(s.person_id::text,'everyone')||' '||s.provider FROM notification_channel_settings s WHERE s.id=t.place_id)",
	"oauth_apps.created_at":            "",
	"people.created_at":                "",
}

// foldFixed are generated columns that the first rows set themselves, so they must be equal.
var foldFixed = []string{"bots.id", "people.id"}

// foldStayEmpty are the tables fillEmpty cannot put a row into, and why.
var foldStayEmpty = map[string]string{}

// Starting the migrations again keeps every database as it is. Three databases are compared: Old, made by the
// migrations before the fold; Fresh, made by the fold's; and Old after migration.Rebase. Their schemas are the same by
// pg_dump, which also shows owners, comments, storage, collations, identity options, replica identity, row security,
// statistics targets, extensions and grants. A fresh install's rows are in Old too. With a row in every table, the
// rebase changes no row. The history then lists the fold's migrations, and migration up runs only the newer ones, after
// which Old and Fresh are the same again. Each check is also shown to fail on what it is there to catch.
//
// pg_dump does not show: the values of sequences, columns dropped earlier that Postgres still keeps hidden, the
// order of rows on disk, settings of the database or its roles, and the versions of extensions.
func TestFold(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_FOLD_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_FOLD_DATABASE_URL to an empty test database")
	}
	container := os.Getenv("KAM_TEST_PG_CONTAINER")
	if container == "" {
		t.Fatal("set KAM_TEST_PG_CONTAINER to the Docker container of the test Postgres: the schemas are compared by its pg_dump")
	}
	ctx := t.Context()
	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	address, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	s := foldServer{container: container, admin: admin, address: address}
	fresh, old := s.create(t, "fold_fresh"), s.create(t, "fold_old")
	if err := migration.RunFold(ctx, fresh); err != nil {
		t.Fatal(err)
	}
	if buildOld(t, s, old) {
		prepare, err := os.ReadFile(foldPrepare)
		if err != nil {
			t.Fatal(err)
		}
		s.load(t, "fold_old", prepare)
	}
	startUp(t, fresh)
	startUp(t, old)

	// A fresh install's first rows are in Old, apart from the values made anew.
	generated, err := generatedColumns(ctx, fresh)
	if err != nil {
		t.Fatal(err)
	}
	named := slices.Clone(foldFixed)
	for column, shown := range foldGenerated {
		if shown == "" {
			named = append(named, column)
		}
	}
	if slices.Sort(generated); !slices.Equal(generated, slices.Sorted(slices.Values(named))) {
		t.Fatalf("first rows have generated columns %q: name each in foldGenerated or foldFixed", generated)
	}
	freshRows, err := seedRows(ctx, fresh, foldGenerated)
	if err != nil {
		t.Fatal(err)
	}
	oldRows, err := seedRows(ctx, old, foldGenerated)
	if err != nil {
		t.Fatal(err)
	}
	if d := differ("Old", oldRows, "Fresh", freshRows); len(d) > 0 {
		t.Fatalf("first rows differ:\n%s", strings.Join(d, "\n"))
	}
	caught(t, "a missing first row", "only in Fresh: role_permissions", func(q querier) []string {
		if _, err := q.Exec(ctx, "DELETE FROM role_permissions WHERE ctid=(SELECT min(ctid) FROM role_permissions)"); err != nil {
			t.Fatal(err)
		}
		rows, err := seedRows(ctx, q, foldGenerated)
		if err != nil {
			t.Fatal(err)
		}
		return differ("Old", rows, "Fresh", freshRows)
	}, old)

	freshSchema := s.schema(t, "fold_fresh")
	if d := differ("Old", s.schema(t, "fold_old"), "Fresh", freshSchema); len(d) > 0 {
		t.Fatalf("Old's schema differs from Fresh:\n%s", strings.Join(d, "\n"))
	}

	// A row in every table: the rebase keeps each as it was.
	left, filled, err := fillEmpty(ctx, old)
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(left, foldStayEmpty) {
		t.Fatalf("tables left empty, which foldStayEmpty should list: %v", left)
	}
	before, err := tableSums(ctx, old)
	if err != nil {
		t.Fatal(err)
	}
	// A database already on the fold's migrations stays as it is; an old one is refused by migration up, and by the
	// rebase while it differs from what the fold's files make, keeping its history.
	if moved, err := migration.Rebase(ctx, fresh); err != nil || moved {
		t.Fatal("a database on the fold's migrations moved:", moved, err)
	}
	if err := migration.Run(ctx, old, false); err == nil {
		t.Fatal("migration up took the history of before the fold")
	}
	oldHistory := foldHistory(t, old)
	if _, err := old.Exec(ctx, `ALTER TABLE people ADD COLUMN not_today text;
CREATE OR REPLACE FUNCTION touch_item() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM 'before the fold'; RETURN NULL; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := migration.Rebase(ctx, old); err == nil || !strings.Contains(err.Error(), "not_today") {
		t.Fatal("a database that is not what the fold's files make moved:", err)
	}
	if again := foldHistory(t, old); !slices.Equal(again, oldHistory) {
		t.Fatal("a refused rebase changed the history")
	}
	if _, err := old.Exec(ctx, "ALTER TABLE people DROP COLUMN not_today"); err != nil {
		t.Fatal(err)
	}
	if moved, err := migration.Rebase(ctx, old); err != nil || !moved {
		t.Fatal("the old database did not move:", moved, err)
	}
	if moved, err := migration.Rebase(ctx, old); err != nil || moved {
		t.Fatal("a rebased database moved again:", moved, err)
	}
	var touch string
	if err := old.QueryRow(ctx, "SELECT prosrc FROM pg_proc WHERE proname='touch_item'").Scan(&touch); err != nil || strings.Contains(touch, "before the fold") {
		t.Fatal("the rebase did not write touch_item again:", err)
	}
	after, err := tableSums(ctx, old)
	if err != nil {
		t.Fatal(err)
	}
	if d := differ("before", before, "after", after); len(d) > 0 {
		t.Fatalf("the rebase changed rows:\n%s", strings.Join(d, "\n"))
	}
	caught(t, "a changed row", "only in after: work_items", func(q querier) []string {
		if _, err := q.Exec(ctx, "UPDATE work_items SET title=title||' changed' WHERE ctid=(SELECT min(ctid) FROM work_items)"); err != nil {
			t.Fatal(err)
		}
		changed, err := tableSums(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		return differ("before", before, "after", changed)
	}, old)

	rebased := s.schema(t, "fold_old")
	if d := differ("Rebased", rebased, "Fresh", freshSchema); len(d) > 0 {
		t.Fatalf("the rebased schema differs from Fresh:\n%s", strings.Join(d, "\n"))
	}

	// The history lists the fold's migrations with their checksums. Migration up runs the newer ones, after which the
	// history lists today's migrations, beginning with the fold's, and Old is what Fresh becomes by the same.
	folded, err := migration.Fold()
	if err != nil {
		t.Fatal(err)
	}
	var fold []string
	for _, f := range folded {
		fold = append(fold, fmt.Sprintf("%s %s %s", f.ID(), f.Name, f.Checksum))
	}
	if history := foldHistory(t, old); !slices.Equal(history, fold) {
		t.Fatalf("history:\n%s\nnot:\n%s", strings.Join(history, "\n"), strings.Join(fold, "\n"))
	}
	owners, err := migration.Owners()
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, f := range migration.Order(owners) {
		want = append(want, fmt.Sprintf("%s %s %s", f.ID(), f.Name, f.Checksum))
	}
	if err := emptyAgain(ctx, old, filled); err != nil {
		t.Fatal(err)
	}
	for _, db := range []*pgxpool.Pool{old, fresh} {
		if err := migration.Run(ctx, db, false); err != nil {
			t.Fatal(err)
		}
	}
	history := foldHistory(t, old)
	if !slices.Equal(history, want) || !slices.Equal(history[:len(fold)], fold) {
		t.Fatalf("history after migration up:\n%s\nnot:\n%s", strings.Join(history, "\n"), strings.Join(want, "\n"))
	}
	freshSchema = s.schema(t, "fold_fresh")
	if d := differ("Rebased", s.schema(t, "fold_old"), "Fresh", freshSchema); len(d) > 0 {
		t.Fatalf("after migration up the rebased schema differs from Fresh:\n%s", strings.Join(d, "\n"))
	}
	if err := migration.Run(ctx, old, false); err != nil {
		t.Fatal(err)
	}
	if again := foldHistory(t, old); !slices.Equal(again, history) {
		t.Fatalf("migration up ran twice:\n%s", strings.Join(differ("before", history, "after", again), "\n"))
	}

	// Each difference of schema is caught.
	broken := func(what, want, breakSQL, mendSQL string) {
		t.Helper()
		if _, err := old.Exec(ctx, breakSQL); err != nil {
			t.Fatal(err)
		}
		d := differ("Rebased", s.schema(t, "fold_old"), "Fresh", freshSchema)
		if _, err := old.Exec(ctx, mendSQL); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(strings.Join(d, "\n"), want) {
			t.Errorf("%s was not caught: %q", what, d)
		}
	}
	broken("an extra column", "fold_extra", "ALTER TABLE people ADD COLUMN fold_extra text", "ALTER TABLE people DROP COLUMN fold_extra")
	broken("a changed default", "active boolean DEFAULT false", "ALTER TABLE people ALTER COLUMN active SET DEFAULT false", "ALTER TABLE people ALTER COLUMN active SET DEFAULT true")
	var body string
	if err := old.QueryRow(ctx, "SELECT pg_get_functiondef('touch_item'::regproc)").Scan(&body); err != nil {
		t.Fatal(err)
	}
	broken("a changed function", "fold changed", strings.Replace(body, "BEGIN", "BEGIN PERFORM 'fold changed';", 1), body)
	if d := differ("Rebased", s.schema(t, "fold_old"), "Fresh", freshSchema); len(d) > 0 {
		t.Fatalf("mending the schema left:\n%s", strings.Join(d, "\n"))
	}
}

// startUp writes what a start writes from the registries: the notification channels with their defaults, and the AI
// models. A fresh install's rows are those of its first start. The setup code of a kam without Root is left out: each
// start makes a new one.
func startUp(t *testing.T, db *pgxpool.Pool) {
	t.Helper()
	if err := all.Register(); err != nil {
		t.Fatal(err)
	}
	kam := app.App{DB: db, Origin: "https://kam.example.test"}
	if err := notifications.NewService(&kam).SyncChannels(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := ai.NewService(&kam).FillRegistry(t.Context()); err != nil {
		t.Fatal(err)
	}
}

// buildOld makes Old: from beforeFold when it is there, and says so, else by today's migrations, which it then writes
// to beforeFold when KAM_WRITE_BEFORE_FOLD=1.
func buildOld(t *testing.T, s foldServer, old *pgxpool.Pool) bool {
	t.Helper()
	if sql, err := os.ReadFile(beforeFold); err == nil {
		s.load(t, "fold_old", sql)
		return true
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := migration.Run(t.Context(), old, false); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("KAM_WRITE_BEFORE_FOLD") == "1" {
		if err := os.MkdirAll(filepath.Dir(beforeFold), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(beforeFold, s.dump(t, "fold_old", true), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", beforeFold)
	}
	return false
}

func foldHistory(t *testing.T, db *pgxpool.Pool) []string {
	t.Helper()
	rows, err := db.Query(t.Context(), "SELECT format('%s/%s %s %s', owner, lpad(number::text,4,'0'), name, checksum) FROM schema_history ORDER BY seq")
	if err != nil {
		t.Fatal(err)
	}
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

// caught runs change in a transaction that is taken back, and fails unless what it returns names want.
func caught(t *testing.T, what, want string, change func(querier) []string, db *pgxpool.Pool) {
	t.Helper()
	tx, err := db.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(t.Context())
	if d := change(tx); !strings.Contains(strings.Join(d, "\n"), want) {
		t.Errorf("%s was not caught: %q", what, d)
	}
}
