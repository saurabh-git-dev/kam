package items

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"kam/internal/core/base"
	"kam/internal/core/items/queries"
	"kam/internal/core/wiki"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var itemKey = regexp.MustCompile(`^[A-Z][A-Z0-9]*-[0-9]{1,18}$`)

func itemEditError(c *gin.Context, err error) {
	if WrongDates(err) {
		const detail = "The due date can't be before the start date."
		base.Fields(c, detail, base.FieldError{Pointer: "#/dueDate", Detail: detail})
		return
	}
	base.ItemError(c, err)
}

func (s Handlers) PlaceItem(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input PlaceItemInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.BeforeID != nil && *input.BeforeID == scope.ItemID {
		problems = append(problems, base.FieldError{Pointer: "#/beforeId", Detail: "An item can't go before itself."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	ctx := c.Request.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	defer tx.Rollback(ctx)
	tq := s.Queries.WithTx(tx)
	if input.StateID != uuid.Nil {
		count, err := MoveItems(ctx, tx, queries.MoveItemsParams{Key: scope.Key, Actor: scope.Actor, ItemIds: []uuid.UUID{scope.ItemID}, StateID: input.StateID}, input.Anyway)
		if err != nil {
			moveError(c, err)
			return
		}
		if count != 1 {
			base.Problem(c, base.NotFound, "")
			return
		}
	}
	place := queries.PlaceItemParams{Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID}
	if input.BeforeID != nil {
		place.BeforeID.Bytes, place.BeforeID.Valid = *input.BeforeID, true
	}
	if _, err = tq.PlaceItem(ctx, place); err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s Handlers) ArchiveItems(c *gin.Context) {
	var input ArchiveItemsInput
	problems, ok := base.Read(c, &input, 65536)
	if !ok || base.Refuse(c, append(problems, bulkIDs("#/itemIds", input.ItemIDs)...)...) {
		return
	}
	person := base.Me(c)
	count, err := s.Queries.ArchiveItems(c.Request.Context(), queries.ArchiveItemsParams{Key: c.Param("key"), Actor: person.ID,
		ItemIds: input.ItemIDs, Archived: *input.Archived})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if int(count) != len(input.ItemIDs) {
		base.Problem(c, base.NotFound, "")
		return
	}
	c.Status(http.StatusNoContent)
}

func (s Handlers) SetItemAssignee(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input SetItemAssigneeInput
	if !base.Bind(c, &input) {
		return
	}
	_, err := s.Queries.ToggleItemAssignee(c.Request.Context(), queries.ToggleItemAssigneeParams{Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID,
		PersonID: input.PersonID, Selected: *input.Selected})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s Handlers) WatchItem(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input WatchItemInput
	if !base.Bind(c, &input) {
		return
	}
	_, err := s.Queries.SetWatching(c.Request.Context(), queries.SetWatchingParams{Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID, Watching: *input.Watching})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s Handlers) ChangeComment(remove bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		scope, ok := base.DetailScope(c)
		if !ok {
			return
		}
		id, err := strconv.ParseInt(c.Param("comment"), 10, 64)
		if err != nil {
			base.Problem(c, base.BadRequest, "")
			return
		}
		if remove {
			err = s.deleteComment(c.Request.Context(), queries.ItemDetailsParams(scope), id)
		} else {
			s.editComment(c, queries.ItemDetailsParams(scope), id)
			return
		}
		if err != nil {
			base.ItemError(c, err)
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func (s Handlers) deleteComment(ctx context.Context, scope queries.ItemDetailsParams, id int64) error {
	may, err := s.Queries.MayDeleteComment(ctx, queries.MayDeleteCommentParams{ID: id, ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err == nil && !may {
		err = pgx.ErrNoRows
	}
	if err == nil {
		_, err = DeleteComment(ctx, s.DB, id, scope.Actor)
	}
	return err
}

// editComment changes the text and the files together, so a failed save leaves the comment as it was.
func (s Handlers) editComment(c *gin.Context, scope queries.ItemDetailsParams, id int64) {
	var input EditCommentInput
	problems, ok := base.Read(c, &input, 65536)
	if !ok {
		return
	}
	if len(input.Files) > 0 {
		problems = append(problems, bulkIDs("#/files", input.Files)...)
	}
	if len(input.RemoveFiles) > 0 {
		problems = append(problems, bulkIDs("#/removeFiles", input.RemoveFiles)...)
	}
	if base.Refuse(c, problems...) {
		return
	}
	if input.Body, ok = s.takeFiles(c, scope.ItemID, scope.Actor, input.Body); !ok {
		return
	}
	ctx := c.Request.Context()
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	defer tx.Rollback(context.WithoutCancel(ctx))
	q := s.Queries.WithTx(tx)
	edit := queries.EditCommentParams{ID: id, Body: strings.TrimSpace(input.Body), FilesChanged: len(input.Files)+len(input.RemoveFiles) > 0}
	if edit.Body == "" {
		kept, err := q.CountCommentFiles(ctx, id)
		if err != nil {
			base.ItemError(c, err)
			return
		}
		edit.Body = CommentFilesText(int(kept) + len(input.Files) - len(input.RemoveFiles))
	}
	if !ValidComment(edit.Body) {
		base.Fields(c, "", base.FieldError{Pointer: "#/body", Detail: "Write a comment or keep a file."})
		return
	}
	// The comment must be the caller's own, before its files change.
	own, err := q.OwnComment(ctx, queries.OwnCommentParams{ID: id, ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err == nil && !own {
		err = pgx.ErrNoRows
	}
	if err == nil {
		_, err = q.EditComment(ctx, edit)
	}
	if err == nil {
		err = ChangeCommentFiles(ctx, q, id, input.Files, input.RemoveFiles)
	}
	if err == nil {
		err = q.SaveTextVersion(ctx, queries.SaveTextVersionParams{ItemID: scope.ItemID, CommentID: &id, EditedBy: scope.Actor})
	}
	if err == nil {
		err = tx.Commit(ctx)
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (s Handlers) SearchItems(c *gin.Context) {
	search := strings.TrimSpace(c.Query("q"))
	if search == "" || utf8.RuneCountInString(search) > 200 || !utf8.ValidString(search) || strings.ContainsRune(search, 0) {
		base.Problem(c, base.BadRequest, "")
		return
	}
	person := base.Me(c)
	rows, err := s.Queries.SearchWorkItems(c.Request.Context(), queries.SearchWorkItemsParams{Actor: person.ID, Search: search})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	pages, err := wiki.SearchWiki(c.Request.Context(), s.DB, wiki.SearchWikiParams{Actor: person.ID, Search: search, MaxRows: 20})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	more := len(rows) > 50
	c.JSON(http.StatusOK, SearchItemsAnswer{Pages: pages, Items: rows[:min(len(rows), 50)], More: more})
}

// ItemReferences serves the # list in text, and the titles of work items that text already refers to.
func (s Handlers) ItemReferences(c *gin.Context) {
	search := strings.TrimSpace(c.Query("q"))
	if utf8.RuneCountInString(search) > 100 || !utf8.ValidString(search) || strings.ContainsRune(search, 0) {
		base.Problem(c, base.BadRequest, "")
		return
	}
	ids, ok := base.QueryIDs(c)
	if !ok {
		return
	}
	keys := c.QueryArray("key")
	if len(keys) > 50 || slices.ContainsFunc(keys, func(key string) bool { return !itemKey.MatchString(key) }) {
		base.Problem(c, base.BadRequest, "")
		return
	}
	person := base.Me(c)
	rows, err := s.Queries.ItemReferences(c.Request.Context(), queries.ItemReferencesParams{Actor: person.ID, Search: search, Ids: ids, Keys: keys})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	base.List(c, rows, "")
}

// PlaceItemInput is what PlaceItem reads.
type PlaceItemInput struct {
	StateID  uuid.UUID  `json:"stateId,omitempty"`
	BeforeID *uuid.UUID `json:"beforeId,omitempty"`
	Anyway   bool       `json:"anyway,omitempty"`
}

// ArchiveItemsInput is what ArchiveItems reads.
type ArchiveItemsInput struct {
	ItemIDs  []uuid.UUID `json:"itemIds,omitempty" check:"required,max=1680"`
	Archived *bool       `json:"archived,omitempty" check:"required"`
}

// SetItemAssigneeInput is what SetItemAssignee reads.
type SetItemAssigneeInput struct {
	PersonID uuid.UUID `json:"personId,omitempty" check:"required"`
	Selected *bool     `json:"selected,omitempty" check:"required"`
}

// WatchItemInput is what WatchItem reads.
type WatchItemInput struct {
	Watching *bool `json:"watching,omitempty" check:"required"`
}

// EditCommentInput is what editComment reads.
type EditCommentInput struct {
	// Body may be empty when the comment keeps files.
	Body        string      `json:"body,omitempty" check:"max=10000"`
	Files       []uuid.UUID `json:"files,omitempty" check:"max=20"`
	RemoveFiles []uuid.UUID `json:"removeFiles,omitempty" check:"max=20"`
}

// SearchItemsQuery is the query that SearchItems reads.
type SearchItemsQuery struct {
	Q string `json:"q,omitempty"`
}

// ItemReferencesQuery is the query that ItemReferences reads.
type ItemReferencesQuery struct {
	ID  []string `json:"id,omitempty" format:"uuid" check:"max=50"`
	Key []string `json:"key,omitempty"`
	Q   string   `json:"q,omitempty"`
}

// SearchItemsAnswer is what SearchItems answers.
type SearchItemsAnswer struct {
	Pages []wiki.SearchWikiRow         `json:"pages"`
	Items []queries.SearchWorkItemsRow `json:"items"`
	More  bool                         `json:"more"`
}
