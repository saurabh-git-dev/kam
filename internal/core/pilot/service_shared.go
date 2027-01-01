package pilot

import (
	"context"

	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
)

type (
	CopyProjectSettingsParams = queries.CopyProjectSettingsParams
	ProjectSettingsRow        = queries.ProjectSettingsRow
	SettingsRow               = queries.SettingsRow
)

func ProjectSettings(ctx context.Context, db queries.DBTX, actor uuid.UUID) ([]ProjectSettingsRow, error) {
	return queries.New(db).ProjectSettings(ctx, actor)
}

// CopyProjectSettings gives a new project what Pilot may read and change in another one.
func CopyProjectSettings(ctx context.Context, tx queries.DBTX, arg CopyProjectSettingsParams) error {
	return queries.New(tx).CopyProjectSettings(ctx, arg)
}

func Settings(ctx context.Context, db queries.DBTX) (SettingsRow, error) {
	return queries.New(db).Settings(ctx)
}

// DiscardOldSessions deletes up to a batch of web chats nobody used for 90 days, and of archived chats and sessions in
// other places that nobody used for the days in Pilot's settings. A sub session goes with its parent.
func DiscardOldSessions(ctx context.Context, db queries.DBTX) (int64, error) {
	q := queries.New(db)
	old, err := q.DiscardOldSessions(ctx, WebChats)
	if err != nil {
		return old, err
	}
	archived, err := q.DiscardArchivedSessions(ctx, WebChats)
	return old + archived, err
}
