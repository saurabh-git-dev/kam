// Package webhooks is the outgoing webhooks: the addresses kam calls when work changes, their secrets, deliveries
// and tests. Its routes are in routes.go, their handlers in handlers_webhooks.go, its rules in service*.go and its
// SQL in webhooks.sql.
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

// ForgetDeliveries removes the record of deliveries old enough to be of no more use.
func (s Service) ForgetDeliveries(ctx context.Context) error {
	return s.Queries.ForgetWebhookDeliveries(ctx)
}
