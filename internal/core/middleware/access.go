package middleware

import (
	"kam/internal/core/access"
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
)

// Need lets in people who have the permission. It is never inlined, so its handler keeps Need's name, by which the API
// description knows that the route can answer 403.
//
//go:noinline
func Need(wanted string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !access.Can(base.Me(c).Permissions, wanted) {
			base.Problem(c, base.Forbidden, "Your role does not allow this.")
		}
	}
}

// RequireRole hides everything below /api/v1 from a person without an kam role, such as one whose role was taken away.
func (s Middleware) RequireRole(c *gin.Context) {
	if base.Me(c).Role == "" {
		base.Problem(c, base.NotFound, "")
		return
	}
	c.Next()
}
