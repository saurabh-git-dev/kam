package database

import (
	"context"
	"testing"

	"kam/internal/core/app"
	"kam/internal/core/notifications"
	"kam/internal/database/migration"
	"kam/internal/integrations/all"
	"kam/test/testdb"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newDatabase gives the test a database of its own as a new kam has it after its first start: every migration ran, and
// the notification channels are written from the registry, as no migration makes their rows.
func newDatabase(t *testing.T) *pgxpool.Pool {
	t.Helper()
	address := testdb.Migrated(t, func(ctx context.Context, db *pgxpool.Pool) error { return migration.Run(ctx, db, false) })
	db := openDatabase(t, address)
	if err := all.Register(); err != nil {
		t.Fatal(err)
	}
	if err := notifications.NewService(&app.App{DB: db}).SyncChannels(t.Context()); err != nil {
		t.Fatal(err)
	}
	return db
}

// openDatabase connects to a database of the test until the test ends.
func openDatabase(t *testing.T, address string) *pgxpool.Pool {
	t.Helper()
	db, err := pgxpool.New(t.Context(), address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db
}
