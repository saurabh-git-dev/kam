package items

import (
	"strconv"

	"kam/internal/core/base"
	"kam/internal/core/items/queries"

	"github.com/gin-gonic/gin"
)

const (
	threadsPage  = 25
	activityPage = 100
)

// PageQuery asks for the page before an entry; without one it is the newest.
type PageQuery struct {
	Before int64 `json:"before,omitempty"`
}

// ActivitiesQuery asks for a page of the log as PageQuery does, with the reactions to comments in it or not.
type ActivitiesQuery struct {
	Before    int64  `json:"before,omitempty"`
	Reactions string `json:"reactions,omitempty" enum:"1" doc:"1 to list reactions to comments too."`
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

func (s Handlers) ItemActivities(c *gin.Context) {
	scope, before, ok := s.pageScope(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	reactions := c.Query("reactions") == "1"
	entries, err := s.Queries.ItemHistory(ctx, queries.ItemHistoryParams{Key: scope.Key, ItemID: scope.ItemID, Actor: scope.Actor, Part: "activity", Before: before, Page: activityPage + 1, Reactions: reactions})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer := ItemActivitiesAnswer{}
	if len(entries) > activityPage {
		entries = entries[:activityPage]
		answer.Next = &entries[activityPage-1].ID
	}
	ids, err := s.Queries.LiveComments(ctx, queries.LiveCommentsParams{ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	live := map[int64]bool{}
	for _, id := range ids {
		live[id] = true
	}
	answer.Activities = make([]Activity, len(entries))
	for i, row := range entries {
		answer.Activities[i] = activityOf(row, live)
	}
	c.JSON(200, answer)
}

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

type ItemActivitiesAnswer struct {
	Activities []Activity `json:"activities"`
	Next       *int64     `json:"next"`
}
