package github

import (
	"context"
	"errors"

	"kam/internal/integrations/github/queries"

	"github.com/jackc/pgx/v5"
)

// inTx runs work in a transaction of its own, so that what GitHub keeps and what it tells core change together.
func (h Service) inTx(ctx context.Context, work func(tx pgx.Tx, q *queries.Queries) error) error {
	tx, err := h.plug.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	if err := work(tx, h.store.WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// syncSite tells core, in tx, where the registered app's site is and which installation kam reaches it through.
func (h Service) syncSite(ctx context.Context, tx pgx.Tx, q *queries.Queries) error {
	app, err := q.GetRegisteredGitHubApp(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var installation int64
	if app.ActiveInstallationID != nil {
		installation = *app.ActiveInstallationID
	}
	return h.core.SetSite(ctx, tx, installation, app.Address)
}
