// Package migration makes the database of kam and keeps it up to date.
//
// The migrations are written next to what they belong to: core's in internal/core/migrations, a provider's in the
// migrations folder of its own. go generate ./internal/database/migrations combines them, after checking them
// (package rules), and kam embeds the result. They run in one order: each of core's, by number, then the providers'
// that need it (-- needs: core/NNNN_<words>), by provider and number. What ran is in schema_history, with its way down,
// so a migration can be taken back even after its file is gone.
package migration

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"

	"kam/internal/database/migration/rules"
	"kam/internal/database/migrations"
	"kam/internal/platform/product"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// File is one migration of one owner. A provider's needs a migration of core, as core/NNNN_<words>.
type File struct {
	Owner, Name, Up, Down, Checksum, Needs string
	Number                                 int
}

// ID names a migration as schema_history and backups list it: core/0012, slack/0001.
func (f File) ID() string { return fmt.Sprintf("%s/%04d", f.Owner, f.Number) }

// Owner is core or one provider, with its migrations in order.
type Owner struct {
	Name, Prefix string
	Files        []File
}

// owners reads the combined migrations: core first, then the providers.
func owners() ([]Owner, error) {
	text, err := fs.ReadFile(migrations.Files, "manifest.json")
	if err != nil {
		return nil, errors.New("the migrations are not combined: run go generate ./internal/database/migrations")
	}
	var manifest []struct {
		Owner  string
		Prefix string
		Files  []struct{ Name, Checksum, Needs string }
	}
	if err := json.Unmarshal(text, &manifest); err != nil {
		return nil, err
	}
	var out []Owner
	for _, m := range manifest {
		o := Owner{Name: m.Owner, Prefix: m.Prefix}
		for _, f := range m.Files {
			body, err := fs.ReadFile(migrations.Files, m.Owner+"/"+f.Name)
			if err != nil {
				return nil, err
			}
			if rules.Checksum(string(body)) != f.Checksum {
				return nil, fmt.Errorf("%s/%s changed after it was combined: run go generate ./internal/database/migrations", m.Owner, f.Name)
			}
			up, down, err := rules.Split(f.Name, string(body))
			if err != nil {
				return nil, err
			}
			n, err := rules.Number(f.Name)
			if err != nil {
				return nil, err
			}
			if m.Owner != rules.Core && f.Needs == "" {
				return nil, fmt.Errorf("%s/%s does not say which migration of core it needs: run go generate ./internal/database/migrations", m.Owner, f.Name)
			}
			o.Files = append(o.Files, File{Owner: m.Owner, Name: f.Name, Up: up, Down: down, Checksum: f.Checksum, Needs: f.Needs, Number: n})
		}
		out = append(out, o)
	}
	if len(out) == 0 || out[0].Name != rules.Core {
		return nil, errors.New("the combined migrations have no core: run go generate ./internal/database/migrations")
	}
	return out, nil
}

// Owners lists core and the providers of this kam with their migrations, in the order they run.
func Owners() ([]Owner, error) { return owners() }

// applied is a row of schema_history.
type applied struct {
	owner, name, checksum, down string
	number                      int
	seq                         int64
}

// prepare locks the migrations against another kam and makes the table that records them.
func prepare(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(15409, 1)"); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_history (
 seq bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
 owner text NOT NULL,
 number int NOT NULL,
 name text NOT NULL,
 checksum text NOT NULL,
 down text NOT NULL,
 applied_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY (owner, number));
