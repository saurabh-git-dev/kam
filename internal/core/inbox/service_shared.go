package inbox

import (
	"context"

	"kam/internal/core/inbox/queries"
)

// PageSize is how many entries one page of an inbox holds at most.
const PageSize = 100

// ListInbox reads one page of a person's inbox, as the inbox shows it. It never marks an entry read.
func ListInbox(ctx context.Context, db queries.DBTX, arg ListParams) ([]Entry, error) {
	return queries.New(db).ListInbox(ctx, arg)
}
