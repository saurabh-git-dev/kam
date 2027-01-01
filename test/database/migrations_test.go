package database

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"kam/internal/database/migration"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Every migration runs up, every way down takes it back to an empty database, and running them up again makes the same
// database: every column, default, constraint, index, function, trigger, view and grant, and the same first rows. A
// backup's list of migrations rebuilds it too, with its rows loaded before the rest run.
func TestMigrations(t *testing.T) {
	dsn := os.Getenv("KAM_TEST_MIGRATIONS_DATABASE_URL")
	if dsn == "" {
		t.Skip("set KAM_TEST_MIGRATIONS_DATABASE_URL to an empty test database")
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
	schemaDocs(t, db)
	first := describe(t, db)
	all, err := migration.Applied(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if !migration.Known(all) || len(all) < 3 || all[0] != "core/0001" {
		t.Fatalf("applied: %q", all)
	}
	for range all {
		if err := migration.Run(ctx, db, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := migration.Run(ctx, db, true); err == nil || !strings.Contains(err.Error(), "no migration") {
		t.Fatal("took back more than there was:", err)
	}
	var left int
	if err := db.QueryRow(ctx, "SELECT count(*) FROM pg_class WHERE relnamespace='public'::regnamespace AND relname NOT LIKE 'schema_history%' AND relname NOT LIKE 'schema_detached%'").Scan(&left); err != nil || left != 0 {
		t.Fatalf("the ways down left %d relations (%v)", left, err)
	}
	if err := migration.Run(ctx, db, false); err != nil {
		t.Fatal(err)
	}
	same(t, first, describe(t, db))
	// A backup made with only core's tables: its rows are loaded, then the integrations' chains run on the newest core.
	core := slices.DeleteFunc(slices.Clone(all), func(id string) bool { return !strings.HasPrefix(id, "core/") })
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	load := func() error {
		_, err := tx.Exec(ctx, "INSERT INTO integration_errors(integration,doing,message) VALUES('slack','posting','kept')")
		return err
	}
	if err := migration.Rebuild(ctx, tx, core, load); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if tag, err := db.Exec(ctx, "DELETE FROM integration_errors WHERE message='kept'"); err != nil || tag.RowsAffected() != 1 {
		t.Fatal("the loaded row is gone", err)
	}
	same(t, first, describe(t, db))
	if migration.Known([]string{"core/0002"}) || migration.Known([]string{"core/0001", "slack/0002"}) || migration.Known([]string{"core/9999"}) {
		t.Error("Known takes a list that skips migrations or has ones this kam lacks")
	}
	testModelReads(t, db)
}

// testModelReads takes models that only said whether they see images to the list of what each reads, and back.
func testModelReads(t *testing.T, db *pgxpool.Pool) {
	t.Helper()
	ctx := t.Context()
	run := func(down bool) {
		t.Helper()
		if err := migration.Run(ctx, db, down); err != nil {
			t.Fatal(err)
		}
	}
	takeBack := func() {
		t.Helper()
		for {
			applied, err := migration.Applied(ctx, db)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(applied, "core/0043") {
				return
			}
			run(true)
		}
	}
	want := func(what, column string, models map[string]string) {
		t.Helper()
		for model, value := range models {
			var got string
			if err := db.QueryRow(ctx, "SELECT coalesce("+column+"::text,'unknown') FROM ai_models WHERE model=$1", model).Scan(&got); err != nil || got != value {
				t.Errorf("%s of %s: %s, want %s (%v)", what, model, got, value, err)
			}
		}
	}
	takeBack()
	if _, err := db.Exec(ctx, `INSERT INTO ai_models(provider,model,origin,vision) VALUES('anthropic','a','default',true),('openai','o','default',true),('gemini','g','default',true),
		('anthropic','sees','manual',true),('openai','blind','manual',false),('openai','unsaid','manual',NULL)`); err != nil {
		t.Fatal(err)
	}
	run(false)
	want("types and limits", `(SELECT string_agg(jsonb_array_length(one->'types')||' '||coalesce(one->>'maxSize','-')||' '||coalesce(one->>'maxPages','-'),', ' ORDER BY n)
		FROM jsonb_array_elements(reads) WITH ORDINALITY AS list(one,n))`, map[string]string{"a": "4 7500000 -, 1 - 600", "o": "4 15700000 -, 1 50000000 -, 3 50000000 -",
		"g": "3 - -, 1 50000000 1000", "sees": "4 - -", "blind": "unknown", "unsaid": "unknown"})
	want("reads", "reads", map[string]string{"blind": "[]", "unsaid": "unknown"})
	takeBack()
	want("vision", "vision", map[string]string{"a": "true", "g": "true", "sees": "true", "blind": "false", "unsaid": "unknown"})
	run(false)
	if _, err := db.Exec(ctx, "DELETE FROM ai_models WHERE model IN ('a','o','g','sees','blind','unsaid')"); err != nil {
		t.Fatal(err)
	}
}

func describe(t *testing.T, db *pgxpool.Pool) []string {
	t.Helper()
	var all []string
	for _, what := range []func(context.Context, *pgxpool.Pool) ([]string, error){describeSchema, describeRows, describeApplied} {
		lines, err := what(t.Context(), db)
		if err != nil {
			t.Fatal(err)
		}
		if len(lines) < 3 {
			t.Fatalf("too little to compare: %q", lines)
		}
		all = append(all, lines...)
	}
	return all
}

func schemaDocs(t *testing.T, db *pgxpool.Pool) {
	t.Helper()
	pages, err := migration.Docs(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join("..", "..", "docs", "schema")
	if os.Getenv("KAM_UPDATE_SCHEMA_DOCS") == "1" {
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, page := range pages {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(page), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	there, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	if len(there) != len(pages) {
		t.Errorf("docs/schema has %d pages, not %d", len(there), len(pages))
	}
	for name, page := range pages {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || strings.ReplaceAll(string(got), "\r\n", "\n") != page {
			t.Errorf("docs/schema/%s does not describe the tables: write it again with KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./test/database", name)
		}
	}
}

func same(t *testing.T, want, got []string) {
	t.Helper()
	for _, line := range want {
		if !slices.Contains(got, line) {
			t.Errorf("missing: %s", line)
		}
	}
	for _, line := range got {
		if !slices.Contains(want, line) {
			t.Errorf("added: %s", line)
		}
	}
}

func describeSchema(ctx context.Context, db *pgxpool.Pool) ([]string, error) {
	rows, err := db.Query(ctx, `WITH t AS (SELECT c.oid, c.relname FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind IN ('r','v','p'))
SELECT replace(line, chr(13), '') FROM (
 SELECT 'column '||t.relname||' '||row_number() OVER (PARTITION BY t.relname ORDER BY a.attnum)||' '||a.attname||' '||format_type(a.atttypid,a.atttypmod)
  ||' notnull='||a.attnotnull||' default='||coalesce(pg_get_expr(d.adbin,d.adrelid),'-')||' identity='||a.attidentity::text||' generated='||a.attgenerated::text AS line
  FROM t JOIN pg_attribute a ON a.attrelid=t.oid AND a.attnum>0 AND NOT a.attisdropped LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum
 UNION ALL SELECT 'constraint '||conrelid::regclass||' '||conname||' '||pg_get_constraintdef(oid) FROM pg_constraint WHERE connamespace='public'::regnamespace
 UNION ALL SELECT 'index '||indexname||' '||indexdef FROM pg_indexes WHERE schemaname='public'
 UNION ALL SELECT 'function '||p.oid::regprocedure||' '||pg_get_functiondef(p.oid) FROM pg_proc p WHERE p.pronamespace='public'::regnamespace
 UNION ALL SELECT 'trigger '||tgrelid::regclass||' '||pg_get_triggerdef(oid)||' enabled='||tgenabled::text FROM pg_trigger WHERE NOT tgisinternal
 UNION ALL SELECT 'view '||viewname||' '||definition FROM pg_views WHERE schemaname='public'
 UNION ALL SELECT 'sequence '||sequencename||' '||data_type||' '||start_value||' '||increment_by||' '||coalesce(last_value::text,'-') FROM pg_sequences WHERE schemaname='public' AND sequencename<>'schema_history_seq_seq'
 UNION ALL SELECT 'grant '||table_name||' '||grantee||' '||privilege_type FROM information_schema.role_table_grants WHERE table_schema='public' AND grantee<>current_user
 UNION ALL SELECT 'comment '||objoid::regclass||' '||description FROM pg_description WHERE classoid='pg_class'::regclass AND objoid IN (SELECT oid FROM t)
) x ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// describeRows lists the rows of every table but the lists of migrations. Times are left out: they say when the
// database was made.
func describeRows(ctx context.Context, db *pgxpool.Pool) ([]string, error) {
	rows, err := db.Query(ctx, `SELECT c.relname::text, string_agg(quote_ident(a.attname), ',' ORDER BY a.attnum)
 FROM pg_class c JOIN pg_attribute a ON a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped AND a.atttypid<>'timestamptz'::regtype
 WHERE c.relnamespace='public'::regnamespace AND c.relkind='r' AND c.relname NOT IN ('schema_history','schema_detached')
 GROUP BY c.relname ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	type table struct{ name, columns string }
	tables, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (table, error) {
		var t table
		return t, r.Scan(&t.name, &t.columns)
	})
	if err != nil {
		return nil, err
	}
	var all []string
	for _, t := range tables {
		rows, err := db.Query(ctx, "SELECT $1::text||' '||row_to_json(x)::text FROM (SELECT "+t.columns+" FROM "+pgx.Identifier{t.name}.Sanitize()+") x", t.name)
		if err != nil {
			return nil, err
		}
		lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, err
		}
		all = append(all, lines...)
	}
	return all, nil
}

func describeApplied(ctx context.Context, db *pgxpool.Pool) ([]string, error) {
	rows, err := db.Query(ctx, `SELECT 'migration '||owner||' '||number||' '||name||' '||checksum FROM schema_history ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	return lines, err
}
