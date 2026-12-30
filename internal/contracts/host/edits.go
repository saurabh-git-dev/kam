package host

import (
	"context"
	"errors"
	"time"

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
	// MoveItem gives an item a status and counts what moved. It is a *BlockedWork when open work blocks it, and
	// anyway completes it where the project only warns.
	MoveItem(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item, state uuid.UUID, anyway bool) (int32, error)
	Comment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, body string) (int64, error)
	// React puts the person's reaction on a comment, or takes it off, as made in the service, and says whether that
	// changed anything. It is pgx.ErrNoRows when the person may not read the comment's item, and false for an emoji
	// that kam does not keep.
	React(ctx context.Context, tx pgx.Tx, person uuid.UUID, comment int64, emoji string, added bool) (bool, error)

	// OwnChanges are the person's own comments and changes of an item's fields that tx just recorded.
	OwnChanges(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID) ([]OwnChange, error)
	// OwnComment is the text of a comment of the person, as kam keeps it, while they may write comments on the item.
	// Anyone else's, or one that was deleted, is pgx.ErrNoRows.
	OwnComment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, comment int64) (string, error)
	// EditOwnComment gives such a comment a new text, as its next version.
	EditOwnComment(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, comment int64, body string) error
	// DeleteUntouched deletes an item that the person created, while nothing else has happened to it, and counts what
	// it deleted.
	DeleteUntouched(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, number int64) (int64, error)
	// Undo reverts the person's own changes of an item, the entries of its log that one command recorded, and drops
	// what waited to be told of them and of their reverts. Changes made before madeAfter, when it is set, are
	// ErrUndoTooLate. It answers the changes as they were made, or a refusal below, a *BlockedWork when open work keeps
	// the status from going back, pgx.ErrNoRows when the person may not change the item, or an error that
	// Items.WrongDates recognizes.
	Undo(ctx context.Context, tx pgx.Tx, person uuid.UUID, key string, item uuid.UUID, activity []int64, madeAfter time.Time) ([]OwnChange, error)
}

// The refusals of Edits.Undo. Nothing is changed when one comes back.
var (
	ErrUndoneAlready = errors.New("the change was already undone")
	ErrNotTheirs     = errors.New("the change was made by someone else")
	ErrNotUndoable   = errors.New("this kind of change is not undone")
	ErrUndoTooLate   = errors.New("the change is too old to undo")
	ErrChangedSince  = errors.New("the item has changed since the change")
	ErrStatusGone    = errors.New("the earlier status is no longer in the project")
)
