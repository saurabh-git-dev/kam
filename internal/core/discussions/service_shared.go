package discussions

import (
	"context"

	"kam/internal/core/discussions/queries"

	"github.com/google/uuid"
)

// CancelUndone drops the waiting posts of undone changes, and the posts of the changes that undid them into the
// conversations that were not told of the first.
func CancelUndone(ctx context.Context, db queries.DBTX, undone, reverted []int64) error {
	return queries.New(db).DeleteUndonePosts(ctx, queries.DeleteUndonePostsParams{Undone: undone, Reverted: reverted})
}

// RemovePerson keeps the name of a person whose account is deleted on the provider accounts that were theirs, so the
// messages they wrote still say who wrote them.
func RemovePerson(ctx context.Context, db queries.DBTX, person uuid.UUID) error {
	return queries.New(db).UnsetAccountsOfPerson(ctx, person)
}
