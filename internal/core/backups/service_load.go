package backups

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	shared "kam/internal/core/app/queries"
	"kam/internal/core/backups/queries"
	"kam/internal/database/migration"
	"kam/internal/platform/product"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TurnOff names the sign-in methods that a restore turns off for now. They are kept, so Root can turn them on again.
type TurnOff struct {
	Providers bool `json:"providers"`
	Passkeys  bool `json:"passkeys"`
	TwoStep   bool `json:"twoStep"`
}

// load replaces everything in the database with the backup, in one transaction: when anything fails, the data that
// was there stays. The database then goes with the key of this server, whose fingerprint is given. decide says what to
// turn off, or stops the restore.
func load(ctx context.Context, db *pgxpool.Pool, in io.Reader, passphrase, fingerprint string, decide func(Manifest) (TurnOff, error)) error {
	parts, m, err := readHead(in, passphrase)
	if err != nil {
		return err
	}
	off, err := decide(m)
	if err != nil {
		return err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	err = migration.Rebuild(ctx, tx, m.Migrations, func() error { return fill(ctx, tx, parts, m) })
	if err != nil {
		return err
	}
	q := queries.New(tx)
	if err := q.SettleRestoredRuns(ctx, pgtype.Timestamptz{Time: m.CreatedAt, Valid: true}); err != nil {
		return err
	}
	if err := shared.New(tx).AcceptSecretKey(ctx, fingerprint); err != nil {
		return err
	}
	if off.Providers {
		if err := q.PauseProviders(ctx); err != nil {
			return err
		}
	}
	if off.Passkeys {
		if err := q.PausePasskeys(ctx); err != nil {
			return err
		}
	}
	if off.TwoStep {
		if err := q.PauseTwoSteps(ctx); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// fill copies the tables of the backup into the empty tables. Foreign keys and triggers wait until all rows are in,
// so the order of the tables does not matter and nothing reacts to rows that only come back.
func fill(ctx context.Context, tx pgx.Tx, parts *reader, m Manifest) error {
	rows, err := tx.Query(ctx, `SELECT c.relname::text FROM pg_class c WHERE c.relnamespace='public'::regnamespace
 AND c.relkind IN ('r','p') AND NOT c.relispartition AND c.relname NOT IN ('schema_history','schema_detached') ORDER BY 1`)
	if err != nil {
		return err
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	quoted := make([]string, len(tables))
	for i, t := range tables {
		quoted[i] = pgx.Identifier{t}.Sanitize()
	}
	// The first files fill some tables, such as the roles. The backup has them as they were.
	if len(quoted) > 0 {
		if _, err := tx.Exec(ctx, "TRUNCATE "+strings.Join(quoted, ",")); err != nil {
			return err
		}
	}
	rows, err = tx.Query(ctx, `SELECT conrelid::regclass::text,conname::text,pg_get_constraintdef(oid) FROM pg_constraint
 WHERE contype='f' AND connamespace='public'::regnamespace ORDER BY 1,2`)
	if err != nil {
		return err
	}
	type key struct{ table, name, definition string }
	keys, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (key, error) {
		var k key
		return k, r.Scan(&k.table, &k.name, &k.definition)
	})
	if err != nil {
		return err
	}
	for _, k := range keys {
		if _, err := tx.Exec(ctx, fmt.Sprintf("ALTER TABLE %s DROP CONSTRAINT %s", k.table, pgx.Identifier{k.name}.Sanitize())); err != nil {
			return err
		}
	}
	for _, t := range quoted {
		if _, err := tx.Exec(ctx, "ALTER TABLE "+t+" DISABLE TRIGGER USER"); err != nil {
			return err
		}
	}
	known, err := columnsOf(ctx, tx)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, t := range m.Tables {
		name, err := parts.next()
		if err != nil {
			return fmt.Errorf("the backup is damaged: %w", err)
		}
		if name != partTable+t.Name {
			return fmt.Errorf("the backup is damaged: %s is not where it should be", t.Name)
		}
		if known[t.Name] == nil || seen[t.Name] {
			return fmt.Errorf("the backup has a table %q that its version of "+product.Name+" does not make", t.Name)
		}
		seen[t.Name] = true
		done, err := fillTable(ctx, tx, parts, t, known[t.Name])
		if err != nil {
			return err
		}
		if done.RowsAffected() != t.Rows {
			return fmt.Errorf("the backup is damaged: %s has %d rows instead of %d", t.Name, done.RowsAffected(), t.Rows)
		}
	}
	if name, err := parts.next(); !errors.Is(err, io.EOF) {
		if err == nil {
			err = fmt.Errorf("%s was not expected", name)
		}
		return fmt.Errorf("the backup is damaged: %w", err)
	}
	for _, t := range quoted {
		if _, err := tx.Exec(ctx, "ALTER TABLE "+t+" ENABLE TRIGGER USER"); err != nil {
			return err
		}
	}
	for _, k := range keys {
		if _, err := tx.Exec(ctx, fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT %s %s", k.table, pgx.Identifier{k.name}.Sanitize(), k.definition)); err != nil {
			return fmt.Errorf("the restored rows do not fit together (%s): %w", k.name, err)
		}
	}
	rows, err = tx.Query(ctx, "SELECT relname::text FROM pg_class WHERE relnamespace='public'::regnamespace AND relkind='S'")
	if err != nil {
		return err
	}
	sequences, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return err
	}
	for _, s := range m.Sequences {
		if !slices.Contains(sequences, s.Name) {
			return fmt.Errorf("the backup has a sequence %q that its version of "+product.Name+" does not make", s.Name)
		}
		if _, err := tx.Exec(ctx, "SELECT setval($1::regclass,$2,$3)", pgx.Identifier{s.Name}.Sanitize(), s.Last, s.Called); err != nil {
			return fmt.Errorf("sequence %s: %w", s.Name, err)
		}
	}
	return nil
}

// columnsOf gives the columns that each table takes. The names in a backup come from outside, so only these are used.
func columnsOf(ctx context.Context, tx pgx.Tx) (map[string][]string, error) {
	rows, err := tx.Query(ctx, tableColumns)
	if err != nil {
		return nil, err
	}
	tables, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Table, error) {
		var t Table
		return t, r.Scan(&t.Name, &t.Columns)
	})
	known := map[string][]string{}
	for _, t := range tables {
		known[t.Name] = t.Columns
	}
	return known, err
}

