package pilot

import (
	"context"

	"kam/internal/core/items"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
)

type (
	AIProjectsRow              = queries.AIProjectsRow
	AISettingsRow              = queries.AISettingsRow
	CancelUndoneMessagesParams = queries.CancelUndoneMessagesParams
	DeleteOwnCommentParams     = queries.MayDeleteOwnCommentParams
)

func AIProjects(ctx context.Context, db queries.DBTX, actor uuid.UUID) ([]AIProjectsRow, error) {
	return queries.New(db).AIProjects(ctx, actor)
}

func AISettings(ctx context.Context, db queries.DBTX) (AISettingsRow, error) {
	return queries.New(db).AISettings(ctx)
}

func CancelUndoneMessages(ctx context.Context, db queries.DBTX, arg CancelUndoneMessagesParams) error {
	return queries.New(db).CancelUndoneMessages(ctx, arg)
}

func DeleteOwnComment(ctx context.Context, db queries.DBTX, arg DeleteOwnCommentParams) (int64, error) {
	if own, err := queries.New(db).MayDeleteOwnComment(ctx, arg); err != nil || !own {
		return 0, err
	}
	return items.DeleteComment(ctx, db, arg.ID, arg.Actor)
}

// DiscardOldChats deletes up to a batch of chats nobody used for 90 days, and of archived chats with a category that
// nobody opened for the days in Pilot's settings.
func DiscardOldChats(ctx context.Context, db queries.DBTX) (int64, error) {
	q := queries.New(db)
	old, err := q.DiscardOldChats(ctx)
	if err != nil {
		return old, err
	}
	archived, err := q.DiscardArchivedChats(ctx)
	return old + archived, err
}

func DiscardUnclearMessages(ctx context.Context, db queries.DBTX) error {
	return queries.New(db).DiscardUnclearMessages(ctx)
}