`+detachedTable+`;
SET LOCAL check_function_bodies = off`)
	return err
}

func history(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}) ([]applied, error) {
	rows, err := q.Query(ctx, "SELECT owner, number, name, checksum, down, seq FROM schema_history ORDER BY seq")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (applied, error) {
		var a applied
		return a, r.Scan(&a.owner, &a.number, &a.name, &a.checksum, &a.down, &a.seq)
	})
}

// Run brings the database up to date, or takes back the last migration.
func Run(ctx context.Context, db *pgxpool.Pool, revert bool) error {
	all, err := owners()
	if err != nil {
		return err
	}
	return run(ctx, db, revert, all)
}

// run is Run with the migrations of this kam given.
func run(ctx context.Context, db *pgxpool.Pool, revert bool, all []Owner) error {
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
	gone, err := compare(all, done)
	if err != nil {
		return err
	}
	for _, o := range gone {
		if err := detach(ctx, tx, o); err != nil {
			return err
		}
	}
	for _, o := range all {
		if err := attach(ctx, tx, o.Name); err != nil {
			return err
		}
	}
	if revert {
		if len(done) == 0 {
			return errors.New("there is no migration to take back")
		}
		if err := back(ctx, tx, done[len(done)-1]); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if err := apply(ctx, tx, all, done, nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// compare checks the history against this kam: an applied file is never changed, and a database that has more of
// an owner's migrations than this kam comes from a newer one. gone are the owners this kam lacks: integrations
// taken out of the build, whose tables stay apart from core's (detach).
func compare(all []Owner, done []applied) (gone []string, err error) {
	byOwner := map[string]Owner{}
	for _, o := range all {
		byOwner[o.Name] = o
	}
	for _, a := range done {
		o, ok := byOwner[a.owner]
		if !ok {
			if !slices.Contains(gone, a.owner) {
				gone = append(gone, a.owner)
			}
			continue
		}
		if a.number > len(o.Files) {
			return nil, fmt.Errorf("the database has migration %s/%04d, which this "+product.Name+" does not have: it comes from a newer "+product.Name, a.owner, a.number)
		}
		if f := o.Files[a.number-1]; f.Checksum != a.checksum {
			return nil, fmt.Errorf("%s/%s was changed after it was applied: add a new migration instead", a.owner, f.Name)
		}
	}
	return gone, nil
}

// Order lists every migration in the order they run: each of core's, then the providers' that need it, by provider
// and number.
func Order(all []Owner) []File {
	after := map[string][]File{}
	var core []File
	for _, o := range all {
		if o.Name == rules.Core {
			core = o.Files
			continue
		}
		for _, f := range o.Files {
			after[f.Needs] = append(after[f.Needs], f)
		}
	}
	var out []File
	for _, f := range core {
		out = append(out, f)
		then := after[rules.Core+"/"+strings.TrimSuffix(f.Name, ".sql")]
		slices.SortStableFunc(then, func(a, b File) int {
			return cmp.Or(strings.Compare(a.Owner, b.Owner), a.Number-b.Number)
		})
		out = append(out, then...)
	}
	return out
}

// apply runs every migration not yet applied, in their order, and records each. A provider's runs only once the
// migration of core it needs ran, under the name it needs. only, when set, limits it to those migrations, in its order.
func apply(ctx context.Context, tx pgx.Tx, all []Owner, done []applied, only []string) error {
	have := map[string]bool{}
	ran := map[string]bool{}
	for _, a := range done {
		have[fmt.Sprintf("%s/%04d", a.owner, a.number)] = true
		ran[a.owner+"/"+strings.TrimSuffix(a.name, ".sql")] = true
	}
	files := Order(all)
	if only != nil {
		byID := map[string]File{}
		for _, f := range files {
			byID[f.ID()] = f
		}
		files = files[:0]
		for _, id := range only {
			files = append(files, byID[id])
		}
	}
	for _, f := range files {
		if have[f.ID()] {
			continue
		}
		if f.Owner != rules.Core && !ran[f.Needs] {
			return fmt.Errorf("%s/%s needs %s, which this database has not run", f.Owner, f.Name, f.Needs)
		}
		var before map[string]bool
		if f.Owner != rules.Core {
			var err error
			if before, err = catalog(ctx, tx); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, f.Up); err != nil {
			return fmt.Errorf("%s/%s: %w", f.Owner, f.Name, err)
		}
		if f.Owner != rules.Core {
			after, err := catalog(ctx, tx)
			if err != nil {
				return err
			}
			for name := range after {
				if !before[name] && !strings.HasPrefix(name[strings.Index(name, ":")+1:], rules.Prefix(f.Owner)) {
					return fmt.Errorf("%s/%s made %s, which does not start with %s", f.Owner, f.Name, name, rules.Prefix(f.Owner))
				}
			}
		}
		if _, err := tx.Exec(ctx, "INSERT INTO schema_history (owner, number, name, checksum, down) VALUES ($1,$2,$3,$4,$5)",
			f.Owner, f.Number, f.Name, f.Checksum, f.Down); err != nil {
			return err
		}
		have[f.ID()] = true
		ran[f.Owner+"/"+strings.TrimSuffix(f.Name, ".sql")] = true
	}
	return nil
}

// catalog lists the names in the database a migration can make: relations, functions, triggers, constraints and
// types, as kind:name.
func catalog(ctx context.Context, tx pgx.Tx) (map[string]bool, error) {
	rows, err := tx.Query(ctx, `SELECT 'relation:'||relname FROM pg_class WHERE relnamespace='public'::regnamespace