// removedColumns are columns of older backups that the migrations of today no longer make. What is in them is dropped.
var removedColumns = map[string][]string{"backup_settings": {"sealed_passphrase"}}

func fillTable(ctx context.Context, tx pgx.Tx, parts io.Reader, t Table, columns []string) (pgconn.CommandTag, error) {
	var none pgconn.CommandTag
	if len(t.Columns) == 0 {
		return none, fmt.Errorf("the backup is damaged: %s has no columns", t.Name)
	}
	var kept, removed []string
	for i, c := range t.Columns {
		switch {
		case slices.Contains(t.Columns[:i], c):
			return none, fmt.Errorf("the backup is damaged: %s has the column %q twice", t.Name, c)
		case slices.Contains(columns, c):
			kept = append(kept, c)
		case slices.Contains(removedColumns[t.Name], c):
			removed = append(removed, c)
		default:
			return none, fmt.Errorf("the backup has a column %q in %s that its version of "+product.Name+" does not make", c, t.Name)
		}
	}
	table := pgx.Identifier{t.Name}.Sanitize()
	into := table
	if len(removed) > 0 {
		into = "pg_temp.restored_rows"
		sql := "CREATE TEMP TABLE restored_rows ON COMMIT DROP AS SELECT " + columnList(kept)
		for _, c := range removed {
			sql += ",NULL::text AS " + pgx.Identifier{c}.Sanitize()
		}
		if _, err := tx.Exec(ctx, sql+" FROM "+table+" LIMIT 0"); err != nil {
			return none, err
		}
	}
	done, err := tx.Conn().PgConn().CopyFrom(ctx, parts, fmt.Sprintf("COPY %s (%s) FROM STDIN", into, columnList(t.Columns)))
	if err != nil {
		return none, fmt.Errorf("restore %s: %w", t.Name, err)
	}
	if len(removed) > 0 {
		sql := fmt.Sprintf("INSERT INTO %s (%s) SELECT %s FROM %s", table, columnList(kept), columnList(kept), into)
		if _, err := tx.Exec(ctx, sql); err != nil {
			return none, fmt.Errorf("restore %s: %w", t.Name, err)
		}
		if _, err := tx.Exec(ctx, "DROP TABLE "+into); err != nil {
			return none, err
		}
	}
	return done, nil
}
