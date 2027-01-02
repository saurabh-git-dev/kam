// Package testdb gives a test a Postgres database of its own, which goes away when the test ends. It makes them in the
// Postgres that KAM_TEST_DATABASE_URL names, which scripts/test-db.sh and scripts/e2e.sh start. Several checkouts use
// that Postgres at the same time.
package testdb

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"kam/internal/database/migrations"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// urlVariable names the Postgres. Its own database is only used to make the others.
const urlVariable = "KAM_TEST_DATABASE_URL"

// runVariable names the run of a script, as <Unix time>_<process>. The databases of a run carry it in their names, so
// the script removes those that an interrupted test left. scripts/test-postgres.sh reads these names.
const runVariable = "KAM_TEST_RUN"

// The advisory lock on templates: shared to copy one, exclusive to make or remove one, because Postgres refuses a copy
// while anyone is connected to the template. scripts/test-postgres.sh takes the same one.
const templateLock = "15409, 2"

// Empty makes an empty database, for a test that runs migrations itself, and returns its address.
func Empty(t *testing.T) string {
	t.Helper()
	conn := connect(t)
	return create(t, conn, "template1")
}

// Migrated makes a database that every migration ran on, and returns its address. It is a copy of a template, which
// migrate makes once for each set of migrations: a checkout with other migrations has a template of its own.
func Migrated(t *testing.T, migrate func(context.Context, *pgxpool.Pool) error) string {
	t.Helper()
	ctx, conn := t.Context(), connect(t)
	name, err := templateName()
	if err != nil {
		t.Fatal(err)
	}
	// It may be removed between making and locking it again, so look again.
	for range 5 {
		if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock_shared("+templateLock+")"); err != nil {
			t.Fatal(err)
		}
		var hoursUnused *float64
		err := conn.QueryRow(ctx, `SELECT (extract(epoch FROM now()) - shobj_description(oid, 'pg_database')::bigint) / 3600
			FROM pg_database WHERE datname = $1`, name).Scan(&hoursUnused)
		if err == nil {
			if hoursUnused == nil || *hoursUnused > 1 {
				// Two tests that say so at once refuse each other, and one is enough.
				_ = setUsed(ctx, conn, name)
			}
			address := create(t, conn, name)
			unlock(t, conn, "pg_advisory_unlock_shared")
			return address
		}
		if err != pgx.ErrNoRows {
			t.Fatal(err)
		}
		unlock(t, conn, "pg_advisory_unlock_shared")
		if err := createTemplate(ctx, conn, name, migrate); err != nil {
			t.Fatalf("make the template database: %v", err)
		}
	}
	t.Fatalf("the template database %s goes away again and again", name)
	return ""
}

// templateName is the same for the same migrations.
var templateName = sync.OnceValues(func() (string, error) {
	hash := sha256.New()
	err := fs.WalkDir(migrations.Files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".sql") && !strings.HasSuffix(path, ".json") {
			return err
		}
		body, err := fs.ReadFile(migrations.Files, path)
		if err != nil {
			return err
		}
		fmt.Fprintf(hash, "%s %x\n", path, sha256.Sum256(body))
		return nil
	})
	return "template_" + hex.EncodeToString(hash.Sum(nil))[:16], err
})

// createTemplate makes the template under another name first, so that one with the name is always complete.
func createTemplate(ctx context.Context, conn *pgx.Conn, name string, migrate func(context.Context, *pgxpool.Pool) error) error {
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock("+templateLock+")"); err != nil {
		return err
	}
	defer conn.Exec(context.WithoutCancel(ctx), "SELECT pg_advisory_unlock("+templateLock+")")
	var exists bool
	if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT FROM pg_database WHERE datname = $1)", name).Scan(&exists); err != nil || exists {
		return err
	}
	unfinished := name + "_unfinished"
	if _, err := conn.Exec(ctx, "DROP DATABASE IF EXISTS "+quote(unfinished)+" WITH (FORCE)"); err != nil {
		return err
	}
	if _, err := conn.Exec(ctx, "CREATE DATABASE "+quote(unfinished)); err != nil {
		return err
	}
	pool, err := pgxpool.New(ctx, withDatabase(conn, unfinished))
	if err != nil {
		return err
	}
	err = migrate(ctx, pool)
	pool.Close()
	if err != nil {
		return err
	}
	if err := setUsed(ctx, conn, unfinished); err != nil {
		return err
	}
	_, err = conn.Exec(ctx, "ALTER DATABASE "+quote(unfinished)+" RENAME TO "+quote(name))
	return err
}

// setUsed notes that the template is used now. One that no run used for a day is removed.
func setUsed(ctx context.Context, conn *pgx.Conn, name string) error {
	_, err := conn.Exec(ctx, fmt.Sprintf("COMMENT ON DATABASE %s IS '%d'", quote(name), time.Now().Unix()))
	return err
}

func unlock(t *testing.T, conn *pgx.Conn, function string) {
	t.Helper()
	if _, err := conn.Exec(t.Context(), "SELECT "+function+"("+templateLock+")"); err != nil {
		t.Fatal(err)
	}
}

// connect opens the Postgres of the tests, and skips the test when there is none.
func connect(t *testing.T) *pgx.Conn {
	t.Helper()
	address := os.Getenv(urlVariable)
	if address == "" {
		t.Skipf("%s is not set: run scripts/check.sh, scripts/test-db.sh or scripts/e2e.sh", urlVariable)
	}
	conn, err := pgx.Connect(t.Context(), address)
	if err != nil {
		t.Fatalf("connect to the Postgres of the tests: %v", err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })
	return conn
}

var notInName = regexp.MustCompile(`[^a-z0-9]+`)

// create copies the template to a new database and drops that when the test ends.
func create(t *testing.T, conn *pgx.Conn, template string) string {
	t.Helper()
	run := os.Getenv(runVariable)
	if run == "" {
		run = fmt.Sprintf("%d_%d", time.Now().Unix(), os.Getpid())
	}
	random := make([]byte, 4)
	_, _ = rand.Read(random)
	name := fmt.Sprintf("run_%s_%x_%s", run, random, notInName.ReplaceAllString(strings.ToLower(t.Name()), "_"))
	name = name[:min(len(name), 63)]
	if _, err := conn.Exec(t.Context(), fmt.Sprintf("CREATE DATABASE %s TEMPLATE %s", quote(name), quote(template))); err != nil {
		t.Fatalf("make a database for the test: %v", err)
	}
	address := withDatabase(conn, name)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := conn.Exec(ctx, "DROP DATABASE IF EXISTS "+quote(name)+" WITH (FORCE)"); err != nil {
			t.Errorf("drop the database of the test: %v", err)
		}
	})
	return address
}

func quote(name string) string { return pgx.Identifier{name}.Sanitize() }

func withDatabase(conn *pgx.Conn, name string) string {
	address, err := url.Parse(conn.Config().ConnString())
	if err != nil {
		panic(err) // pgx read the same address a moment ago.
	}
	address.Path = "/" + name
	return address.String()
}
