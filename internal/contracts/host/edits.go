package host

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Edits changes work items as the person may, and undoes the person's own changes. A tx is the provider's.
type Edits interface {
	// MarkChange marks the changes made in tx as made in the provider's service, as their activity shows.
	MarkChange(ctx context.Context, tx pgx.Tx) error
	AddItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, item NewItem) (uuid.UUID, int64, error)
	EditItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, edit ItemEdit) error
	// BulkEdit changes the priority, the assignee and the due date of an item, as the board does for many, and counts
	// what changed. An empty priority keeps it.
	BulkEdit(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, priority string, setAssignee bool, assignee pgtype.UUID, due *string) (int32, error)
	PlanItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, module, cycle pgtype.UUID) error
	// AddLabel adds a label to an item. It is pgx.ErrNoRows when the label is not of the project.
	AddLabel(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, label uuid.UUID) error
	RemoveLabel(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, label uuid.UUID) error
	SetAssignee(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, assignee uuid.UUID, assigned bool) error
	// MoveItem gives an item a status and counts what moved. It is a *BlockedWork when open work blocks it, and
	// anyway completes it where the project only warns.
	MoveItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, state uuid.UUID, anyway bool) (int32, error)
	Comment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, body string) (int64, error)
	// React puts the person's reaction on a comment, or takes it off, as made in the service, and says whether that
	// changed anything. It is pgx.ErrNoRows when the person may not read the comment's item, and false for an emoji
	// that kam does not keep.
	React(ctx context.Context, tx pgx.Tx, person uuid.UUID, comment int64, emoji string, added bool) (bool, error)

	// OwnChanges are the person's own comments and changes of an item's fields: those of ids, or without ids what tx
	// just recorded. Each says whether the item still has the value it set.
	OwnChanges(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, ids []int64) ([]OwnChange, error)
	// OwnComment is the text of a comment of the person, as kam keeps it, while they may write comments on the item.
	// Anyone else's, or one that was deleted, is pgx.ErrNoRows.
	OwnComment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, comment int64) (string, error)
	// EditOwnComment gives such a comment a new text, as its next version.
	EditOwnComment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, comment int64, body string) error
	// DeleteOwnComment deletes a comment of the person, while they may edit the item.
	DeleteOwnComment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, comment int64) error
	// DeleteUntouched deletes an item that the person created, while nothing else has happened to it, and counts what
	// it deleted.
	DeleteUntouched(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, number int64) (int64, error)
	// CancelUndone drops the notifications of undone changes, and of the changes that undid them for whoever was not
	// told of the first. Reassigning back is never announced. The same goes for the posts waiting for linked
	// conversations (ExternalConversations).
	CancelUndone(ctx context.Context, tx pgx.Tx, undone, reverted []int64) error
}
