package database

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// querier is a pool or a transaction: what the comparisons read through.
type querier interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

// foldServer is the test's Postgres: its databases are made through admin, and pg_dump and psql run in its container.
type foldServer struct {
	container string
	admin     *pgxpool.Pool
	address   *url.URL
}

// create makes an empty database of that name, dropping one left by an earlier run.
func (s foldServer) create(t *testing.T, name string) *pgxpool.Pool {
	t.Helper()
	ctx := t.Context()
	if _, err := s.admin.Exec(ctx, "DROP DATABASE IF EXISTS "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.admin.Exec(ctx, "CREATE DATABASE "+pgx.Identifier{name}.Sanitize()); err != nil {
		t.Fatal(err)
	}
	address := *s.address
	address.Path = "/" + name
	db, err := pgxpool.New(ctx, address.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}

func (s foldServer) run(t *testing.T, input []byte, args ...string) []byte {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "docker", append([]string{"exec", "-i", s.container}, args...)...)
	cmd.Stdin = bytes.NewReader(input)
	var out, problem bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &problem
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s: %v\n%s", strings.Join(args, " "), err, problem.String())
	}
	return out.Bytes()
}

// dump is the whole database as pg_dump writes it: its schema, and its rows too when rows is set.
func (s foldServer) dump(t *testing.T, name string, rows bool) []byte {
	args := []string{"pg_dump", "-U", "postgres", "-d", name}
	if !rows {
		args = append(args, "--schema-only")
	}
	return s.run(t, nil, args...)
}

// load runs SQL, such as a dump, into the database through psql, stopping at the first error.
func (s foldServer) load(t *testing.T, name string, sql []byte) {
	s.run(t, sql, "psql", "-U", "postgres", "-q", "-v", "ON_ERROR_STOP=1", "-d", name)
}

// schema is the lines of pg_dump's schema, without what says when and by which version it was made and the random key
// of \restrict.
func (s foldServer) schema(t *testing.T, name string) []string {
	t.Helper()
	var lines []string
	for line := range strings.SplitSeq(strings.ReplaceAll(string(s.dump(t, name, false)), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, `\restrict`) || strings.HasPrefix(line, `\unrestrict`) ||
			strings.HasPrefix(line, "-- Dumped from") || strings.HasPrefix(line, "-- Dumped by") {
			continue
		}
		lines = append(lines, line)
	}
	if len(lines) < 100 {
		t.Fatalf("pg_dump of %s gave too little: %q", name, lines)
	}
	return lines
}

// differ lists what one side has more often than the other, at most 30 lines; empty when they are the same.
func differ(aName string, a []string, bName string, b []string) []string {
	count := map[string]int{}
	for _, line := range a {
		count[line]++
	}
	for _, line := range b {
		count[line]--
	}
	var out []string
	for _, line := range a {
		if count[line] > 0 {
			out = append(out, "only in "+aName+": "+line)
			count[line]--
		}
	}
	for _, line := range b {
		if count[line] < 0 {
			out = append(out, "only in "+bName+": "+line)
			count[line]++
		}
	}
	if !slices.Equal(a, b) && len(out) == 0 {
		out = append(out, "the same lines in another order")
	}
	return out[:min(len(out), 30)]
}

