package pilot

import (
	"context"

	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
)

type (
	ProjectSettingsRow = queries.ProjectSettingsRow
	SettingsRow        = queries.SettingsRow
)

func ProjectSettings(ctx context.Context, db queries.DBTX, actor uuid.UUID) ([]ProjectSettingsRow, error) {
	return queries.New(db).ProjectSettings(ctx, actor)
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
