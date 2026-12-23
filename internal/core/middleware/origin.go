package middleware

import (
	"kam/internal/core/base"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// anyOrigin is for programs outside a browser, which send no origin. The web app's cookie does not help another site here:
// OAuthToken checks the origin itself when the web app renews, and a request with an Authorization header ignores the cookie.
func anyOrigin(c *gin.Context) bool {
	return base.Flagged(c, base.AnyOrigin) || c.GetHeader("Authorization") != "" && strings.HasPrefix(c.FullPath(), "/api/v1/")
}

// Protect refuses changes that another site sends with the browser of someone who is signed in. Routes marked
// base.Signed check requests themselves.
func (s Middleware) Protect(c *gin.Context) {
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Referrer-Policy", "no-referrer")
	// Nobody may put the approval page inside their own site.
	c.Header("X-Frame-Options", "SAMEORIGIN")
	c.Header(s.policy.header, s.policy.value)
	if strings.HasPrefix(c.Request.URL.Path, "/api/") {
		c.Header("Cache-Control", "no-store")
	}
	if !base.Flagged(c, base.Signed) && c.Request.Method == http.MethodPost && c.GetHeader("Origin") != s.Origin && !anyOrigin(c) {
		base.Problem(c, base.Forbidden, "")
		return
	}
	c.Next()
}
