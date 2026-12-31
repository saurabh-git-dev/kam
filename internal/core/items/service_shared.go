package items

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"kam/internal/core/externalconversations"
	"kam/internal/core/items/queries"
	"kam/internal/core/notifications"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/google/uuid"
)

type (
	AddAttachmentParams          = queries.AddAttachmentParams
	AddItemParams                = queries.AddItemParams
	AddItemRow                   = queries.AddItemRow
	ArchiveItemsParams           = queries.ArchiveItemsParams
	BulkEditItemPropertiesParams = queries.BulkEditItemPropertiesParams
	AttachDraftParams            = queries.AttachDraftParams
	AddCommentParams             = queries.AddCommentParams
	DeleteOwnCommentParams       = queries.MayDeleteOwnCommentParams
	EditCommentParams            = queries.EditCommentParams
	EditItemParams               = queries.EditItemParams
	ItemDetailsParams            = queries.ItemDetailsParams
	ItemDetailsRow               = queries.ItemDetailsRow
	ItemHistoryParams            = queries.ItemHistoryParams
	ItemHistoryRow               = queries.ItemHistoryRow
	ItemReferencesParams         = queries.ItemReferencesParams
	ItemReferencesRow            = queries.ItemReferencesRow
	ListAttachmentsParams        = queries.ListAttachmentsParams
	ListAttachmentsRow           = queries.ListAttachmentsRow
	LinkCommentFilesParams       = queries.LinkCommentFilesParams
	ListItemLinksParams          = queries.ListItemLinksParams
	ListItemLinksRow             = queries.ListItemLinksRow
	ListItemRelationsParams      = queries.ListItemRelationsParams
	ListItemRelationsRow         = queries.ListItemRelationsRow
	AddBlockedActivityParams     = queries.AddBlockedActivityParams
	PlanItemParams               = queries.PlanItemParams
	RemoveAttachmentParams       = queries.RemoveAttachmentParams
	RemoveItemRelationParams     = queries.RemoveItemRelationParams
	SetItemParentParams          = queries.SetItemParentParams
	ThreadCommentsRow            = queries.ThreadCommentsRow
	SearchWorkItemsParams        = queries.SearchWorkItemsParams
	SearchWorkItemsRow           = queries.SearchWorkItemsRow
	ToggleItemAssigneeParams     = queries.ToggleItemAssigneeParams
	ToggleItemLabelParams        = queries.ToggleItemLabelParams
)

func AddAttachment(ctx context.Context, db queries.DBTX, arg AddAttachmentParams) (uuid.UUID, error) {
	return queries.New(db).AddAttachment(ctx, arg)
}

func AttachDraft(ctx context.Context, db queries.DBTX, arg AttachDraftParams) (uuid.UUID, error) {
	return queries.New(db).AttachDraft(ctx, arg)
}

func AddItem(ctx context.Context, db queries.DBTX, arg AddItemParams) (AddItemRow, error) {
	return queries.New(db).AddItem(ctx, arg)
}

func ArchiveItems(ctx context.Context, db queries.DBTX, arg ArchiveItemsParams) (int32, error) {
	return queries.New(db).ArchiveItems(ctx, arg)
}

func BulkEditItemProperties(ctx context.Context, db queries.DBTX, arg BulkEditItemPropertiesParams) (int32, error) {
	return queries.New(db).BulkEditItemProperties(ctx, arg)
}

type CommentItemParams struct {
	Key     string
	Actor   uuid.UUID
	ItemID  uuid.UUID
	Body    string
	ReplyTo *int64
}

func CommentItem(ctx context.Context, db queries.DBTX, arg CommentItemParams) (int64, error) {
	q := queries.New(db)
	may, err := q.MayComment(ctx, queries.MayCommentParams{Key: arg.Key, ItemID: arg.ItemID, Actor: arg.Actor, ReplyTo: arg.ReplyTo})
	if err != nil {
		return 0, err
	}
	if !may {
		return 0, pgx.ErrNoRows
	}
	return AddComment(ctx, db, queries.AddCommentParams{ItemID: arg.ItemID, Author: arg.Actor, Body: arg.Body, ReplyTo: arg.ReplyTo})
}

// AddComment is the one way a comment is written, by a person, Pilot, a bot or an import, as its first version. The
// caller has checked who may.
func AddComment(ctx context.Context, db queries.DBTX, arg AddCommentParams) (int64, error) {
	q := queries.New(db)
	id, err := q.AddComment(ctx, arg)
	if err == nil {
		err = q.SaveTextVersion(ctx, queries.SaveTextVersionParams{ItemID: arg.ItemID, CommentID: &id, EditedBy: arg.Author})
	}
	return id, err
}