// userTables are the tables of public but the lists of migrations, by name.
func userTables(ctx context.Context, q querier) ([]string, error) {
	rows, err := q.Query(ctx, `SELECT relname::text FROM pg_class WHERE relnamespace='public'::regnamespace AND relkind IN ('r','p')
 AND NOT relispartition AND relname NOT IN ('schema_history','schema_detached') ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// seedRows lists every row of every table but the lists of migrations, as JSON in a stable order. A column in
// generated is left out where its expression is empty, or shown as the expression over the row t.
func seedRows(ctx context.Context, q querier, generated map[string]string) ([]string, error) {
	tables, err := userTables(ctx, q)
	if err != nil {
		return nil, err
	}
	var all []string
	for _, table := range tables {
		rows, err := q.Query(ctx, `SELECT attname::text FROM pg_attribute WHERE attrelid=$1::regclass AND attnum>0 AND NOT attisdropped ORDER BY attnum`, table)
		if err != nil {
			return nil, err
		}
		columns, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, err
		}
		var shown []string
		for _, c := range columns {
			expr, special := generated[table+"."+c]
			switch {
			case !special:
				shown = append(shown, "t."+pgx.Identifier{c}.Sanitize())
			case expr != "":
				shown = append(shown, expr+" AS "+pgx.Identifier{c}.Sanitize())
			}
		}
		sql := fmt.Sprintf("SELECT $1::text||' '||row_to_json(x)::text FROM (SELECT %s FROM %s t) x ORDER BY 1", strings.Join(shown, ","), pgx.Identifier{table}.Sanitize())
		rows, err = q.Query(ctx, sql, table)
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

// generatedColumns are the columns of tables with rows whose value comes from a default that differs each time it
// runs, or from an identity.
func generatedColumns(ctx context.Context, q querier) ([]string, error) {
	tables, err := userTables(ctx, q)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, table := range tables {
		var any bool
		if err := q.QueryRow(ctx, "SELECT EXISTS(SELECT FROM "+pgx.Identifier{table}.Sanitize()+")").Scan(&any); err != nil {
			return nil, err
		}
		if !any {
			continue
		}
		rows, err := q.Query(ctx, `SELECT $1||'.'||a.attname FROM pg_attribute a LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum
 WHERE a.attrelid=$1::regclass AND a.attnum>0 AND NOT a.attisdropped
 AND (a.attidentity<>'' OR pg_get_expr(d.adbin,d.adrelid) ~ '(now|clock_timestamp|statement_timestamp|gen_random_uuid|random|nextval)\(')
 ORDER BY 1`, table)
		if err != nil {
			return nil, err
		}
		columns, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, err
		}
		out = append(out, columns...)
	}
	return out, nil
}

// tableSums are the number of rows and a checksum of all of them, of every table but the lists of migrations.
func tableSums(ctx context.Context, q querier) ([]string, error) {
	tables, err := userTables(ctx, q)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, table := range tables {
		var line string
		if err := q.QueryRow(ctx, fmt.Sprintf(`SELECT $1::text||' '||count(*)||' '||md5(coalesce(string_agg(t::text, E'\n' ORDER BY t::text),'')) FROM %s t`,
			pgx.Identifier{table}.Sanitize()), table).Scan(&line); err != nil {
			return nil, err
		}
		out = append(out, line)
	}
	return out, nil
}

type fillColumn struct {
	name, kind, category string
	required, array      bool
}

// fillEmpty puts rows into every table that has none, with foreign keys and triggers off as a restore has them, and
// gives the tables it could not fill, each with why.
func fillEmpty(ctx context.Context, db *pgxpool.Pool) (left map[string]string, filledTables []string, err error) {
	tables, err := userTables(ctx, db)
	if err != nil {
		return nil, nil, err
	}
	left = map[string]string{}
	for _, table := range tables {
		var any bool
		if err := db.QueryRow(ctx, "SELECT EXISTS(SELECT FROM "+pgx.Identifier{table}.Sanitize()+")").Scan(&any); err != nil {
			return nil, nil, err
		}
		if any {
			continue
		}
		filled := 0
		var last error
		for n := range 2 {
			if err := fillOne(ctx, db, table, n); err != nil {
				last = err
				continue
			}
			filled++
		}
		if filled == 0 {
			left[table] = last.Error()
			continue
		}
		filledTables = append(filledTables, table)
	}
	return left, filledTables, nil
}

// emptyAgain takes out the rows fillEmpty put in. They point at rows that are not there, which a foreign key that a
// later migration adds would refuse.
func emptyAgain(ctx context.Context, db *pgxpool.Pool, tables []string) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SET LOCAL session_replication_role=replica"); err != nil {
		return err
	}
	for _, table := range tables {
		if _, err := tx.Exec(ctx, "DELETE FROM "+pgx.Identifier{table}.Sanitize()); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

var checkLiteral = regexp.MustCompile(`'((?:[^']|'')*)'::`)

// fillOne adds a row to the table: columns that must have a value get one of their type, and a check that fails is
// tried again with its columns set or left empty and with the words the check names.
func fillOne(ctx context.Context, db *pgxpool.Pool, table string, n int) error {
	rows, err := db.Query(ctx, `SELECT a.attname::text, format_type(a.atttypid,a.atttypmod), coalesce(e.typcategory, t.typcategory)::text,
 a.attnotnull AND NOT a.atthasdef AND a.attidentity='' AND a.attgenerated='', t.typcategory='A'
 FROM pg_attribute a JOIN pg_type t ON t.oid=a.atttypid LEFT JOIN pg_type e ON e.oid=t.typelem AND t.typcategory='A'
 WHERE a.attrelid=$1::regclass AND a.attnum>0 AND NOT a.attisdropped AND a.attgenerated='' AND a.attidentity<>'a' ORDER BY a.attnum`, table)
	if err != nil {
		return err
	}
	columns, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (fillColumn, error) {
		var c fillColumn
		return c, r.Scan(&c.name, &c.kind, &c.category, &c.required, &c.array)
	})
	if err != nil {
		return err
	}
	set := map[string]string{}
	for _, c := range columns {
		if c.required {
			set[c.name] = valueOf(c, n)
		}
	}
	for range 12 {
		err := insertRow(ctx, db, table, set)
		var pgErr *pgconn.PgError
		if err == nil || !errors.As(err, &pgErr) || pgErr.Code != "23514" {
			return err
		}
		var def string
		if err := db.QueryRow(ctx, "SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conrelid=$1::regclass AND conname=$2", table, pgErr.ConstraintName).Scan(&def); err != nil {
			return err
		}
		next, inserted, ok := satisfy(ctx, db, table, columns, set, pgErr.ConstraintName, def, n)
		if !ok {
			return fmt.Errorf("no row passes %s: %s", pgErr.ConstraintName, def)
		}
		if inserted {
			return nil
		}
		set = next
	}
	return errors.New("too many checks failed")
}

