package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kam/internal/database/migration/rules"
)

// The combined migrations are those of core and the providers as they are now: go generate ran after the last change.
func TestCombinedIsCurrent(t *testing.T) {
	root, err := repository()
	if err != nil {
		t.Fatal(err)
	}
	copied, err := filepath.Glob(filepath.Join(root, "internal", "database", "migrations", "*", "*.sql"))
	if err != nil || len(copied) == 0 {
		t.Fatal("nothing combined: run go generate ./internal/database/migrations", err)
	}
	sources := map[string]string{"core": filepath.Join(root, "internal", "core", "migrations")}
	owners, err := Providers(filepath.Join(root, "internal", "integrations"))
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range owners {
		sources[o] = filepath.Join(root, "internal", "integrations", o, "migrations")
	}
	seen := 0
	for folder, dir := range sources {
		files, _ := filepath.Glob(filepath.Join(dir, "*.sql"))
		for _, file := range files {
			seen++
			want, _ := os.ReadFile(file)
			got, err := os.ReadFile(filepath.Join(root, "internal", "database", "migrations", folder, filepath.Base(file)))
			if err != nil || string(got) != strings.ReplaceAll(string(want), "\r\n", "\n") {
				t.Errorf("%s is not combined as it is: run go generate ./internal/database/migrations", file)
			}
		}
	}
	if seen != len(copied) {
		t.Errorf("%d migrations combined, %d written: run go generate ./internal/database/migrations", len(copied), seen)
	}
}

// A provider's queries read and write only its own tables, which carry its prefix. What it needs of core, it asks
// through Plug.
func TestProviderQueriesUseOwnTables(t *testing.T) {
	root, err := repository()
	if err != nil {
		t.Fatal(err)
	}
	owners, err := Providers(filepath.Join(root, "internal", "integrations"))
	if err != nil || len(owners) < 5 {
		t.Fatal("providers:", owners, err)
	}
	checked := 0
	for _, o := range owners {
		files, _ := filepath.Glob(filepath.Join(root, "internal", "integrations", o, "queries", "*.sql"))
		for _, file := range files {
			text, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for _, use := range rules.QueryTables(string(text)) {
				checked++
				if table := use[strings.Index(use, ": ")+2:]; !strings.HasPrefix(table, rules.Prefix(o)) {
					t.Errorf("%s: %s is not a table of %s (%s…)", file, use, o, rules.Prefix(o))
				}
			}
		}
	}
	if checked < 50 {
		t.Errorf("checked only %d uses of tables", checked)
	}
}