// EditComment changes the text of a comment of the item that is not deleted, as its next version. The caller has
// checked who may.
func EditComment(ctx context.Context, db queries.DBTX, item uuid.UUID, arg EditCommentParams, by uuid.UUID) error {
	q := queries.New(db)
	edited, err := q.EditComment(ctx, arg)
	if err == nil && edited > 0 {
		err = q.SaveTextVersion(ctx, queries.SaveTextVersionParams{ItemID: item, CommentID: &arg.ID, EditedBy: by})
	}
	return err
}

func SaveTextVersion(ctx context.Context, db queries.DBTX, item uuid.UUID, comment *int64, by uuid.UUID) error {
	return queries.New(db).SaveTextVersion(ctx, queries.SaveTextVersionParams{ItemID: item, CommentID: comment, EditedBy: by})
}

// DeleteComment marks a comment deleted by the actor. The caller has checked who may.
func DeleteComment(ctx context.Context, db queries.DBTX, id int64, actor uuid.UUID) (int64, error) {
	return queries.New(db).DeleteComment(ctx, queries.DeleteCommentParams{ID: id, Actor: actor})
}

// DeleteOwnComment deletes a comment of the actor, as an undo does, while they may edit the item.
func DeleteOwnComment(ctx context.Context, db queries.DBTX, arg DeleteOwnCommentParams) (int64, error) {
	if own, err := queries.New(db).MayDeleteOwnComment(ctx, arg); err != nil || !own {
		return 0, err
	}
	return DeleteComment(ctx, db, arg.ID, arg.Actor)
}

func EditItem(ctx context.Context, db queries.DBTX, arg EditItemParams) (uuid.UUID, error) {
	q := queries.New(db)
	id, err := q.EditItem(ctx, arg)
	if err == nil && arg.Description != nil {
		err = q.SaveTextVersion(ctx, queries.SaveTextVersionParams{ItemID: arg.ItemID, EditedBy: arg.Actor})
	}
	return id, err
}

func ItemDetails(ctx context.Context, db queries.DBTX, arg ItemDetailsParams) (ItemDetailsRow, error) {
	return queries.New(db).ItemDetails(ctx, arg)
}

func ItemHistory(ctx context.Context, db queries.DBTX, arg ItemHistoryParams) ([]ItemHistoryRow, error) {
	return queries.New(db).ItemHistory(ctx, arg)
}

// CommentPage reads up to `threads` of an item's threads before the one `before` (0 for the newest), each with all
// its comments, oldest first. next is what the following page is before, or 0 at the first thread.
func CommentPage(ctx context.Context, db queries.DBTX, key string, item, actor uuid.UUID, before int64, threads int) (rows []ItemHistoryRow, next int64, err error) {
	q := queries.New(db)
	roots, err := q.CommentThreads(ctx, queries.CommentThreadsParams{ItemID: item, Key: key, Actor: actor, Before: before, Page: int32(threads + 1)})
	if err != nil {
		return nil, 0, err
	}
	return threadRows(ctx, q, key, item, actor, roots, threads)
}

// OldestComments is CommentPage from the start of the discussion on: the threads after the one `after`, or 0 for the
// first. next is what the following page is after, or 0 at the last thread.
func OldestComments(ctx context.Context, db queries.DBTX, key string, item, actor uuid.UUID, after int64, threads int) (rows []ItemHistoryRow, next int64, err error) {
	q := queries.New(db)
	roots, err := q.OldestThreads(ctx, queries.OldestThreadsParams{ItemID: item, Key: key, Actor: actor, After: after, Page: int32(threads + 1)})
	if err != nil {
		return nil, 0, err
	}
	return threadRows(ctx, q, key, item, actor, roots, threads)
}

func threadRows(ctx context.Context, q *queries.Queries, key string, item, actor uuid.UUID, roots []int64, threads int) (rows []ItemHistoryRow, next int64, err error) {
	if len(roots) == 0 {
		return nil, 0, nil
	}
	if len(roots) > threads {
		roots = roots[:threads]
		next = roots[threads-1]
	}
	rows, err = q.ItemHistory(ctx, queries.ItemHistoryParams{Key: key, ItemID: item, Actor: actor, Part: "comments", Roots: roots})
	// The log is in order of time, where a late reply comes after other threads.
	slices.SortStableFunc(rows, func(a, b ItemHistoryRow) int { return cmp.Compare(threadOf(a), threadOf(b)) })
	return rows, next, err
}

