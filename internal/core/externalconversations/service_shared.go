package externalconversations

import (
	"context"

	"kam/internal/core/externalconversations/queries"
)

// CancelUndone drops the waiting posts of undone changes, and the posts of the changes that undid them into the
// conversations that were not told of the first.
func CancelUndone(ctx context.Context, db queries.DBTX, undone, reverted []int64) error {
	return queries.New(db).CancelUndonePosts(ctx, queries.CancelUndonePostsParams{Undone: undone, Reverted: reverted})
}
