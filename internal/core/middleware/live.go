package middleware

import (
	"kam/internal/core/base"
	"net/http"

	"kam/internal/core/app"
	"github.com/gin-gonic/gin"
)

func (s Middleware) NotifyWrites(c *gin.Context) {
	c.Next()
	if c.Request.Method != http.MethodPost || c.Writer.Status() >= 300 || c.Param("key") == "" {
		return
	}
	// Personal changes are refreshed locally by the owner.
	if base.Flagged(c, base.Personal) {
		return
	}
	// Most writes were announced by the database already. Project settings are not in the tables it watches.
	s.Announce(c.Request.Context(), app.ProjectChannel{Key: c.Param("key")})
}
