package projects

import (
	"context"

	"kam/internal/core/projects/queries"
)

// AnyProject says whether this kam has a project yet. It says nothing about which.
func AnyProject(ctx context.Context, db queries.DBTX) (bool, error) {
	return queries.New(db).AnyProject(ctx)
}

// Only what is still on its way needs the record; a month covers the longest bundle.
func DeleteOldSeenChanges(ctx context.Context, db queries.DBTX) error {
	return queries.New(db).DeleteOldSeenChanges(ctx)
}
