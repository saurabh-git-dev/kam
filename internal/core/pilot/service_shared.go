package pilot

// What other parts of kam may read and change in pilot. Each runs on db: the database, or the transaction
// of the caller's change.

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

// instance_settings always has its one row, so there is an answer before anything is saved.
func AISettings(ctx context.Context, db queries.DBTX) (AISettingsRow, error) {
	return queries.New(db).AISettings(ctx)
}

// Whoever has not been told about a change does not hear about its undo either. Reassigning back is never announced.
// The chat provider drops the posts to threads the same way (CancelUndoneThreadPosts).
func CancelUndoneMessages(ctx context.Context, db queries.DBTX, arg CancelUndoneMessagesParams) error {
	return queries.New(db).CancelUndoneMessages(ctx, arg)
}

// Only projects the person can read can be in the scope, and only an item in one of them can be its subject.
func CreateAIChat(ctx context.Context, db queries.DBTX, arg CreateAIChatParams) (uuid.UUID, error) {
	return queries.New(db).CreateAIChat(ctx, arg)
}

func DeleteAIChat(ctx context.Context, db queries.DBTX, arg DeleteAIChatParams) (int64, error) {
	return queries.New(db).DeleteAIChat(ctx, arg)
}

// DeleteOwnComment deletes a comment of the person, while they may edit the item. Anything else is left alone.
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

// The first question becomes the title until the person renames the chat.
func TouchAIChat(ctx context.Context, db queries.DBTX, arg TouchAIChatParams) error {
	return queries.New(db).TouchAIChat(ctx, arg)
}
