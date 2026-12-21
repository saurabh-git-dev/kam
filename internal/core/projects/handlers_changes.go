package projects

import (
	"strconv"

	"kam/internal/core/app"
	"kam/internal/core/base"
	"kam/internal/core/projects/queries"

	"github.com/gin-gonic/gin"
)

// ProjectChanges lists the caller's unread inbox entries about a project, for the highlights of an open board.
func (s Handlers) ProjectChanges(c *gin.Context) {
	p := base.Me(c)
	rows, err := s.Queries.UnreadProjectChanges(c.Request.Context(), queries.UnreadProjectChangesParams{
		Key: c.Param("key"), Actor: p.ID,
	})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, ProjectChangesAnswer{Changes: rows})
}

// RecentChanges lists what other people changed after a change the board already knows, whether or not it notifies the
// caller, and the newest change to ask from next. Without one it only tells the newest.
func (s Handlers) RecentChanges(c *gin.Context) {
	ctx, key, actor := c.Request.Context(), c.Param("key"), base.Me(c).ID
	newest, err := s.Queries.NewestChange(ctx, queries.NewestChangeParams{Key: key, Actor: actor})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	answer := RecentChangesAnswer{Newest: newest, Changes: []queries.RecentProjectChangesRow{}}
	if after := c.Query("after"); after != "" {
		id, err := strconv.ParseInt(after, 10, 64)
		if err != nil {
			base.Problem(c, base.BadRequest, "")
			return
		}
		answer.Changes, err = s.Queries.RecentProjectChanges(ctx, queries.RecentProjectChangesParams{Key: key, Actor: actor, After: id})
		if err != nil {
			base.ItemError(c, err)
			return
		}
	}
	c.JSON(200, answer)
}

// UnreadCounts tells, for each project with any, how many unread inbox entries the caller has about it.
func (s Handlers) UnreadCounts(c *gin.Context) {
	rows, err := s.Queries.UnreadProjectCounts(c.Request.Context(), base.Me(c).ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, UnreadCountsAnswer{Projects: rows})
}

// SeeChanges records changes the caller opened in the item ("item") or read one by one ("read"), so they stop showing
// as new and don't reach the person again elsewhere. Their other screens follow at once.
func (s Handlers) SeeChanges(c *gin.Context) {
	var input SeeChangesInput
	if !base.Bind(c, &input) {
		return
	}
	p := base.Me(c)
	err := s.Queries.ReadChanges(c.Request.Context(), queries.ReadChangesParams{
		Key: c.Param("key"), Actor: p.ID, Ids: input.IDs, Place: input.Place,
	})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	s.Announce(c.Request.Context(), app.PersonChannel(p.ID))
	c.Status(204)
}

// SeeChangesInput is what SeeChanges reads.
type SeeChangesInput struct {
	IDs   []int64 `json:"ids" check:"required,max=500"`
	Place string  `json:"place" check:"required" enum:"item,read"`
}

// ProjectChangesAnswer is what ProjectChanges answers.
type ProjectChangesAnswer struct {
	Changes []queries.UnreadProjectChangesRow `json:"changes"`
}

// RecentChangesQuery is what RecentChanges is asked with.
type RecentChangesQuery struct {
	// After is the newest change the board already knows.
	After string `json:"after,omitempty"`
}

// RecentChangesAnswer is what RecentChanges answers.
type RecentChangesAnswer struct {
	Newest  int64                             `json:"newest"`
	Changes []queries.RecentProjectChangesRow `json:"changes"`
}

// UnreadCountsAnswer is what UnreadCounts answers.
type UnreadCountsAnswer struct {
	Projects []queries.UnreadProjectCountsRow `json:"projects"`
}
