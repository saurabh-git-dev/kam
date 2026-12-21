package projects

import (
	"context"

	"kam/internal/core/projects/queries"
)

// Only what is still on its way needs the record; a month covers the longest bundle.
func ForgetSeenChanges(ctx context.Context, db queries.DBTX) error {
	return queries.New(db).ForgetSeenChanges(ctx)
}
