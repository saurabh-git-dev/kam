package migration

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Rebase moves a database that the migrations before the last fold made onto the fold's migrations, all in one
// transaction: the functions are written again from the fold's files, and schema_history lists the fold's migrations
// instead of the old ones. Tables and rows stay as they are. migration up runs the newer ones after. Before it changes
// the history it builds a database from the fold's files apart, in a schema of its own, and refuses when the two
// differ, as when the database had not run every migration before the fold. A database already on today's migrations
// is left as it is.
func Rebase(ctx context.Context, db *pgxpool.Pool) (bool, error) {
	all, err := owners()
	if err != nil {
		return false, err
	}
	return rebase(ctx, db, all)
}

// fold is the last migration of each owner that the fold made. A database is moved onto those, and migration up runs
// the newer ones after.
var fold = map[string]int{"core": 21, "github": 2, "slack": 2}

// Fold lists the fold's migrations in the order they run: what a database is moved onto.
func Fold() ([]File, error) {
	all, err := owners()
	if err != nil {
		return nil, err
	}
	return foldFiles(all), nil
}

func foldFiles(all []Owner) []File {
	return slices.DeleteFunc(Order(all), func(f File) bool { return f.Number > fold[f.Owner] })
}

func rebase(ctx context.Context, db *pgxpool.Pool, all []Owner) (bool, error) {
	files := foldFiles(all)
	tx, err := db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	if err := prepare(ctx, tx); err != nil {
		return false, err
	}
	done, err := history(ctx, tx)
	if err != nil {
		return false, err
	}
	if current(files, done) {
		return false, nil
	}
	for _, f := range files {
		for _, def := range functions.FindAllString(f.Up, -1) {
			if _, err := tx.Exec(ctx, "CREATE OR REPLACE"+strings.TrimPrefix(def, "CREATE")); err != nil {
				return false, fmt.Errorf("write again a function of %s/%s: %w", f.Owner, f.Name, err)
			}
		}
	}
	if err := sameAsFresh(ctx, tx, files); err != nil {
		return false, err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM schema_history; DELETE FROM schema_detached"); err != nil {
		return false, err
	}
	for _, f := range files {
		if _, err := tx.Exec(ctx, "INSERT INTO schema_history (owner, number, name, checksum, down) VALUES ($1,$2,$3,$4,$5)",
			f.Owner, f.Number, f.Name, f.Checksum, f.Down); err != nil {
			return false, err
		}
	}
	return true, tx.Commit(ctx)
}

// RunFold brings an empty database up to the fold's migrations alone, laid out as a database from before the fold:
// taking back newer migrations cannot do that, since a column they dropped comes back at the end of its table.
func RunFold(ctx context.Context, db *pgxpool.Pool) error {
	all, err := owners()
	if err != nil {
		return err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := prepare(ctx, tx); err != nil {
		return err
	}
	done, err := history(ctx, tx)
	if err != nil {
		return err
	}
	if len(done) > 0 {
		return errors.New("the database is not empty")
	}
	var only []string
	for _, f := range Order(all) {
		if f.Number <= fold[f.Owner] {
			only = append(only, f.ID())
		}
	}
	if err := apply(ctx, tx, all, nil, only); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// current says whether the history starts with the fold's migrations already.
func current(files []File, done []applied) bool {
	if len(done) < len(files) {
		return false
	}
	for i, f := range files {
		if a := done[i]; a.owner != f.Owner || a.number != f.Number || a.checksum != f.Checksum {
			return false
		}
	}
	return true
}

// functions finds each function a migration makes, as pg_dump writes them: its body between $$ or $_$.
var functions = regexp.MustCompile(`(?ms)^CREATE FUNCTION .*?(?:AS \$\$.*?\$\$|AS \$_\$.*?\$_\$);$`)

// The copy is built with public behind it on the search path, where the extensions' types and operators are.
func sameAsFresh(ctx context.Context, tx pgx.Tx, files []File) error {
	if _, err := tx.Exec(ctx, "CREATE SCHEMA migration_rebase; SET LOCAL search_path = migration_rebase, public"); err != nil {
		return err
	}
	for _, f := range files {
		if _, err := tx.Exec(ctx, f.Up); err != nil {
			return fmt.Errorf("build %s/%s apart: %w", f.Owner, f.Name, err)
		}
	}
	fresh, err := Describe(ctx, tx)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "SET LOCAL search_path = public"); err != nil {
		return err
	}
	have, err := Describe(ctx, tx)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "DROP SCHEMA migration_rebase CASCADE"); err != nil {
		return err
	}
	var differ []string
	first := func(line string) string { line, _, _ = strings.Cut(line, "\n"); return line }
	for _, line := range have {
		if !slices.Contains(fresh, line) {
			differ = append(differ, "only in the database: "+first(line))
		}
	}
	for _, line := range fresh {
		if !slices.Contains(have, line) {
			differ = append(differ, "only in today's migrations: "+first(line))
		}
	}
	if len(differ) > 0 {
		return errors.New("the database is not what today's migrations make, so it was left as it was:\n" + strings.Join(differ[:min(len(differ), 20)], "\n"))
	}
	return nil
}

