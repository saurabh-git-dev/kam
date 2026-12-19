package items

import (
	"kam/internal/core/base"
	"kam/internal/core/items/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (s Handlers) SetLabel(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input SetLabelInput
	if !base.Bind(c, &input) {
		return
	}
	_, err := s.Queries.ToggleItemLabel(c.Request.Context(), queries.ToggleItemLabelParams{Key: scope.Key, Actor: scope.Actor, ItemID: scope.ItemID, LabelID: input.LabelID, Selected: *input.Selected})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// SetLabelInput is what SetLabel reads.
type SetLabelInput struct {
	LabelID  uuid.UUID `json:"labelId,omitempty" check:"required"`
	Selected *bool     `json:"selected,omitempty" check:"required"`
}
