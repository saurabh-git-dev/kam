package items

import (
	"errors"

	"kam/internal/core/base"
	"kam/internal/core/board"
	"kam/internal/core/items/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s Handlers) SetItemField(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	field, err := uuid.Parse(c.Param("field"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	var in SetItemFieldInput
	if !base.BindText(c, &in) {
		return
	}
	ctx := c.Request.Context()
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		kind, err := q.ItemField(ctx, queries.ItemFieldParams{Key: scope.Key, ItemID: scope.ItemID, Actor: scope.Actor, FieldID: field})
		if err != nil {
			return err
		}
		value, reason := board.FieldValue(kind, in.Value)
		if reason != "" {
			return support.Kept(reason)
		}
		saved, err := q.SetItemField(ctx, queries.SetItemFieldParams{ItemID: scope.ItemID, FieldID: field, Actor: scope.Actor, Value: value})
		if err == nil && !saved {
			return support.Kept("That choice does not exist any more. Reload and choose again.")
		}
		return err
	})
	if kept, ok := errors.AsType[support.Kept](err); ok {
		base.Fields(c, string(kept), base.FieldError{Pointer: "#/value", Detail: string(kept)})
		return
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// SetItemFieldInput is what SetItemField reads.
type SetItemFieldInput struct {
	// The field's checks hold Value to at most 100 different entries; the list may hold as many as the body can.
	Value []string `json:"value,omitempty" check:"max=21845"`
}