// Describe lists what makes the tables of the first schema on the search path, as Postgres keeps it, without the
// lists of migrations, without where the sequences are, without the schema's name, and without what an extension brings.
func Describe(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}) ([]string, error) {
	rows, err := q.Query(ctx, `WITH ns AS (SELECT current_schema()::regnamespace AS oid),
t AS (SELECT c.oid, c.relname FROM pg_class c, ns WHERE c.relnamespace=ns.oid AND c.relkind IN ('r','v','p') AND c.relname NOT IN ('schema_history','schema_detached'))
SELECT replace(replace(line, chr(13), ''), current_schema()||'.', '') FROM (
 SELECT 'column '||t.relname||' '||row_number() OVER (PARTITION BY t.relname ORDER BY a.attnum)||' '||a.attname||' '||format_type(a.atttypid,a.atttypmod)
  ||' notnull='||a.attnotnull||' default='||coalesce(pg_get_expr(d.adbin,d.adrelid),'-')||' identity='||a.attidentity::text||' generated='||a.attgenerated::text AS line
  FROM t JOIN pg_attribute a ON a.attrelid=t.oid AND a.attnum>0 AND NOT a.attisdropped LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum
 UNION ALL SELECT 'constraint '||c.conrelid::regclass||' '||c.conname||' '||pg_get_constraintdef(c.oid) FROM pg_constraint c JOIN t ON t.oid=c.conrelid
 UNION ALL SELECT 'index '||i.relname||' '||pg_get_indexdef(i.oid) FROM pg_index x JOIN t ON t.oid=x.indrelid JOIN pg_class i ON i.oid=x.indexrelid
 UNION ALL SELECT 'function '||p.oid::regprocedure||' '||pg_get_functiondef(p.oid) FROM pg_proc p, ns WHERE p.pronamespace=ns.oid
  AND NOT EXISTS(SELECT 1 FROM pg_depend e WHERE e.classid='pg_proc'::regclass AND e.objid=p.oid AND e.deptype='e')
 UNION ALL SELECT 'trigger '||g.tgrelid::regclass||' '||pg_get_triggerdef(g.oid)||' enabled='||g.tgenabled::text FROM pg_trigger g JOIN t ON t.oid=g.tgrelid WHERE NOT g.tgisinternal
 UNION ALL SELECT 'view '||t.relname||' '||pg_get_viewdef(t.oid) FROM t JOIN pg_class c ON c.oid=t.oid AND c.relkind='v'
 UNION ALL SELECT 'sequence '||c.relname||' '||format_type(s.seqtypid,NULL)||' '||s.seqstart||' '||s.seqincrement FROM pg_sequence s JOIN pg_class c ON c.oid=s.seqrelid, ns WHERE c.relnamespace=ns.oid AND c.relname<>'schema_history_seq_seq'
 UNION ALL SELECT 'grant '||t.relname||' '||g.grantee||' '||g.privilege_type FROM information_schema.role_table_grants g JOIN t ON t.relname=g.table_name WHERE g.table_schema=current_schema() AND g.grantee<>current_user
 UNION ALL SELECT 'comment '||t.relname||' '||d.description FROM pg_description d JOIN t ON t.oid=d.objoid WHERE d.classoid='pg_class'::regclass
) x ORDER BY 1`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