func threadOf(row ItemHistoryRow) int64 {
	if row.ReplyTo != nil {
		return *row.ReplyTo
	}
	return row.ID
}

// CommentThread reads the whole thread that the comment `id` of the item is in, oldest first. Deleted comments are in it
// with their text, which the caller leaves out. Without such a comment on the item it is pgx.ErrNoRows.
func CommentThread(ctx context.Context, db queries.DBTX, key string, item, actor uuid.UUID, id int64) ([]ThreadCommentsRow, error) {
	q := queries.New(db)
	root, err := q.CommentThread(ctx, queries.CommentThreadParams{ID: id, ItemID: item, Key: key, Actor: actor})
	if err != nil {
		return nil, err
	}
	return q.ThreadComments(ctx, queries.ThreadCommentsParams{ItemID: item, Key: key, Actor: actor, Roots: []int64{root}})
}

// LiveComment tells whether a row of an item's log is a comment that is not deleted. A deleted comment keeps its row,
// without its text.
func LiveComment(row ItemHistoryRow) bool {
	return row.Field == "comment" && !row.CommentGone
}

// ActivitiesPage reads up to `size` entries of an item's log before the entry `before` (0 for the newest), newest first.
// A comment or the description is only named there, and reactions to comments are in it only with `reactions`. next
// is what the following page is before, or 0 at the start.
func ActivitiesPage(ctx context.Context, db queries.DBTX, key string, item, actor uuid.UUID, before int64, size int, reactions bool) (rows []ItemHistoryRow, next int64, err error) {
	rows, err = queries.New(db).ItemHistory(ctx, queries.ItemHistoryParams{Key: key, ItemID: item, Actor: actor, Part: "activity", Before: before, Page: int32(size + 1), Reactions: reactions})
	if len(rows) > size {
		rows = rows[:size]
		next = rows[size-1].ID
	}
	return rows, next, err
}

func ItemReferences(ctx context.Context, db queries.DBTX, arg ItemReferencesParams) ([]ItemReferencesRow, error) {
	return queries.New(db).ItemReferences(ctx, arg)
}

func ListAttachments(ctx context.Context, db queries.DBTX, arg ListAttachmentsParams) ([]ListAttachmentsRow, error) {
	return queries.New(db).ListAttachments(ctx, arg)
}

func LinkCommentFiles(ctx context.Context, db queries.DBTX, arg LinkCommentFilesParams) (int64, error) {
	q := queries.New(db)
	linked, err := q.LinkCommentFiles(ctx, arg)
	if err == nil && linked > 0 {
		err = q.AddVersionFiles(ctx, arg.CommentID)
	}
	return linked, err
}

func RemoveAttachment(ctx context.Context, db queries.DBTX, arg RemoveAttachmentParams) (uuid.UUID, error) {
	return queries.New(db).RemoveAttachment(ctx, arg)
}

func ListItemLinks(ctx context.Context, db queries.DBTX, arg ListItemLinksParams) ([]ListItemLinksRow, error) {
	return queries.New(db).ListItemLinks(ctx, arg)
}

func ListItemRelations(ctx context.Context, db queries.DBTX, arg ListItemRelationsParams) ([]ListItemRelationsRow, error) {
	return queries.New(db).ListItemRelations(ctx, arg)
}

func AddBlockedActivity(ctx context.Context, db queries.DBTX, arg AddBlockedActivityParams) error {
	return queries.New(db).AddBlockedActivity(ctx, arg)
}

func PlanItem(ctx context.Context, db queries.DBTX, arg PlanItemParams) (uuid.UUID, error) {
	return queries.New(db).PlanItem(ctx, arg)
}

// SearchWorkItems reads in a transaction of its own, which lets titles with a misspelled word match. Given something
// that can't start one, it finds only the closer misspellings.
func SearchWorkItems(ctx context.Context, db queries.DBTX, arg SearchWorkItemsParams) ([]SearchWorkItemsRow, error) {
	starter, ok := db.(interface {
		Begin(context.Context) (pgx.Tx, error)
	})
	if !ok {
		return queries.New(db).SearchWorkItems(ctx, arg)
	}
	tx, err := starter.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	q := queries.New(tx)
	if err := q.LoosenTitleTrigrams(ctx); err != nil {
		return nil, err
	}
	return q.SearchWorkItems(ctx, arg)
}

func ToggleItemAssignee(ctx context.Context, db queries.DBTX, arg ToggleItemAssigneeParams) (uuid.UUID, error) {
	return queries.New(db).ToggleItemAssignee(ctx, arg)
}

