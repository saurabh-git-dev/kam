package items

import (
	"cmp"
	"slices"
	"strconv"

	"kam/internal/core/base"
	"kam/internal/core/items/queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

// How many threads a page of comments has, and how many entries a page of the log.
const (
	threadsPage  = 50
	activityPage = 100
)

// PageQuery asks for the page before an entry; without one it is the newest.
type PageQuery struct {
	Before int64 `json:"before,omitempty"`
}

// pageScope is the item of a paged read and what the page is before. An item the caller may not read is not found.
func (s Handlers) pageScope(c *gin.Context) (base.ItemScope, int64, bool) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return scope, 0, false
	}
	before, ok := pageBefore(c)
	if !ok {
		return scope, 0, false
	}
	if _, err := s.Queries.ItemCounts(c.Request.Context(), queries.ItemCountsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor}); err != nil {
		base.ItemError(c, err)
		return scope, 0, false
	}
	return scope, before, true
}

func pageBefore(c *gin.Context) (int64, bool) {
	raw := c.Query("before")
	if raw == "" {
		return 0, true
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		base.Problem(c, base.BadRequest, "")
		return 0, false
	}
	return id, true
}

// ItemComments reads a page of an item's threads, newest first, each with all its comments in the order they were
// written, their reactions, Pilot's answers and the lines of the deleted ones.
func (s Handlers) ItemComments(c *gin.Context) {
	scope, before, ok := s.pageScope(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	roots, err := s.Queries.CommentThreads(ctx, queries.CommentThreadsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor, Before: before, Page: threadsPage + 1})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer := ItemCommentsAnswer{Comments: []Comment{}}
	if len(roots) > threadsPage {
		roots = roots[:threadsPage]
		answer.Next = &roots[threadsPage-1]
	}
	if len(roots) == 0 {
		c.JSON(200, answer)
		return
	}
	rows, err := s.Queries.ThreadComments(ctx, queries.ThreadCommentsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor, Roots: roots})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	reactions, err := CommentReactions(ctx, s.DB, scope.Actor, scope.Key, scope.ItemID, 0)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	files, err := s.Queries.ListAttachments(ctx, queries.ListAttachmentsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	replies, err := s.Queries.PilotReplies(ctx, queries.PilotRepliesParams(scope))
	if err != nil {
		base.ItemError(c, err)
		return
	}
	asked := map[int64]*queries.PilotRepliesRow{}
	for i := range replies {
		if asked[replies[i].QuestionID] == nil {
			asked[replies[i].QuestionID] = &replies[i]
		}
	}
	for _, row := range rows {
		answer.Comments = append(answer.Comments, commentOf(row, reactions, files, asked[row.ID]))
	}
	c.JSON(200, answer)
}

// ItemActivities reads a page of an item's log, newest first. A comment or the description is only named there: the
// tab opens it by its own address.
func (s Handlers) ItemActivities(c *gin.Context) {
	scope, before, ok := s.pageScope(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	entries, err := s.Queries.ItemHistory(ctx, queries.ItemHistoryParams{Key: scope.Key, ItemID: scope.ItemID, Actor: scope.Actor, Part: "activity", Before: before, Page: activityPage + 1})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer := ItemActivitiesAnswer{}
	since := pgtype.Timestamptz{}
	if len(entries) > activityPage {
		entries = entries[:activityPage]
		answer.Next = &entries[activityPage-1].ID
		since = entries[activityPage-1].At
	}
	edits, err := s.Queries.CommentEdits(ctx, queries.CommentEditsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor, Since: since, Before: before})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	rows := withCommentEdits(entries, edits)
	slices.SortStableFunc(rows, func(a, b queries.ItemHistoryRow) int {
		return cmp.Or(b.At.Time.Compare(a.At.Time), cmp.Compare(b.ID, a.ID))
	})
	ids, err := s.Queries.LiveComments(ctx, queries.LiveCommentsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	live := map[int64]bool{}
	for _, id := range ids {
		live[id] = true
	}
	answer.Activities = make([]Activity, len(rows))
	for i, row := range rows {
		answer.Activities[i] = activityOf(row, live)
	}
	c.JSON(200, answer)
}

// DescriptionChange reads one change of the description that the Activities tab names, with its text before and after.
func (s Handlers) DescriptionChange(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(c.Param("entry"), 10, 64)
	if err != nil || id <= 0 {
		base.Problem(c, base.BadRequest, "")
		return
	}
	change, err := s.Queries.DescriptionChange(c.Request.Context(), queries.DescriptionChangeParams{ID: id, ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, change)
}

// ItemActivitiesAnswer is a page of the log, newest first. Next, when there is older, is what the next page is before.
type ItemActivitiesAnswer struct {
	Activities []Activity `json:"activities"`
	Next       *int64     `json:"next"`
}
