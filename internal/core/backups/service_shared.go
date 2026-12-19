package backups

// What other parts of kam may read and change in backups. Each runs on db: the database, or the transaction
// of the caller's change.

import (
	"context"

	"kam/internal/core/backups/queries"
)

type (
	FinishBackupRunParams = queries.FinishBackupRunParams
	OverdueBackupsRow     = queries.OverdueBackupsRow
)

// Takes the run when it was asked for or is due. A run that started hours ago and never finished was lost with its process.
func ClaimBackupRun(ctx context.Context, db queries.DBTX, kind string) (int64, error) {
	return queries.New(db).ClaimBackupRun(ctx, kind)
}

func FinishBackupRun(ctx context.Context, db queries.DBTX, arg FinishBackupRunParams) error {
	return queries.New(db).FinishBackupRun(ctx, arg)
}

// Backups that are on but have not gone well for a day past their schedule, for example because kam was off.
func OverdueBackups(ctx context.Context, db queries.DBTX) ([]OverdueBackupsRow, error) {
	return queries.New(db).OverdueBackups(ctx)
}

// The problem went away by itself.
func SettleAdminNotice(ctx context.Context, db queries.DBTX, kind string) error {
	return queries.New(db).SettleAdminNotice(ctx, kind)
}