func ToggleItemLabel(ctx context.Context, db queries.DBTX, arg ToggleItemLabelParams) (uuid.UUID, error) {
	return queries.New(db).ToggleItemLabel(ctx, arg)
}

func MovedKey(ctx context.Context, db queries.DBTX, person uuid.UUID, project string, number int64) (key string, id uuid.UUID, err error) {
	row, err := queries.New(db).MovedItemKey(ctx, queries.MovedItemKeyParams{Key: project, Number: number, Actor: person})
	return fmt.Sprintf("%s-%d", row.Key, row.Number), row.ID, err
}

type (
	MoveChoicesParams = queries.MoveChoicesParams
	MoveChoicesRow    = queries.MoveChoicesRow
)

func MoveChoices(ctx context.Context, db queries.DBTX, arg MoveChoicesParams) ([]MoveChoicesRow, error) {
	return queries.New(db).MoveChoices(ctx, arg)
}

// CodeChange is what happened to the links of items to one thing of a code host: linked, unlinked or completed. Via is
// mention when the text of the host made or took away the link.
type CodeChange struct {
	Actor    uuid.UUID
	ObjectID int64
	Via      string
	Items    []uuid.UUID
	Changes  []string
}

func AddCodeActivities(ctx context.Context, db queries.DBTX, change CodeChange) error {
	if len(change.Items) == 0 {
		return nil
	}
	return queries.New(db).AddCodeActivities(ctx, queries.AddCodeActivitiesParams{Actor: change.Actor, Via: change.Via,
		ObjectID: change.ObjectID, ItemIds: change.Items, Changes: change.Changes})
}

// ErrCircularParent is a parent that is the item itself or below it.
var ErrCircularParent = errors.New("the selected parent would create a circular hierarchy")

// SetParent puts an item under another one of its project, or under none. Older items can still have a parent
// in another project. It needs a transaction.
func SetParent(ctx context.Context, tx pgx.Tx, arg SetItemParentParams) error {
	q := queries.New(tx)
	_, err := q.LockParentChange(ctx, queries.LockParentChangeParams{Key: arg.Key, Actor: arg.Actor, ItemID: arg.ItemID})
	if err == nil {
		_, err = q.SetItemParent(ctx, arg)
	}
	if dbErr, ok := errors.AsType[*pgconn.PgError](err); ok && (dbErr.ConstraintName == "item_parent_distinct" || dbErr.ConstraintName == "item_parent_acyclic") {
		return ErrCircularParent
	}
	return err
}

type RelateParams struct {
	Key             string
	Actor           uuid.UUID
	ItemID, OtherID uuid.UUID
	Kind            string
}

// relationEnds gives how a relation is stored: one kind for both directions, and those without a direction in one order.
func relationEnds(item, other uuid.UUID, kind string) (from, to uuid.UUID, stored string) {
	switch kind {
	case "blocked_by":
		return other, item, "blocks"
	case "implemented_by":
		return other, item, "implements"
	case "related", "duplicate":
		if bytes.Compare(item[:], other[:]) > 0 {
			return other, item, kind
		}
	}
	return item, other, kind
}

// Relate links two items, as seen from the first one. It needs a transaction.
func Relate(ctx context.Context, tx pgx.Tx, arg RelateParams) (uuid.UUID, error) {
	q := queries.New(tx)
	from, to, kind := relationEnds(arg.ItemID, arg.OtherID, arg.Kind)
	id, err := q.AddItemRelation(ctx, queries.AddItemRelationParams{ItemID: arg.ItemID, Key: arg.Key, Actor: arg.Actor, SourceID: from, TargetID: to, Kind: kind})
	if err != nil {
		return uuid.Nil, err
	}
	return id, q.AddBlockedActivity(ctx, queries.AddBlockedActivityParams{Actor: arg.Actor, ItemIds: []uuid.UUID{to}})
}

// Unrelate removes a link between two items. It needs a transaction.
func Unrelate(ctx context.Context, tx pgx.Tx, arg RemoveItemRelationParams) error {
	q := queries.New(tx)
	target, err := q.RelationTarget(ctx, arg.RelationID)
	if err != nil {
		return err
	}
	if _, err := q.RemoveItemRelation(ctx, arg); err != nil {
		return err
	}
	return q.AddBlockedActivity(ctx, queries.AddBlockedActivityParams{Actor: arg.Actor, ItemIds: []uuid.UUID{target}})
}

