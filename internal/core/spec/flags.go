package spec

import (
	"kam/internal/core/base"
	"github.com/gin-gonic/gin"
)

// Is marks the route with flags for the middleware.
func (r *Route) Is(flags ...base.Flag) *Route {
	for _, flag := range flags {
		r.flags |= flag
	}
	return r
}

// Has tells whether the route has a flag.
func (r *Route) Has(flag base.Flag) bool { return r.flags&flag != 0 }

// Mark puts the flags of the route that answers a request on its context, for base.Flagged. It runs before other
// middleware.
func (reg *Registry) Mark() gin.HandlerFunc {
	return func(c *gin.Context) {
		if route := reg.index[c.Request.Method+" "+c.FullPath()]; route != nil && route.flags != 0 {
			base.SetFlags(c, route.flags)
		}
		c.Next()
	}
}
