package migration

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Docs describes the tables of a database that is up to date, one page per area of schema: its columns, keys and
// indexes, and a diagram of what points where. The pages are docs/schema/<area>.md; a test checks they are current.
func Docs(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}) (map[string]string, error) {
	areaOf, titles, err := areas()
	if err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, `SELECT c.relname::text, a.attname::text, format_type(a.atttypid,a.atttypmod),
 a.attnotnull, coalesce(pg_get_expr(d.adbin,d.adrelid),''), a.attidentity::text<>''
 FROM pg_class c JOIN pg_attribute a ON a.attrelid=c.oid AND a.attnum>0 AND NOT a.attisdropped
 LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum
 WHERE c.relnamespace='public'::regnamespace AND c.relkind IN ('r','v') ORDER BY 1, a.attnum`)
	if err != nil {
		return nil, err
	}
	type column struct {
		table, name, kind, def string
		notNull, identity      bool
	}
	columns, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (column, error) {
		var c column
		return c, r.Scan(&c.table, &c.name, &c.kind, &c.notNull, &c.def, &c.identity)
	})
	if err != nil {
		return nil, err
	}
	rows, err = q.Query(ctx, `SELECT conrelid::regclass::text, contype::text, pg_get_constraintdef(oid), coalesce(confrelid::regclass::text,'')
 FROM pg_constraint WHERE connamespace='public'::regnamespace AND conrelid<>0 ORDER BY 1, contype, 3`)
	if err != nil {
		return nil, err
	}
	type constraint struct{ table, kind, def, references string }
	constraints, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (constraint, error) {
		var c constraint
		return c, r.Scan(&c.table, &c.kind, &c.def, &c.references)
	})
	if err != nil {
		return nil, err
	}
	rows, err = q.Query(ctx, `SELECT tablename::text, indexdef FROM pg_indexes WHERE schemaname='public'
 AND indexname NOT IN (SELECT conname FROM pg_constraint WHERE connamespace='public'::regnamespace) ORDER BY 1, 2`)
	if err != nil {
		return nil, err
	}
	type index struct{ table, def string }
	indexes, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (index, error) {
		var i index
		return i, r.Scan(&i.table, &i.def)
	})
	if err != nil {
		return nil, err
	}

	pages := map[string]*strings.Builder{}
	var tables []string
	for _, c := range columns {
		if !slices.Contains(tables, c.table) && areaOf[c.table] != "" {
			tables = append(tables, c.table)
		}
	}
	for _, t := range tables {
		area := areaOf[t]
		page := pages[area]
		if page == nil {
			page = &strings.Builder{}
			pages[area] = page
			fmt.Fprintf(page, "# %s\n\n%s\n\nMade from the migrations of %s. Written by\n`KAM_UPDATE_SCHEMA_DOCS=1 bash scripts/test-db.sh -run TestMigrations ./internal/integration`.\n",
				strings.ToUpper(area[:1])+area[1:], titles[area], sourceOf(area))
			var links []string
			for _, c := range constraints {
				if c.kind == "f" && areaOf[c.table] == area && c.references != c.table {
					links = append(links, fmt.Sprintf("    %s }o--|| %s : \"%s\"", c.references, c.table, strings.TrimSuffix(strings.TrimPrefix(c.def[:strings.Index(c.def, ")")], "FOREIGN KEY ("), ")")))
				}
			}
			if len(links) > 0 {
				slices.Sort(links)
				fmt.Fprintf(page, "\n```mermaid\nerDiagram\n%s\n```\n", strings.Join(slices.Compact(links), "\n"))
			}
		}
		fmt.Fprintf(page, "\n## %s\n\n| Column | Type | Null | Default |\n|---|---|---|---|\n", t)
		for _, c := range columns {
			if c.table != t {
				continue
			}
			def := c.def
			if c.identity {
				def = "identity"
			}
			null := "yes"
			if c.notNull {
				null = ""
			}
			fmt.Fprintf(page, "| %s | %s | %s | %s |\n", c.name, c.kind, null, cell(def))
		}
		var notes []string
		for _, c := range constraints {
			if c.table == t {
				notes = append(notes, "- "+cell(c.def))
			}
		}
		for _, i := range indexes {
			if i.table == t {
				notes = append(notes, "- "+cell(strings.ReplaceAll(strings.ReplaceAll(i.def, "public.", ""), " USING btree", "")))
			}
		}
		if len(notes) > 0 {
			fmt.Fprintf(page, "\n%s\n", strings.Join(notes, "\n"))
		}
	}
	out := map[string]string{}
	for area, page := range pages {
		out[area+".md"] = page.String()
	}
	return out, nil
}

// cell keeps text in one cell of a Markdown table.
func cell(s string) string { return strings.ReplaceAll(s, "|", `\|`) }

var (
	created = regexp.MustCompile(`(?im)^CREATE (?:VIEW|TABLE) (?:IF NOT EXISTS )?(\w+)`)
	renamed = regexp.MustCompile(`(?im)^ALTER TABLE (?:IF EXISTS )?(\w+) RENAME TO (\w+)`)
	// A migration of core that makes tables of several areas, such as the first, says the area of each before it
	// (-- area: items), and what each area is about (-- area items: Work items, …).
	inArea    = regexp.MustCompile(`(?m)^-- area: (\w+)\n(?:--.*\n)*CREATE (?:VIEW|TABLE) (?:IF NOT EXISTS )?(\w+)`)
	areaTitle = regexp.MustCompile(`(?m)^-- area (\w+): (.*)$`)
)

// areas says which area each table belongs to, and what each area is about. A table of core's is in the area of the
// migration that makes it, NNNN_<area>_<what>.sql, or the one it says (-- area: <area>), under the name it was last
// given; a provider's tables are an area of their own, named after it, such
// as slack. The title is the first comment of the area's first migration.
func areas() (map[string]string, map[string]string, error) {
	all, err := owners()
	if err != nil {
		return nil, nil, err
	}
	areaOf, titles := map[string]string{}, map[string]string{}
	for _, o := range all {
		for _, f := range o.Files {
			area := o.Name[strings.LastIndex(o.Name, "/")+1:]
			if o.Name == "core" {
				area = strings.SplitN(f.Name, "_", 3)[1]
			}
			if _, ok := titles[area]; !ok {
				if line, _, _ := strings.Cut(strings.TrimSpace(f.Up), "\n"); strings.HasPrefix(line, "-- ") {
					titles[area] = strings.TrimPrefix(line, "-- ")
				}
			}
			for _, m := range areaTitle.FindAllStringSubmatch(f.Up, -1) {
				if _, ok := titles[m[1]]; !ok {
					titles[m[1]] = m[2]
				}
			}
			for _, m := range created.FindAllStringSubmatch(f.Up, -1) {
				areaOf[m[1]] = area
			}
			for _, m := range inArea.FindAllStringSubmatch(f.Up, -1) {
				areaOf[m[2]] = m[1]
			}
			for _, m := range renamed.FindAllStringSubmatch(f.Up, -1) {
				if was, ok := areaOf[m[1]]; ok {
					areaOf[m[2]] = was
				}
			}
		}
	}
	return areaOf, titles, nil
}

// sourceOf names the migrations an area comes from: an integration's folder, or core's files of the area.
func sourceOf(area string) string {
	all, _ := owners()
	for _, o := range all {
		if o.Name == area && o.Name != "core" {
			return "`internal/integrations/" + area + "/migrations`"
		}
	}
	return "`internal/core/migrations/*_" + area + "_*.sql`"
}
