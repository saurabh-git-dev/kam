package migration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"

	"kam/internal/database/migration/rules"
	"kam/internal/platform/product"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// An integration taken out of the build keeps its tables, but nothing of it may stand in core's way: before core's
// migrations run, its triggers on core's tables are turned off and its foreign keys into core's tables are dropped,
// each kept in schema_detached to put back. When it comes back, they are put back first, the foreign keys NOT VALID
// for the rows core changed meanwhile. Drop removes it for good.

const detachedTable = `CREATE TABLE IF NOT EXISTS schema_detached (
 owner text NOT NULL,
 kind text NOT NULL,
 name text NOT NULL,
 on_table text NOT NULL,
 definition text NOT NULL,
 PRIMARY KEY (owner, kind, name, on_table))`

// noticeKind is the kind of the admin notice that an integration is out of the build.
func noticeKind(owner string) string {
	kind := "integration_removed:" + owner
	return kind[:min(len(kind), 40)]
}

// detach turns off what the integration has on core's tables, once: what is already off is left.
func detach(ctx context.Context, tx pgx.Tx, owner string) error {
	prefix := rules.Prefix(owner)
	rows, err := tx.Query(ctx, `SELECT t.tgname, c.relname FROM pg_trigger t JOIN pg_class c ON c.oid=t.tgrelid
WHERE NOT t.tgisinternal AND t.tgenabled<>'D' AND c.relnamespace='public'::regnamespace
 AND left(t.tgname, length($1))=$1 AND left(c.relname, length($1))<>$1`, prefix)
	if err != nil {
		return err
	}
	triggers, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) ([2]string, error) {
		var t [2]string
		return t, r.Scan(&t[0], &t[1])
	})
	if err != nil {
		return err
	}
	for _, t := range triggers {
		if _, err := tx.Exec(ctx, `INSERT INTO schema_detached(owner,kind,name,on_table,definition) VALUES ($1,'trigger',$2,$3,'')
ON CONFLICT DO NOTHING`, owner, t[0], t[1]); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, fmt.Sprintf("ALTER TABLE %s DISABLE TRIGGER %s", quote(t[1]), quote(t[0]))); err != nil {
			return err
		}
	}
	rows, err = tx.Query(ctx, `SELECT con.conname, src.relname, pg_get_constraintdef(con.oid) FROM pg_constraint con
JOIN pg_class src ON src.oid=con.conrelid JOIN pg_class dst ON dst.oid=con.confrelid
WHERE con.contype='f' AND con.connamespace='public'::regnamespace
 AND left(src.relname, length($1))=$1 AND left(dst.relname, length($1))<>$1`, prefix)
	if err != nil {
		return err
	}
	keys, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) ([3]string, error) {
		var k [3]string
		return k, r.Scan(&k[0], &k[1], &k[2])
	})
	if err != nil {
		return err
	}
	for _, k := range keys {
		if _, err := tx.Exec(ctx, `INSERT INTO schema_detached(owner,kind,name,on_table,definition) VALUES ($1,'foreign_key',$2,$3,$4)
ON CONFLICT DO NOTHING`, owner, k[0], k[1], k[2]); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s", quote(k[1]), quote(k[0]))); err != nil {
			return err
		}
	}
	if len(triggers)+len(keys) > 0 {
		slog.Warn("an integration with tables in the database is not in this "+product.Name+": its triggers on core's tables are off and its foreign keys into them are dropped until it comes back, or until "+product.Name+" migration drop removes it",
			"integration", owner, "triggers", len(triggers), "foreign_keys", len(keys))
	}
	var notices bool
	if err := tx.QueryRow(ctx, "SELECT to_regclass('public.admin_notices') IS NOT NULL").Scan(&notices); err != nil || !notices {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO admin_notices(kind,title,body) VALUES ($1,$2,$3) ON CONFLICT DO NOTHING`, noticeKind(owner),
		"An integration was taken out of "+product.Name+": "+owner,
		"Its tables stay in the database, apart from core's. To remove them for good, run "+product.Name+" migration drop "+owner+
			" on the server: it writes their rows to a file first. To keep using it, run an "+product.Name+" that has it again.")
	return err
}

// attach puts back what detach turned off, when the integration is in the build again.
func attach(ctx context.Context, tx pgx.Tx, owner string) error {
	rows, err := tx.Query(ctx, "SELECT kind, name, on_table, definition FROM schema_detached WHERE owner=$1", owner)
	if err != nil {
		return err
	}
	saved, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) ([4]string, error) {
		var d [4]string
		return d, r.Scan(&d[0], &d[1], &d[2], &d[3])
	})
	if err != nil || len(saved) == 0 {
		return err
	}
	for _, d := range saved {
		var sql string
		switch d[0] {
		case "trigger":
			sql = fmt.Sprintf("ALTER TABLE %s ENABLE TRIGGER %s", quote(d[2]), quote(d[1]))
		case "foreign_key":
			sql = fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s %s NOT VALID", quote(d[2]), quote(d[1]), d[3])
		default:
			return fmt.Errorf("schema_detached has a %s of %s, which this "+product.Name+" does not know", d[0], owner)
		}
		if _, err := tx.Exec(ctx, sql); err != nil {
			return fmt.Errorf("putting back %s %s of %s: %w", d[0], d[1], owner, err)
		}
	}
	if _, err := tx.Exec(ctx, "DELETE FROM schema_detached WHERE owner=$1", owner); err != nil {
		return err
	}
	slog.Info("an integration is back: its triggers and foreign keys are in place again", "integration", owner)
	_, err = tx.Exec(ctx, "UPDATE admin_notices SET dismissed_at=now() WHERE kind=$1 AND dismissed_at IS NULL", noticeKind(owner))
	return err
}

// Drop removes an integration that is out of the build for good: it writes the rows of its tables to backup, one
// JSON object a line, then drops everything named with its prefix and forgets its migrations.
func Drop(ctx context.Context, db *pgxpool.Pool, owner string, backup io.Writer) error {
	all, err := owners()
	if err != nil {
		return err
	}
	return drop(ctx, db, owner, backup, all)
}

// drop is Drop with the migrations of this kam given.
func drop(ctx context.Context, db *pgxpool.Pool, owner string, backup io.Writer, all []Owner) error {
	if owner == rules.Core || slices.ContainsFunc(all, func(o Owner) bool { return o.Name == owner }) {
		return fmt.Errorf("%s is part of this "+product.Name+": only an integration taken out of the build can be dropped", owner)
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := prepare(ctx, tx); err != nil {
		return err
	}
	var known bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM schema_history WHERE owner=$1)", owner).Scan(&known); err != nil {
		return err
	}
	if !known {
		return fmt.Errorf("the database has no migrations of %s", owner)
	}
	prefix := rules.Prefix(owner)
	rows, err := tx.Query(ctx, `SELECT relname FROM pg_class WHERE relnamespace='public'::regnamespace AND relkind IN ('r','p')
 AND left(relname, length($1))=$1 ORDER BY relname`, prefix)
	if err != nil {
		return err
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	out := json.NewEncoder(backup)
	for _, table := range tables {
		rows, err := tx.Query(ctx, fmt.Sprintf("SELECT to_jsonb(t) FROM %s t", quote(table)))
		if err != nil {
			return err
		}
		lines, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
		if err != nil {
			return err
		}
		for _, line := range lines {
			if err := out.Encode(map[string]any{"table": table, "row": line}); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `DO $$
DECLARE r record; p text := `+literal(prefix)+`;
BEGIN
 FOR r IN SELECT t.tgname, c.relname FROM pg_trigger t JOIN pg_class c ON c.oid=t.tgrelid
  WHERE NOT t.tgisinternal AND c.relnamespace='public'::regnamespace AND left(t.tgname, length(p))=p LOOP
  EXECUTE format('DROP TRIGGER %I ON %I', r.tgname, r.relname);
 END LOOP;
 FOR r IN SELECT relname FROM pg_class WHERE relnamespace='public'::regnamespace AND relkind IN ('v','m') AND left(relname, length(p))=p LOOP
  EXECUTE format('DROP VIEW IF EXISTS %I CASCADE', r.relname);
 END LOOP;
 FOR r IN SELECT relname FROM pg_class WHERE relnamespace='public'::regnamespace AND relkind IN ('r','p') AND left(relname, length(p))=p LOOP
  EXECUTE format('DROP TABLE IF EXISTS %I CASCADE', r.relname);
 END LOOP;
 FOR r IN SELECT relname FROM pg_class WHERE relnamespace='public'::regnamespace AND relkind='S' AND left(relname, length(p))=p LOOP
  EXECUTE format('DROP SEQUENCE IF EXISTS %I CASCADE', r.relname);
 END LOOP;
 FOR r IN SELECT oid::regprocedure AS f FROM pg_proc WHERE pronamespace='public'::regnamespace AND left(proname, length(p))=p LOOP
  EXECUTE format('DROP FUNCTION IF EXISTS %s CASCADE', r.f);
 END LOOP;
 FOR r IN SELECT typname FROM pg_type WHERE typnamespace='public'::regnamespace AND typrelid=0 AND typelem=0 AND left(typname, length(p))=p LOOP
  EXECUTE format('DROP TYPE IF EXISTS %I CASCADE', r.typname);
 END LOOP;
END $$`); err != nil {
		return err
	}
	names, err := catalog(ctx, tx)
	if err != nil {
		return err
	}
	var left []string
	for name := range names {
		if _, n, _ := strings.Cut(name, ":"); strings.HasPrefix(n, prefix) {
			left = append(left, name)
		}
	}
	if len(left) > 0 {
		slices.Sort(left)
		return fmt.Errorf("dropping %s left %s", owner, strings.Join(left, ", "))
	}
	for _, sql := range []string{"DELETE FROM schema_history WHERE owner=$1", "DELETE FROM schema_detached WHERE owner=$1"} {
		if _, err := tx.Exec(ctx, sql, owner); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE admin_notices SET dismissed_at=now() WHERE kind=$1 AND dismissed_at IS NULL`, noticeKind(owner)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// quote is an identifier as SQL writes it.
func quote(name string) string { return pgx.Identifier{name}.Sanitize() }

// literal is a text as SQL writes it.
func literal(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
