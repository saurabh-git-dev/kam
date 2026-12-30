package database

import (
	"context"

	"kam/internal/core/app"
	"kam/internal/core/notifications"
	"kam/internal/database/migration"
	"kam/internal/integrations/all"

	"github.com/jackc/pgx/v5/pgxpool"
)

// upToDate runs the migrations and writes the notification channels from the registry, as the start of a new kam
// does: no migration makes their rows.
func upToDate(ctx context.Context, db *pgxpool.Pool) error {
	if err := migration.Run(ctx, db, false); err != nil {
		return err
	}
	if err := all.Register(); err != nil {
		return err
	}
	return notifications.NewService(&app.App{DB: db}).SyncChannels(ctx)
}
