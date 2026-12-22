package webhooks

import (
	"context"

	"kam/internal/core/webhooks/queries"
)

// Queue has each webhook that takes the event of a change, and whose owner may open its item, deliver it.
func Queue(ctx context.Context, db queries.DBTX, activity int64, event string) error {
	return queries.New(db).QueueWebhooks(ctx, queries.QueueWebhooksParams{ActivityID: activity, Event: event})
}
