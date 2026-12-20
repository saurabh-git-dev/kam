package migration

import (
	"bytes"
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"kam/internal/database/migration/rules"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// mig is a migration of the scenarios, its checksum taken as from a file.
func mig(owner string, number int, name, needs, up, down string) File {
	text := "-- description: d\n-- migrate: up\n" + up + "\n-- migrate: down\n" + down + "\n"
	f := File{Owner: owner, Name: name, Number: number, Up: up, Down: down, Checksum: rules.Checksum(text)}
	if needs != "" {
		f.Needs = "core/" + needs
	}
	return f
}

// The migrations of the scenarios: core's, and two integrations, alpha with a foreign key into core's table and a
// trigger on it, beta with a foreign key only. Both need core's first.
var (
	core1 = mig("core", 1, "0001_core_tables.sql", "", `CREATE TABLE admin_notices (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, kind text NOT NULL,
 title text NOT NULL, body text NOT NULL, dismissed_at timestamptz);
CREATE UNIQUE INDEX admin_notices_open ON admin_notices(kind) WHERE dismissed_at IS NULL;
CREATE TABLE things (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, note text NOT NULL);`, `DROP TABLE things, admin_notices;`)
	// A rename of a table the integrations use: it rewrites the text that names it, other owners' too.
	core2  = mig("core", 2, "0002_core_entries.sql", "", renameTable("things", "entries"), renameTable("entries", "things"))
	core3  = mig("core", 3, "0003_core_records.sql", "", renameTable("entries", "records"), renameTable("records", "entries"))
	alpha1 = mig("alpha", 1, "0001_alpha_tables.sql", "0001_core_tables", `CREATE TABLE alpha_notes (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 thing_id bigint NOT NULL REFERENCES things(id) ON DELETE CASCADE, body text NOT NULL);
CREATE FUNCTION alpha_copy() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN INSERT INTO alpha_notes(thing_id, body) VALUES (NEW.id, NEW.note); RETURN NULL; END $$;
CREATE TRIGGER alpha_copy AFTER INSERT ON things FOR EACH ROW EXECUTE FUNCTION alpha_copy();`,
		`DROP TRIGGER alpha_copy ON things; DROP TABLE alpha_notes; DROP FUNCTION alpha_copy();`)
	// alpha adapts to the rename, after it.
	alpha2 = mig("alpha", 2, "0002_alpha_entries.sql", "0002_core_entries", `ALTER TABLE alpha_notes RENAME COLUMN thing_id TO entry_id;
CREATE OR REPLACE FUNCTION alpha_copy() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN INSERT INTO alpha_notes(entry_id, body) VALUES (NEW.id, NEW.note); RETURN NULL; END $$;`,
		`ALTER TABLE alpha_notes RENAME COLUMN entry_id TO thing_id;
CREATE OR REPLACE FUNCTION alpha_copy() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN INSERT INTO alpha_notes(thing_id, body) VALUES (NEW.id, NEW.note); RETURN NULL; END $$;`)
	beta1 = mig("beta", 1, "0001_beta_tables.sql", "0001_core_tables", `CREATE TABLE beta_marks (thing_id bigint REFERENCES things(id) ON DELETE CASCADE);`, `DROP TABLE beta_marks;`)
)

// renameTable is core's migration that renames a table, with its sequence and key, and the stored text that names it.
func renameTable(from, to string) string {
	return `ALTER TABLE ` + from + ` RENAME TO ` + to + `;
ALTER SEQUENCE ` + from + `_id_seq RENAME TO ` + to + `_id_seq;
ALTER TABLE ` + to + ` RENAME CONSTRAINT ` + from + `_pkey TO ` + to + `_pkey;
UPDATE schema_history SET down=regexp_replace(down, '\m` + from + `\M', '` + to + `', 'g');
UPDATE schema_detached SET on_table='` + to + `' WHERE on_table='` + from + `';
UPDATE schema_detached SET definition=regexp_replace(definition, '\m` + from + `\M', '` + to + `', 'g');`
}

func set(files ...File) []Owner {
	var all []Owner
	for _, f := range files {
		i := slices.IndexFunc(all, func(o Owner) bool { return o.Name == f.Owner })
		if i < 0 {
			all = append(all, Owner{Name: f.Owner})
			i = len(all) - 1
		}
		all[i].Files = append(all[i].Files, f)
	}
	slices.SortStableFunc(all, func(a, b Owner) int {
		if a.Name == rules.Core || b.Name == rules.Core {
			return map[bool]int{true: -1, false: 1}[a.Name == rules.Core]
		}
		return strings.Compare(a.Name, b.Name)
	})
	return all
}

// The ways a database meets its migrations, one after the other: fresh, upgraded, taken back part way, with a failing
// migration, with an integration out of the build while core renames what it uses, dropped and added again, and
// refused when a file or a name is not what ran.
func TestScenarios(t *testing.T) {
	url := os.Getenv("KAM_TEST_SCENARIOS_DATABASE_URL")
	if url == "" {
		t.Skip("KAM_TEST_SCENARIOS_DATABASE_URL is not set")
	}
	ctx := context.Background()
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(sql string) {
		t.Helper()
		if _, err := db.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	count := func(sql string) int {
		t.Helper()
		var n int
		if err := db.QueryRow(ctx, sql).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	ran := func() string {
		t.Helper()
		rows, err := db.Query(ctx, "SELECT owner||'/'||number FROM schema_history ORDER BY seq")
		if err != nil {
			t.Fatal(err)
		}
		list, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(list, " ")
	}
	up := func(all []Owner) {
		t.Helper()
		if err := run(ctx, db, false, all); err != nil {
			t.Fatal(err)
		}
	}
	describe := func() []string {
		t.Helper()
		lines, err := Describe(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		return lines
	}
	v1 := set(core1, alpha1, beta1)
	v2 := set(core1, core2, alpha1, alpha2, beta1)

	// Fresh, at v2: each of core's, then what needs it, alpha before beta.
	exec(dropAll)
	up(v2)
	if got := ran(); got != "core/1 alpha/1 beta/1 core/2 alpha/2" {
		t.Fatal("fresh order:", got)
	}
	fresh := describe()

	// Upgraded: v1, a row through alpha's trigger, then v2 in one run; the same as fresh, the row kept.
	exec(dropAll)
	up(v1)
	exec("INSERT INTO things(note) VALUES ('first')")
	up(v2)
	if !slices.Equal(describe(), fresh) || count("SELECT count(*) FROM alpha_notes n JOIN entries e ON e.id=n.entry_id") != 1 {
		t.Fatal("upgraded is not fresh")
	}

	// Taken back part way: newest first, so alpha's adaptation before core's rename it needs; then up again.
	for range 2 {
		if err := run(ctx, db, true, v2); err != nil {
			t.Fatal(err)
		}
	}
	if got := ran(); got != "core/1 alpha/1 beta/1" || count("SELECT count(*) FROM alpha_notes n JOIN things e ON e.id=n.thing_id") != 1 {
		t.Fatal("part way down:", got)
	}
	up(v2)
	if !slices.Equal(describe(), fresh) {
		t.Fatal("up again is not fresh")
	}

	// All the way down and up: each stored way down still works after the rename rewrote it.
	for range 5 {
		if err := run(ctx, db, true, v2); err != nil {
			t.Fatal(err)
		}
	}
	if n := count("SELECT count(*) FROM pg_class WHERE relnamespace='public'::regnamespace AND relname NOT LIKE 'schema\\_%'"); n != 0 {
		t.Fatal("left after all the way down:", n)
	}
	up(v2)
	if !slices.Equal(describe(), fresh) {
		t.Fatal("up after down is not fresh")
	}

	// A failing migration in the middle: nothing of the run stays, nothing is recorded.
	bad := set(core1, core2, alpha1, alpha2, beta1,
		mig("core", 3, "0003_core_labels.sql", "", "CREATE TABLE labels (name text);", "DROP TABLE labels;"),
		mig("alpha", 3, "0003_alpha_broken.sql", "0003_core_labels", "SELECT 1/0;", "SELECT 1;"))
	if err := run(ctx, db, false, bad); err == nil || !strings.Contains(err.Error(), "alpha/0003_alpha_broken.sql") {
		t.Fatal("the failing run:", err)
	}
	if got := ran(); got != "core/1 alpha/1 beta/1 core/2 alpha/2" || count("SELECT count(*) FROM pg_class WHERE relname='labels'") != 0 {
		t.Fatal("the failing run left", got)
	}

	// alpha out of the build: its trigger off, its foreign key dropped, both kept; core goes on, admins are told.
	exec("INSERT INTO entries(note) VALUES ('first')")
	noAlpha := set(core1, core2, beta1)
	up(noAlpha)
	exec("INSERT INTO entries(note) VALUES ('while out'); DELETE FROM entries WHERE note='first'")
	if count("SELECT count(*) FROM alpha_notes") != 1 || count("SELECT count(*) FROM schema_detached WHERE owner='alpha'") != 2 ||
		count("SELECT count(*) FROM admin_notices WHERE kind='integration_removed:alpha' AND dismissed_at IS NULL") != 1 {
		t.Fatal("not detached")
	}

	// Core renames what alpha uses while it is out, then alpha comes back: what was kept names the new table.
	up(set(core1, core2, core3, beta1))
	if count("SELECT count(*) FROM schema_detached WHERE (on_table='records' OR definition LIKE '%REFERENCES records(%') AND definition NOT LIKE '%entries%'") != 2 {
		t.Fatal("schema_detached not rewritten")
	}
	withAlpha := set(core1, core2, core3, alpha1, alpha2, beta1)
	up(withAlpha)
	exec("INSERT INTO records(note) VALUES ('after')")
	if count("SELECT count(*) FROM schema_detached") != 0 || count("SELECT count(*) FROM alpha_notes WHERE body='after'") != 1 ||
		count("SELECT count(*) FROM admin_notices WHERE kind='integration_removed:alpha' AND dismissed_at IS NULL") != 0 {
		t.Fatal("not put back")
	}

	// Dropped for good: its rows in the file, nothing of it left, its history gone.
	noAlpha = set(core1, core2, core3, beta1)
	up(noAlpha)
	if err := drop(ctx, db, "alpha", &bytes.Buffer{}, withAlpha); err == nil {
		t.Fatal("an integration of the build was dropped")
	}
	var backup bytes.Buffer
	if err := drop(ctx, db, "alpha", &backup, noAlpha); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(backup.String(), `"after"`) || count(`SELECT (SELECT count(*) FROM pg_class WHERE relname LIKE 'alpha\_%')
 +(SELECT count(*) FROM pg_proc WHERE proname LIKE 'alpha\_%')+(SELECT count(*) FROM pg_trigger WHERE tgname LIKE 'alpha\_%')
 +(SELECT count(*) FROM schema_history WHERE owner='alpha')+(SELECT count(*) FROM schema_detached)`) != 0 {
		t.Fatal("dropping left something of alpha; backup:", backup.String())
	}

	// Added again: a fresh chain, needing today's core.
	again := mig("alpha", 1, "0001_alpha_tables.sql", "0003_core_records", `CREATE TABLE alpha_notes (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 record_id bigint NOT NULL REFERENCES records(id) ON DELETE CASCADE, body text NOT NULL);
CREATE FUNCTION alpha_copy() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN INSERT INTO alpha_notes(record_id, body) VALUES (NEW.id, NEW.note); RETURN NULL; END $$;
CREATE TRIGGER alpha_copy AFTER INSERT ON records FOR EACH ROW EXECUTE FUNCTION alpha_copy();`,
		`DROP TRIGGER alpha_copy ON records; DROP TABLE alpha_notes; DROP FUNCTION alpha_copy();`)
	readded := set(core1, core2, core3, again, beta1)
	up(readded)
	exec("INSERT INTO records(note) VALUES ('back')")
	if got := ran(); !strings.HasSuffix(got, "core/3 alpha/1") || count("SELECT count(*) FROM alpha_notes WHERE body='back'") != 1 {
		t.Fatal("added again:", got)
	}

	// A file changed after it ran is refused; so is a migration that needs a name of core's this database ran under another.
	changed := set(core1, core2, core3, again, mig("beta", 1, "0001_beta_tables.sql", "0001_core_tables", "CREATE TABLE beta_marks (x int);", "DROP TABLE beta_marks;"))
	if err := run(ctx, db, false, changed); err == nil || !strings.Contains(err.Error(), "beta/0001_beta_tables.sql was changed after it was applied") {
		t.Fatal("a changed file:", err)
	}
	exec(dropAll)
	up(set(core1))
	renamed := core1
	renamed.Name = "0001_core_start.sql"
	needsRenamed := beta1
	needsRenamed.Needs = "core/0001_core_start"
	if err := run(ctx, db, false, set(renamed, needsRenamed)); err == nil || !strings.Contains(err.Error(), "needs core/0001_core_start, which this database has not run") {
		t.Fatal("a needs this database ran under another name:", err)
	}
	if got := ran(); got != "core/1" {
		t.Fatal("the refused run recorded", got)
	}

	// The rebase guard: a database that differs from what the migrations make is refused and left as it was.
	exec(dropAll)
	up(v1)
	exec("ALTER TABLE things ADD COLUMN not_made text; UPDATE schema_history SET checksum='old'")
	if moved, err := rebase(ctx, db, v1); moved || err == nil || !strings.Contains(err.Error(), "not_made") {
		t.Fatal("rebase of a database that differs:", moved, err)
	}
	if count("SELECT count(*) FROM schema_history WHERE checksum='old'") != 3 || count("SELECT count(*) FROM pg_namespace WHERE nspname='migration_rebase'") != 0 {
		t.Fatal("the refused rebase changed the history")
	}
}
