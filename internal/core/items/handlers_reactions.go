package items

import (
	"errors"
	"strconv"

	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// React puts the person's emoji on a comment or takes it off. Whoever may read the item may react.
func (s Handlers) React(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	comment, err := strconv.ParseInt(c.Param("comment"), 10, 64)
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	var input ReactInput
	problems, ok := base.Read(c, &input, 4096)
	if !ok {
		return
	}
	if !ValidEmoji(input.Emoji) {
		problems = append(problems, base.FieldError{Pointer: "#/emoji", Detail: "Pick one emoji."})
	}
	if base.Refuse(c, problems...) {
		return
	}
	err = s.Service.React(c.Request.Context(), Reaction{Actor: scope.Actor, Key: scope.Key, Item: scope.ItemID, Comment: comment, Emoji: input.Emoji, Added: *input.Added})
	if errors.Is(err, pgx.ErrNoRows) {
		base.Problem(c, base.NotFound, "")
		return
	}
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// ReactInput is what React reads.
type ReactInput struct {
	// One emoji, or :name: for one that a chat service named.
	Emoji string `json:"emoji" check:"required,max=64"`
	// Added puts it on; false takes the person's own off.
	Added *bool `json:"added" check:"required"`
}
