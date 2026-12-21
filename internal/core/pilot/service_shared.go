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
	CreateAIChatParams         = queries.CreateAIChatParams
	DeleteAIChatParams         = queries.DeleteAIChatParams
	DeleteOwnCommentParams     = queries.MayDeleteOwnCommentParams
	TouchAIChatParams          = queries.TouchAIChatParams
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

func CreateAIChat(ctx context.Context, db queries.DBTX, arg CreateAIChatParams) (uuid.UUID, error) {
	return queries.New(db).CreateAIChat(ctx, arg)
}

func DeleteAIChat(ctx context.Context, db queries.DBTX, arg DeleteAIChatParams) (int64, error) {
	return queries.New(db).DeleteAIChat(ctx, arg)
}

func DeleteOwnComment(ctx context.Context, db queries.DBTX, arg DeleteOwnCommentParams) (int64, error) {
	if own, err := queries.New(db).MayDeleteOwnComment(ctx, arg); err != nil || !own {
		return 0, err
	}
	return items.DeleteComment(ctx, db, arg.ID, arg.Actor)
}

func DiscardOldChats(ctx context.Context, db queries.DBTX) (int64, error) {
	return queries.New(db).DiscardOldChats(ctx)
}

func DiscardUnclearMessages(ctx context.Context, db queries.DBTX) error {
	return queries.New(db).DiscardUnclearMessages(ctx)
}

func TouchAIChat(ctx context.Context, db queries.DBTX, arg TouchAIChatParams) error {
	return queries.New(db).TouchAIChat(ctx, arg)
}
