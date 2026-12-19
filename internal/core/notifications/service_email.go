package notifications

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"kam/internal/core/notifications/queries"
	"kam/internal/platform/email"
	"kam/internal/platform/product"
)

func (s Service) SendEmailDelivery(ctx context.Context) (bool, error) {
	batch, err := s.Queries.LeaseEmailDelivery(ctx)
	if err != nil || len(batch) == 0 {
		return false, err
	}
	n := batch[0]
	scope := queries.EmailDestinationParams{PersonID: n.PersonID}
	for _, row := range batch {
		scope.Ids = append(scope.Ids, row.ActivityID)
	}
	digest, err := s.Queries.EmailDestination(ctx, scope)
	if err == nil {
		summary := "You have a new work item notification."
		if digest.Updates > 1 {
			summary = fmt.Sprintf("%d updates on %d work items.", digest.Updates, digest.Items)
			if digest.Items == 1 {
				summary = fmt.Sprintf("%d updates on one work item.", digest.Updates)
			}
		}
		// Private item details stay behind the signed-in inbox, also when a message is forwarded.
		err = s.SendEmail(ctx, email.Message{To: digest.Email, Subject: "New activity in " + product.Name, Text: summary + "\n\nOpen your " + product.Name + " inbox:\n" + s.Origin + "/inbox"})
	} else if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	if err != nil && n.Attempts < 5 {
		return true, err
	}
	return true, errors.Join(err, s.Queries.FinishEmailDelivery(ctx, queries.FinishEmailDeliveryParams(scope)))
}
