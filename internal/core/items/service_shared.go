package items

// What other parts of kam may read and change in items. Each runs on db: the database, or the transaction
// of the caller's change.

import (
	"context"
	"fmt"

	"kam/internal/core/items/queries"

	"github.com/jackc/pgx/v5"

	"github.com/google/uuid"
)

type (
	AddAttachmentParams          = queries.AddAttachmentParams
	AddItemParams                = queries.AddItemParams
	AddItemRow                   = queries.AddItemRow
	ArchiveItemsParams           = queries.ArchiveItemsParams
	BulkEditItemPropertiesParams = queries.BulkEditItemPropertiesParams
	AddCommentParams             = queries.AddCommentParams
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
	NoteBlockedParams            = queries.NoteBlockedParams
	PlanItemParams               = queries.PlanItemParams
	RemoveAttachmentParams       = queries.RemoveAttachmentParams
	SearchWorkItemsParams        = queries.SearchWorkItemsParams
	SearchWorkItemsRow           = queries.SearchWorkItemsRow
	ToggleItemAssigneeParams     = queries.ToggleItemAssigneeParams
	ToggleItemLabelParams        = queries.ToggleItemLabelParams
)

// AddAttachment records a stored file on a work item where the actor may change work.
func AddAttachment(ctx context.Context, db queries.DBTX, arg AddAttachmentParams) (uuid.UUID, error) {
	return queries.New(db).AddAttachment(ctx, arg)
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

// CommentItemParams is a person's comment, or reply, on an item.
type CommentItemParams struct {
	Key     string
	Actor   uuid.UUID
	ItemID  uuid.UUID
	Body    string
	ReplyTo *int64
}

// CommentItem adds a person's comment where they may comment. An answer to a reply joins the same thread, so there is
// only one level.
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

// SaveTextVersion makes the description, or a comment, as saved now its next version.
func SaveTextVersion(ctx context.Context, db queries.DBTX, item uuid.UUID, comment *int64, by uuid.UUID) error {
	return queries.New(db).SaveTextVersion(ctx, queries.SaveTextVersionParams{ItemID: item, CommentID: comment, EditedBy: by})
}

// DeleteComment marks a comment deleted by the actor. The caller has checked who may.
func DeleteComment(ctx context.Context, db queries.DBTX, id int64, actor uuid.UUID) (int64, error) {
	return queries.New(db).DeleteComment(ctx, queries.DeleteCommentParams{ID: id, Actor: actor})
}

// EditItem changes an item's fields; a new description is its next version.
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

// Some fields are stored as IDs. Readers get the names.
func ItemHistory(ctx context.Context, db queries.DBTX, arg ItemHistoryParams) ([]ItemHistoryRow, error) {
	return queries.New(db).ItemHistory(ctx, arg)
}

// CommentPage reads up to `threads` of an item's threads before the one `before` (0 for the newest), each with all
// its comments, oldest first. next is what the following page is before, or 0 at the first thread.
func CommentPage(ctx context.Context, db queries.DBTX, key string, item, actor uuid.UUID, before int64, threads int) (rows []ItemHistoryRow, next int64, err error) {
	q := queries.New(db)
	roots, err := q.CommentThreads(ctx, queries.CommentThreadsParams{ItemID: item, Key: key, Actor: actor, Before: before, Page: int32(threads + 1)})
	if err != nil || len(roots) == 0 {
		return nil, 0, err
	}
	if len(roots) > threads {
		roots = roots[:threads]
		next = roots[threads-1]
	}
	rows, err = q.ItemHistory(ctx, queries.ItemHistoryParams{Key: key, ItemID: item, Actor: actor, Part: "comments", Roots: roots})
	return rows, next, err
}

// ActivitiesPage reads up to `size` entries of an item's log before the entry `before` (0 for the newest), newest first.
// A comment or the description is only named there. next is what the following page is before, or 0 at the start.
func ActivitiesPage(ctx context.Context, db queries.DBTX, key string, item, actor uuid.UUID, before int64, size int) (rows []ItemHistoryRow, next int64, err error) {
	rows, err = queries.New(db).ItemHistory(ctx, queries.ItemHistoryParams{Key: key, ItemID: item, Actor: actor, Part: "activity", Before: before, Page: int32(size + 1)})
	if len(rows) > size {
		rows = rows[:size]
		next = rows[size-1].ID
	}
	return rows, next, err
}

// Either the items with the given IDs or keys, or the best matches for what someone typed after a #. A search finds only
// items the caller can open. Of an item they can't open, they get only its key and status, without its title (ATL-216):
// asked for by its ID, which only a saved reference gives away, or by its key once a comment or description they can read
// mentions it, so that keys can't be tried one by one. Then the ID is given only to someone who already had it.
func ItemReferences(ctx context.Context, db queries.DBTX, arg ItemReferencesParams) ([]ItemReferencesRow, error) {
	return queries.New(db).ItemReferences(ctx, arg)
}

func ListAttachments(ctx context.Context, db queries.DBTX, arg ListAttachmentsParams) ([]ListAttachmentsRow, error) {
	return queries.New(db).ListAttachments(ctx, arg)
}

// LinkCommentFiles puts files the comment's author just attached to its item under the comment.
func LinkCommentFiles(ctx context.Context, db queries.DBTX, arg LinkCommentFilesParams) (int64, error) {
	q := queries.New(db)
	linked, err := q.LinkCommentFiles(ctx, arg)
	if err == nil && linked > 0 {
		err = q.AddVersionFiles(ctx, arg.CommentID)
	}
	return linked, err
}

// RemoveAttachment marks a file of a work item deleted, keeping its stored bytes so it can be restored.
func RemoveAttachment(ctx context.Context, db queries.DBTX, arg RemoveAttachmentParams) (uuid.UUID, error) {
	return queries.New(db).RemoveAttachment(ctx, arg)
}

func ListItemLinks(ctx context.Context, db queries.DBTX, arg ListItemLinksParams) ([]ListItemLinksRow, error) {
	return queries.New(db).ListItemLinks(ctx, arg)
}

// Hierarchy is already projected in BoardItems and SlackChildItems.
func ListItemRelations(ctx context.Context, db queries.DBTX, arg ListItemRelationsParams) ([]ListItemRelationsRow, error) {
	return queries.New(db).ListItemRelations(ctx, arg)
}

func NoteBlocked(ctx context.Context, db queries.DBTX, arg NoteBlockedParams) error {
	return queries.New(db).NoteBlocked(ctx, arg)
}

func PlanItem(ctx context.Context, db queries.DBTX, arg PlanItemParams) (uuid.UUID, error) {
	return queries.New(db).PlanItem(ctx, arg)
}

// The text indexes pick the candidates first: the newest 300 items whose words or title match, and the items of the
// newest 300 matching comments, in projects the caller can read. Ranking and excerpts then look at those only, so a
// common word stays quick in a large kam (ATL-224).
func SearchWorkItems(ctx context.Context, db queries.DBTX, arg SearchWorkItemsParams) ([]SearchWorkItemsRow, error) {
	return queries.New(db).SearchWorkItems(ctx, arg)
}

func ToggleItemAssignee(ctx context.Context, db queries.DBTX, arg ToggleItemAssigneeParams) (uuid.UUID, error) {
	return queries.New(db).ToggleItemAssignee(ctx, arg)
}

func ToggleItemLabel(ctx context.Context, db queries.DBTX, arg ToggleItemLabelParams) (uuid.UUID, error) {
	return queries.New(db).ToggleItemLabel(ctx, arg)
}

// MovedKey finds where a key such as ATL-12 leads now, for a person who can read the item there.
func MovedKey(ctx context.Context, db queries.DBTX, person uuid.UUID, project string, number int64) (key string, id uuid.UUID, err error) {
	row, err := queries.New(db).MovedItemKey(ctx, queries.MovedItemKeyParams{Key: project, Number: number, Actor: person})
	return fmt.Sprintf("%s-%d", row.Key, row.Number), row.ID, err
}

type (
	MoveChoicesParams = queries.MoveChoicesParams
	MoveChoicesRow    = queries.MoveChoicesRow
)

// MoveChoices are what a move to another project offers and picks for the item, and what does not carry over.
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

// NoteCodeChanges writes the history of links to code, which codehosts keeps.
func NoteCodeChanges(ctx context.Context, db queries.DBTX, change CodeChange) error {
	if len(change.Items) == 0 {
		return nil
	}
	return queries.New(db).NoteCodeChanges(ctx, queries.NoteCodeChangesParams{Actor: change.Actor, Via: change.Via,
		ObjectID: change.ObjectID, ItemIds: change.Items, Changes: change.Changes})
}
