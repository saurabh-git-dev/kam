package projects

import (
	"kam/internal/core/app"
	"kam/internal/core/base"
	"kam/internal/core/projects/queries"

	"github.com/gin-gonic/gin"
)

// ProjectChanges lists what other people changed that the caller hasn't opened or read yet, for an open board.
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

// UnreadCounts tells, for each project with any, how many items have changes the caller hasn't opened or read yet.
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

// UnreadCountsAnswer is what UnreadCounts answers.
type UnreadCountsAnswer struct {
	Projects []queries.UnreadProjectCountsRow `json:"projects"`
}
