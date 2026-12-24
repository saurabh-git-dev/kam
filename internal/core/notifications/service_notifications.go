package notifications

import (
	"context"

	"kam/internal/core/inbox"
	"kam/internal/core/notifications/queries"

	"github.com/google/uuid"
)

func (s Service) ClaimAlerts(ctx context.Context, person uuid.UUID, push bool) ([]inbox.Entry, error) {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	q := s.Queries.WithTx(tx)
	ids, err := q.ClaimWebNotifications(ctx, person)
	if err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := s.Inbox.List(ctx, tx, inbox.ListParams{Actor: person, WebOnly: true, Ids: ids})
	if err != nil {
		return nil, err
	}
	batch := queries.FinishWebNotificationsParams{PersonID: person, Ids: ids}
	if push {
		err = q.LeasePush(ctx, queries.LeasePushParams(batch))
	} else {
		err = q.FinishWebNotifications(ctx, batch)
	}
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return rows, nil
}
