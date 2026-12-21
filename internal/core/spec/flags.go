package spec

import (
	"github.com/gin-gonic/gin"
	"kam/internal/core/base"
)

func (r *Route) Is(flags ...base.Flag) *Route {
	for _, flag := range flags {
		r.flags |= flag
	}
	return r
}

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
