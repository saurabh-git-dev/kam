package core

import (
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/spec"

	"github.com/gin-gonic/gin"
)

// mcpRoutes are MCP, for coding agents: never cached, and only with a session or token.
func (s controllers) mcpRoutes(router *spec.Group) {
	route := router.Group(oauth.MCPPath, func(c *gin.Context) { c.Header("Cache-Control", "no-store") }, s.Middleware.RequireSession, s.Middleware.RequireRole).Private().Problems(403)
	s.MCP.Routes(route)
}