// SetRelation makes two items linked or not, as seen from the first one, and says whether that changed anything. It
// needs a transaction.
func SetRelation(ctx context.Context, tx pgx.Tx, arg RelateParams, linked bool) (bool, error) {
	from, to, kind := relationEnds(arg.ItemID, arg.OtherID, arg.Kind)
	id, err := queries.New(tx).RelationBetween(ctx, queries.RelationBetweenParams{SourceID: from, TargetID: to, Kind: kind})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	if linked == (err == nil) {
		return false, nil
	}
	if linked {
		_, err = Relate(ctx, tx, arg)
	} else {
		err = Unrelate(ctx, tx, RemoveItemRelationParams{Key: arg.Key, Actor: arg.Actor, ItemID: arg.ItemID, RelationID: id})
	}
	return err == nil, err
}

// The refusals of an undo. Nothing is changed when one comes back.
var (
	ErrUndoneAlready = errors.New("the change was already undone")
	ErrNotTheirs     = errors.New("the change was made by someone else")
	ErrNotUndoable   = errors.New("this kind of change is not undone")
	ErrUndoTooLate   = errors.New("the change is too old to undo")
	ErrChangedSince  = errors.New("the item has changed since the change")
	ErrStatusGone    = errors.New("the earlier status is no longer in the project")
)

// UndoParams names the changes to undo: entries of the item's log, by their ids, that the actor made with one command.
// MadeAfter, when set, refuses changes made before it.
type UndoParams struct {
	Key       string
	Item      uuid.UUID
	Actor     uuid.UUID
	Activity  []int64
	MadeAfter time.Time
}

// UndoneChange is one change that an undo reverted, as it was made.
type UndoneChange = queries.ActivityToUndoRow

// undoable are the fields whose changes Undo reverts.
var undoable = []string{"comment", "state", "priority", "label", "assignee", "due date"}

// Undo reverts the actor's own changes of an item, in tx, through the same functions edits use and with the actor's
// rights, and cancels what waits to be told of them and of their reverts. It checks first that every change is the
// actor's, still there, the item's current value and unchanged since. It is pgx.ErrNoRows when the actor may not
// change the item, a refusal above, a *BlockedWork when open work keeps the status from going back, or the error of
// a revert, such as WrongDates.
func Undo(ctx context.Context, tx pgx.Tx, p UndoParams) ([]UndoneChange, error) {
	q := queries.New(tx)
	if _, err := q.LockWritableItem(ctx, queries.LockWritableItemParams{Key: p.Key, ItemID: p.Item, Actor: p.Actor}); err != nil {
		return nil, err
	}
	ids := slices.Compact(slices.Sorted(slices.Values(p.Activity)))
	if len(ids) == 0 {
		return nil, ErrNotUndoable
	}
	changes, err := q.ActivityToUndo(ctx, queries.ActivityToUndoParams{Key: p.Key, ItemID: p.Item, Ids: ids})
	if err != nil {
		return nil, err
	}
	switch {
	case slices.ContainsFunc(changes, func(c UndoneChange) bool { return c.ActorID != p.Actor }):
		return nil, ErrNotTheirs
	case len(changes) != len(ids) || slices.ContainsFunc(changes, func(c UndoneChange) bool { return !c.Present }):
		return nil, ErrUndoneAlready
	case slices.ContainsFunc(changes, func(c UndoneChange) bool { return !slices.Contains(undoable, c.Field) }):
		return nil, ErrNotUndoable
	case !p.MadeAfter.IsZero() && changes[0].At.Time.Before(p.MadeAfter):
		return nil, ErrUndoTooLate
	case slices.ContainsFunc(changes, func(c UndoneChange) bool { return c.ChangedSince || !c.IsCurrent }):
		return nil, ErrChangedSince
	}
	if err := revert(ctx, tx, p, changes); err != nil {
		return nil, err
	}
	return changes, CancelUndone(ctx, tx, p.Item, p.Actor, ids)
}

// CancelUndone drops what waits to be told of undone changes of an item, and of the changes by which the actor just
// reverted them in this transaction for whoever was not told of the first: people's notifications, where reassigning
// back is never announced, and the posts into linked conversations.
func CancelUndone(ctx context.Context, db queries.DBTX, item, actor uuid.UUID, undone []int64) error {
	reverted, err := queries.New(db).RevertingActivity(ctx, queries.RevertingActivityParams{ItemID: item, Actor: actor, Undone: undone})
	if err != nil {
		return err
	}
	if err := notifications.CancelUndone(ctx, db, undone, reverted); err != nil {
		return err
	}
	return externalconversations.CancelUndone(ctx, db, undone, reverted)
}
