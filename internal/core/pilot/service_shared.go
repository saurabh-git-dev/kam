package pilot

import (
	"context"

	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
)

type (
	AIProjectsRow = queries.AIProjectsRow
	AISettingsRow = queries.AISettingsRow
)

func AIProjects(ctx context.Context, db queries.DBTX, actor uuid.UUID) ([]AIProjectsRow, error) {
	return queries.New(db).AIProjects(ctx, actor)
}

func AISettings(ctx context.Context, db queries.DBTX) (AISettingsRow, error) {
	return queries.New(db).AISettings(ctx)
}

// DiscardOldChats deletes up to a batch of web chats nobody used for 90 days, and of archived chats and sessions in
// other places that nobody used for the days in Pilot's settings. A sub session goes with its parent.
func DiscardOldChats(ctx context.Context, db queries.DBTX) (int64, error) {
	q := queries.New(db)
	old, err := q.DiscardOldChats(ctx, WebChats)
	if err != nil {
		return old, err
	}
	archived, err := q.DiscardArchivedChats(ctx, WebChats)
	return old + archived, err
}