func TestRules(t *testing.T) {
	for _, c := range []struct {
		owner, sql string
		ok         bool
	}{
		{"slack", "CREATE TABLE slack_x (id int, CONSTRAINT slack_x_ok CHECK (id > 0));", true},
		{"slack", "CREATE TABLE chat_x (id int);", false},
		{"slack", "ALTER TABLE work_items ADD COLUMN x int;", false},
		{"slack", "CREATE OR REPLACE TRIGGER slack_t AFTER UPDATE ON item_activities FOR EACH ROW EXECUTE FUNCTION slack_f();", true},
		{"slack", "CREATE OR REPLACE TRIGGER t AFTER UPDATE ON item_activities FOR EACH ROW EXECUTE FUNCTION slack_f();", false},
		{"slack", "INSERT INTO people (id) VALUES (1);", false},
		{"slack", "CREATE FUNCTION slack_f() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN DELETE FROM people; END $$;", true},
		{"mycustom", "CREATE INDEX mycustom_i ON mycustom_t (x);", true},
	} {
		if err := rules.CheckProvider(c.owner, "0001_x.sql", c.sql); (err == nil) != c.ok {
			t.Errorf("%s %q: %v", c.owner, c.sql, err)
		}
	}
	writer := "CREATE FUNCTION slack_f() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN INSERT INTO notification_accounts VALUES (1); RETURN NULL; END $$;"
	for _, c := range []struct {
		ups []string
		ok  bool
	}{
		{[]string{writer}, false},
		{[]string{writer, "DROP TRIGGER slack_t ON slack_x;\nDROP FUNCTION slack_g(),\n slack_f();"}, true},
		{[]string{writer, "DROP FUNCTION slack_f();", writer}, false},
		{[]string{"CREATE OR REPLACE FUNCTION slack_f() RETURNS trigger LANGUAGE plpgsql AS $body$ BEGIN DELETE FROM slack_x; INSERT INTO slack_y VALUES (1) ON CONFLICT (id) DO UPDATE SET v=1; RETURN NULL; END $body$;"}, true},
		{[]string{"INSERT INTO notification_places(provider) VALUES ('slack');"}, true},
	} {
		if err := rules.CheckFunctions("slack", c.ups); (err == nil) != c.ok {
			t.Errorf("%q: %v", c.ups, err)
		}
	}
	if err := rules.CheckCore("0001_x.sql", "CREATE TABLE github_x (id int);", []string{"github"}); err == nil {
		t.Error("core made a table with a point's prefix")
	}
	for _, sql := range []string{"CREATE TABLE kam_x (id int);", "CREATE OR REPLACE FUNCTION kam_can() RETURNS int LANGUAGE sql AS $$ SELECT 1 $$;"} {
		if err := rules.CheckCore("0001_x.sql", sql, nil); err == nil {
			t.Error("core made a name with the product's name:", sql)
		}
	}
	if err := rules.Numbered([]string{"0001_a.sql", "0003_b.sql"}); err == nil {
		t.Error("a gap in the numbers passed")
	}
}

// An integration's migration names the migration of core it runs after, by its number and name as they are now, and
// not one before what its earlier migrations need.
func TestNeeds(t *testing.T) {
	core := []File{{Name: "0001_core_tables.sql"}, {Name: "0002_items_names.sql"}}
	file := func(needs string) string {
		return "-- description: d\n" + needs + "-- migrate: up\nSELECT 1;\n-- migrate: down\nSELECT 1;\n"
	}
	for _, c := range []struct {
		why, needs  string
		after, want int
	}{
		{"named as it is", "-- needs: core/0002_items_names\n", 0, 2},
		{"after the same one", "-- needs: core/0001_core_tables\n", 1, 1},
		{"missing", "", 0, 0},
		{"another owner", "-- needs: slack/0001_slack_tables\n", 0, 0},
		{"a number core does not have", "-- needs: core/0003_items_more\n", 0, 0},
		{"a number that is another file now", "-- needs: core/0002_items_other\n", 0, 0},
		{"before an earlier migration's", "-- needs: core/0001_core_tables\n", 2, 0},
	} {
		got, err := needs("slack", "0002_slack_x.sql", file(c.needs), core, c.after)
		if got != c.want || (err == nil) != (c.want > 0) {
			t.Errorf("%s: %d, %v; want %d", c.why, got, err, c.want)
		}
	}
}

// The line -- needs: is not part of the checksum, so it can be written into a migration that ran.
func TestChecksumLeavesOutNeeds(t *testing.T) {
	text := "-- description: d\n-- migrate: up\nSELECT 1;\n-- migrate: down\nSELECT 1;\n"
	with := strings.Replace(text, "-- migrate: up", "-- needs: core/0001_core_tables\r\n-- migrate: up", 1)
	if rules.Checksum(text) != rules.Checksum(with) {
		t.Error("the checksum changed with -- needs:")
	}
}

// Shared is no wider than the integrations' migrations need: each of its tables is written by a plain statement of one.
func TestSharedIsNeeded(t *testing.T) {
	root, err := repository()
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(root, "internal", "integrations", "*", "migrations", "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatal("no migrations of integrations", err)
	}
	written := map[string]bool{}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, table := range rules.Writes(string(text)) {
			written[table] = true
		}
	}
	for _, table := range rules.Shared {
		if !written[table] {
			t.Errorf("no integration's migration writes %s: take it off rules.Shared", table)
		}
	}
}
