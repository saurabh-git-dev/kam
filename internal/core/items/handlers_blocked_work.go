package items

import (
	"errors"

	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
)

// moveError answers with what blocks the items, so a client can show it and offer to go on.
func moveError(c *gin.Context, err error) {
	if blocked, ok := errors.AsType[*BlockedWork](err); ok {
		base.Problem(c, base.Conflict, blocked.Error(), base.Extra{"blocked": blocked})
		return
	}
	base.ItemError(c, err)
}
