//go:build e2e

package harness

import (
	"context"
	"testing"

	"kam/internal/database/migration"
	"kam/test/testdb"

	"github.com/jackc/pgx/v5/pgxpool"
)

// newDatabase makes a migrated database for one suite and drops it when the suite ends. Every suite has its own, so
// suites never see each other's data, even when they run at the same time.
func newDatabase(t *testing.T) string {
	t.Helper()
	return testdb.Migrated(t, func(ctx context.Context, db *pgxpool.Pool) error { return migration.Run(ctx, db, false) })
}
