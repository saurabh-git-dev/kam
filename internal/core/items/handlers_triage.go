package items

import (
	"time"

	"kam/internal/core/base"
	"kam/internal/core/items/queries"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s Handlers) SnoozeItem(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input SnoozeItemInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.Until != nil && !input.Until.After(time.Now()) {
		problems = append(problems, base.FieldError{Pointer: "#/until", Detail: "Choose a time in the future."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	var until pgtype.Timestamptz
	if input.Until != nil {
		until = pgtype.Timestamptz{Time: input.Until.UTC(), Valid: true}
	}
	_, err := s.Queries.SetItemSnooze(c.Request.Context(), queries.SetItemSnoozeParams{
		ItemID: scope.ItemID, Key: scope.Key, Actor: scope.Actor, UntilAt: until,
	})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

func (s Handlers) ResolveDuplicate(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	var input ResolveDuplicateInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if input.OriginalID == scope.ItemID {
		problems = append(problems, base.FieldError{Pointer: "#/originalId", Detail: "An item can't be a duplicate of itself."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	_, err := s.Queries.ResolveDuplicate(c.Request.Context(), queries.ResolveDuplicateParams{
		ItemID: scope.ItemID, OriginalID: input.OriginalID, StateID: input.StateID,
		Key: scope.Key, Actor: scope.Actor,
	})
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// SnoozeItemInput is what SnoozeItem reads.
type SnoozeItemInput struct {
	Until *time.Time `json:"until,omitempty"`
}

// ResolveDuplicateInput is what ResolveDuplicate reads.
type ResolveDuplicateInput struct {
	OriginalID uuid.UUID `json:"originalId,omitempty" check:"required"`
	StateID    uuid.UUID `json:"stateId,omitempty" check:"required"`
}