// satisfy tries the columns a check names, each unset, set to a value of its type or to a word in the check, until a
// row passes it. inserted says the row is in; otherwise the values pass this check and another one failed.
func satisfy(ctx context.Context, db *pgxpool.Pool, table string, columns []fillColumn, set map[string]string, check, def string, n int) (values map[string]string, inserted, ok bool) {
	var named []fillColumn
	for _, c := range columns {
		if regexp.MustCompile(`\b` + regexp.QuoteMeta(c.name) + `\b`).MatchString(def) {
			named = append(named, c)
		}
	}
	var words []string
	for _, m := range checkLiteral.FindAllStringSubmatch(def, -1) {
		words = append(words, m[1])
	}
	words = append(words, "A", "ABC", "abc", "F0LD1", "00000000-0000-4000-8000-000000000001", "x@example.test", "https://example.test", "0", "1")
	options := func(c fillColumn) []string {
		var out []string
		if !c.required {
			out = append(out, "")
		}
		out = append(out, valueOf(c, n))
		if c.category == "S" {
			for _, w := range words {
				value := "'" + strings.ReplaceAll(w, "'", "''") + "'"
				if c.array {
					value = "ARRAY[" + value + "]"
				}
				out = append(out, value+"::"+c.kind)
			}
		}
		return out
	}
	var try func(i int, got map[string]string) (map[string]string, bool)
	tries := 0
	try = func(i int, got map[string]string) (map[string]string, bool) {
		if i == len(named) {
			tries++
			if tries > 400 {
				return nil, false
			}
			err := insertRow(ctx, db, table, got)
			var pgErr *pgconn.PgError
			if err == nil {
				inserted = true
				return got, true
			}
			if errors.As(err, &pgErr) && pgErr.Code == "23514" && pgErr.ConstraintName != check {
				return got, true
			}
			return nil, false
		}
		for _, value := range options(named[i]) {
			next := map[string]string{}
			for k, v := range got {
				next[k] = v
			}
			if value == "" {
				delete(next, named[i].name)
			} else {
				next[named[i].name] = value
			}
			if found, ok := try(i+1, next); ok {
				return found, true
			}
		}
		return nil, false
	}
	values, ok = try(0, set)
	return values, inserted, ok
}

// insertRow inserts the values and takes the row back, so only a row that passes everything is kept by fillOne.
func insertRow(ctx context.Context, db *pgxpool.Pool, table string, set map[string]string) error {
	names := make([]string, 0, len(set))
	for name := range set {
		names = append(names, name)
	}
	slices.Sort(names)
	var columns, values []string
	for _, name := range names {
		columns = append(columns, pgx.Identifier{name}.Sanitize())
		values = append(values, set[name])
	}
	sql := "INSERT INTO " + pgx.Identifier{table}.Sanitize() + " DEFAULT VALUES"
	if len(names) > 0 {
		sql = fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", pgx.Identifier{table}.Sanitize(), strings.Join(columns, ","), strings.Join(values, ","))
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "SET LOCAL session_replication_role=replica"); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, sql); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// valueOf is a value of the column's type that differs for each n.
func valueOf(c fillColumn, n int) string {
	one := map[string]string{
		"S": fmt.Sprintf("'fold %d'", n), "N": fmt.Sprint(n + 1), "B": "true", "D": "now()", "T": "'1 hour'",
		"I": "'127.0.0.1'",
	}[c.category]
	switch {
	case strings.HasPrefix(c.kind, "uuid"):
		one = "gen_random_uuid()"
	case strings.HasPrefix(c.kind, "jsonb"), strings.HasPrefix(c.kind, "json"):
		one = "'{}'"
	case strings.HasPrefix(c.kind, "bytea"):
		one = `'\x00'`
	case strings.HasPrefix(c.kind, "date"):
		one = "current_date"
	case strings.HasPrefix(c.kind, "time without"):
		one = "'09:00'"
	}
	if c.array {
		if one == "" {
			return "'{}'::" + c.kind
		}
		return "ARRAY[" + one + "]::" + c.kind
	}
	if one == "" {
		one = "NULL"
	}
	return "(" + one + ")::" + c.kind
}
