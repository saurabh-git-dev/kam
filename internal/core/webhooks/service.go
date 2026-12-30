// Package webhooks is the outgoing webhooks: the addresses kam calls when work changes, their secrets, deliveries and
// tests.
package webhooks

import (
	"context"

	"kam/internal/core/app"
	"kam/internal/core/webhooks/queries"
)

type Service struct {
	*app.App
	Queries *queries.Queries
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB)}
}

func (s Service) DeleteOldDeliveries(ctx context.Context) error {
	return s.Queries.DeleteOldWebhookDeliveries(ctx)
}
