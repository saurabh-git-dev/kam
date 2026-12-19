package projects

// What other parts of kam may read and change in projects. Each runs on db: the database, or the transaction
// of the caller's change.

import (
	"context"

	"kam/internal/core/projects/queries"
)

// Only what is still on its way needs the record; a month covers the longest bundle.
func ForgetSeenChanges(ctx context.Context, db queries.DBTX) error {
	return queries.New(db).ForgetSeenChanges(ctx)
}