UNION SELECT 'function:'||proname FROM pg_proc WHERE pronamespace='public'::regnamespace
UNION SELECT 'trigger:'||tgname FROM pg_trigger WHERE NOT tgisinternal
UNION SELECT 'constraint:'||conname FROM pg_constraint WHERE connamespace='public'::regnamespace
UNION SELECT 'type:'||typname FROM pg_type WHERE typnamespace='public'::regnamespace AND typrelid=0 AND typelem=0`)
	if err != nil {
		return nil, err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, n := range names {
		out[n] = true
	}
	return out, nil
}

// back takes back one migration with the way down that was stored when it ran.
func back(ctx context.Context, tx pgx.Tx, a applied) error {
	if _, err := tx.Exec(ctx, a.down); err != nil {
		return fmt.Errorf("taking back %s/%04d: %w", a.owner, a.number, err)
	}
	_, err := tx.Exec(ctx, "DELETE FROM schema_history WHERE seq=$1", a.seq)
	return err
}

// Applied lists the migrations applied to the database, in the order they ran, as core/0012 or slack/0001.
func Applied(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}) ([]string, error) {
	done, err := history(ctx, q)
	if err != nil {
		return nil, err
	}
	all, err := owners()
	if err != nil {
		return nil, err
	}
	if _, err := compare(all, done); err != nil {
		return nil, err
	}
	list := make([]string, len(done))
	for i, a := range done {
		list[i] = fmt.Sprintf("%s/%04d", a.owner, a.number)
	}
	return list, nil
}

// Known says whether this kam can bring a database with the given migrations up to date: it has every one of them,
// and of each owner they are the first ones, in order.
func Known(list []string) bool {
	all, err := owners()
	if err != nil || len(list) == 0 {
		return false
	}
	count := map[string]int{}
	for _, o := range all {
		count[o.Name] = len(o.Files)
	}
	next := map[string]int{}
	for _, id := range list {
		i := strings.LastIndex(id, "/")
		if i < 0 {
			return false
		}
		owner := id[:i]
		n, err := strconv.Atoi(id[i+1:])
		have, ok := count[owner]
		if err != nil || !ok || n != next[owner]+1 || n > have {
			return false
		}
		next[owner] = n
	}
	return next[rules.Core] > 0
}

// Rebuild empties the database within tx: everything of kam goes, and the migrations named make its tables again.
// Then load fills them, and the remaining migrations bring them up to date.
func Rebuild(ctx context.Context, tx pgx.Tx, list []string, load func() error) error {
	if !Known(list) {
		return errors.New("this backup comes from a newer " + product.Name + ", or from one before its fresh migrations. Update this " + product.Name + " first")
	}
	all, err := owners()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, dropAll); err != nil {
		return fmt.Errorf("remove the current data: %w", err)
	}
	if err := prepare(ctx, tx); err != nil {
		return err
	}
	if err := apply(ctx, tx, all, nil, slices.Clone(list)); err != nil {
		return err
	}
	if err := load(); err != nil {
		return err
	}
	done, err := history(ctx, tx)
	if err != nil {
		return err
	}
	return apply(ctx, tx, all, done, nil)
}

const dropAll = `DO $$ DECLARE r record; BEGIN
 DROP TABLE IF EXISTS public.schema_history;
 DROP TABLE IF EXISTS public.schema_detached;
 FOR r IN SELECT c.relname FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind='v' LOOP
  EXECUTE format('DROP VIEW IF EXISTS public.%I CASCADE', r.relname);
 END LOOP;
 FOR r IN SELECT c.relname FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind='m' LOOP
  EXECUTE format('DROP MATERIALIZED VIEW IF EXISTS public.%I CASCADE', r.relname);
 END LOOP;
 FOR r IN SELECT c.relname FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind IN ('r','p') AND NOT c.relispartition LOOP
  EXECUTE format('DROP TABLE IF EXISTS public.%I CASCADE', r.relname);
 END LOOP;
 FOR r IN SELECT c.relname FROM pg_class c WHERE c.relnamespace='public'::regnamespace AND c.relkind='S' LOOP
  EXECUTE format('DROP SEQUENCE IF EXISTS public.%I CASCADE', r.relname);
 END LOOP;
 FOR r IN SELECT p.oid::regprocedure AS sig FROM pg_proc p WHERE p.pronamespace='public'::regnamespace
  AND NOT EXISTS(SELECT 1 FROM pg_depend d WHERE d.classid='pg_proc'::regclass AND d.objid=p.oid AND d.deptype='e') LOOP
  EXECUTE format('DROP ROUTINE IF EXISTS %s CASCADE', r.sig);
 END LOOP;
 FOR r IN SELECT t.typname, t.typtype FROM pg_type t WHERE t.typnamespace='public'::regnamespace AND t.typtype IN ('e','d')
  AND NOT EXISTS(SELECT 1 FROM pg_depend d WHERE d.classid='pg_type'::regclass AND d.objid=t.oid AND d.deptype='e') LOOP
  IF r.typtype='d' THEN EXECUTE format('DROP DOMAIN IF EXISTS public.%I CASCADE', r.typname);
  ELSE EXECUTE format('DROP TYPE IF EXISTS public.%I CASCADE', r.typname); END IF;
 END LOOP;
END $$`
