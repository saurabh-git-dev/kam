package items

import (
	"kam/internal/core/base"
	"kam/internal/core/items/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (s Handlers) PlanItem(c *gin.Context) {
	p := base.Me(c)
	id, err := uuid.Parse(c.Param("item"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	var input PlanItemInput
	if !base.Bind(c, &input) {
		return
	}
	args := queries.PlanItemParams{Key: c.Param("key"), Actor: p.ID, ItemID: id}
	if input.ModuleID != nil {
		args.ModuleID.Bytes = *input.ModuleID
		args.ModuleID.Valid = true
	}
	if input.CycleID != nil {
		args.CycleID.Bytes = *input.CycleID
		args.CycleID.Valid = true
	}
	_, err = s.Queries.PlanItem(c.Request.Context(), args)
	if err != nil {
		base.PlanningError(c, err)
		return
	}
	c.Status(204)
}

// PlanItemInput is what PlanItem reads.
type PlanItemInput struct {
	ModuleID *uuid.UUID `json:"moduleId,omitempty"`
	CycleID  *uuid.UUID `json:"cycleId,omitempty"`
}
