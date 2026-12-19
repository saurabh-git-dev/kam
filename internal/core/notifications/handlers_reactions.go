package notifications

import (
	"kam/internal/core/base"
	"kam/internal/core/notifications/queries"

	"github.com/gin-gonic/gin"
)

// ReactionNotes says whether the inbox tells the person of reactions to their comments.
func (s Handlers) ReactionNotes(c *gin.Context) {
	enabled, err := s.Queries.ReactionNotes(c.Request.Context(), base.Me(c).ID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, ReactionNotesAnswer{Enabled: enabled})
}

// SetReactionNotes turns the inbox notes of reactions to the person's comments on or off.
func (s Handlers) SetReactionNotes(c *gin.Context) {
	var input SetReactionNotesInput
	if !base.Bind(c, &input) {
		return
	}
	n, err := s.Queries.SetReactionNotes(c.Request.Context(), queries.SetReactionNotesParams{PersonID: base.Me(c).ID, Enabled: *input.Enabled})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	if n != 1 {
		base.Problem(c, base.BadRequest, "")
		return
	}
	c.Status(204)
}

// SetReactionNotesInput is what SetReactionNotes reads.
type SetReactionNotesInput struct {
	Enabled *bool `json:"enabled" check:"required"`
}

// ReactionNotesAnswer says whether the inbox tells of reactions to the person's comments.
type ReactionNotesAnswer struct {
	Enabled bool `json:"enabled"`
}
