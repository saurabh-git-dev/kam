//go:build e2e

package harness

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"kam/internal/database/migration"

	"github.com/jackc/pgx/v5/pgxpool"
)

// databaseURL is the Postgres that scripts/e2e.sh starts. Its own database is only used to make the others.
const databaseURL = "KAM_E2E_DATABASE_URL"

const template = "e2e_template"

// newDatabase makes a database for one suite from the migrated template, and drops it when the suite ends. Every
// suite has its own, so suites never see each other's data, even when they run at the same time.
func newDatabase(t *testing.T) string {
	t.Helper()
	admin := os.Getenv(databaseURL)
	if admin == "" {
		t.Skipf("%s is not set: run task e2e, or scripts/e2e.sh", databaseURL)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, admin)
	if err != nil {
		t.Fatalf("connect to the e2e Postgres: %v", err)
	}
	defer pool.Close()
	conn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("connect to the e2e Postgres: %v", err)
	}
	defer conn.Release()
	// One package at a time makes the template and copies it: Postgres refuses a copy while anyone is connected to it.
	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock(15409, 2)"); err != nil {
		t.Fatal(err)
	}
	defer conn.Exec(context.Background(), "SELECT pg_advisory_unlock(15409, 2)")
	var exists bool
	if err := conn.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = $1)", template).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if !exists {
		if _, err := conn.Exec(ctx, "CREATE DATABASE "+template); err != nil {
			t.Fatalf("make the template database: %v", err)
		}
	}
	// Migrating an up-to-date template changes nothing, and one made by an older checkout catches up.
	if err := migrate(ctx, withDatabase(t, admin, template)); err != nil {
		t.Fatalf("migrate the template database: %v", err)
	}
	suffix := make([]byte, 4)
	_, _ = rand.Read(suffix)
	name := "e2e_" + strings.ToLower(strings.NewReplacer("/", "_", "-", "_", " ", "_").Replace(t.Name())) + "_" + hex.EncodeToString(suffix)
	if len(name) > 63 {
		name = name[len(name)-63:]
	}
	if _, err := conn.Exec(ctx, fmt.Sprintf("CREATE DATABASE %q TEMPLATE %s", name, template)); err != nil {
		t.Fatalf("copy the template database: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		pool, err := pgxpool.New(ctx, admin)
		if err != nil {
			return
		}
		defer pool.Close()
		_, _ = pool.Exec(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %q WITH (FORCE)", name))
	})
	return withDatabase(t, admin, name)
}

func migrate(ctx context.Context, address string) error {
	pool, err := pgxpool.New(ctx, address)
	if err != nil {
		return err
	}
	defer pool.Close()
	return migration.Run(ctx, pool, false)
}

func withDatabase(t *testing.T, address, name string) string {
	u, err := url.Parse(address)
	if err != nil {
		t.Fatalf("%s is not a URL: %v", databaseURL, err)
	}
	u.Path = "/" + name
	return u.String()
}
