package base

import "github.com/gin-gonic/gin"

// Flag says how the middleware treats a route. Routes are marked where they are declared (spec.Route.Is), instead of
// in lists of paths in the middleware.
type Flag uint8

const (
	// OpenWhenArchived routes still change something in an archived project: archiving, deleting, and what concerns
	// only the person who reads.
	OpenWhenArchived Flag = 1 << iota
	// Personal writes change nothing that others see on the board, so they are not announced to open boards.
	Personal
	// BeforeLinking routes work for someone who has not linked a required sign-in provider yet.
	BeforeLinking
	// AnyOrigin routes are for programs outside a browser, which send no Origin: OAuth tokens and MCP.
	AnyOrigin
	// Signed routes are called by another service, and its signature proves the request instead of the Origin.
	Signed
)

const flagsKey = "routeFlags"

// SetFlags puts the flags of the route that answers this request on its context.
func SetFlags(c *gin.Context, flags Flag) { c.Set(flagsKey, flags) }

// Flagged tells whether the route that answers this request has a flag.
func Flagged(c *gin.Context, flag Flag) bool {
	flags, _ := c.Get(flagsKey)
	set, _ := flags.(Flag)
	return set&flag != 0
}
