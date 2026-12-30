package slack

import (
	"context"

	"kam/internal/contracts/points/notification"
	"kam/internal/contracts/provider"

	"github.com/jackc/pgx/v5"
)

// notificationCore is what core keeps of whom Slack can message: each linked account that takes messages. Every write of an
// account link tells it, in the same transaction.
func notificationCore(p *provider.Plug) notification.Core {
	return provider.CoreOf[notification.Core](p)
}

// inTx runs work in a transaction of its own.
func inTx(ctx context.Context, p *provider.Plug, work func(pgx.Tx) error) error {
	tx, err := p.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	if err := work(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
