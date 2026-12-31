package discussions

import (
	"errors"

	"kam/internal/core/base"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// channelID is the channel of the address, or false after answering that there is none.
func channelID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("channel"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
	}
	return id, err == nil
}

// answered answers the request when err is one, and says whether it did.
func answered(c *gin.Context, err error) bool {
	var refusal support.Refusal
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrNotFound):
		base.Problem(c, base.NotFound, "")
	case errors.As(err, &refusal):
		base.Problem(c, base.Conflict, refusal.Error())
	default:
		base.Fail(c, err)
	}
	return true
}
