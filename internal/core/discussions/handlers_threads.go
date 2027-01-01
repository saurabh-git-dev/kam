package discussions

import (
	"strconv"

	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
)

// ListItemDiscussions answers the Discussions tab of an open item: one entry for each channel or thread.
func (s Handlers) ListItemDiscussions(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	places, err := s.Service.ItemPlaces(c.Request.Context(), scope.Actor, scope.Key, scope.ItemID)
	if err != nil {
		base.ItemError(c, err)
		return
	}
	c.JSON(200, places)
}

func (s Handlers) ListItemDiscussionLinks(c *gin.Context) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return
	}
	links, err := s.Service.ItemLinks(c.Request.Context(), scope.Actor, scope.Key, scope.ItemID)
	if err != nil {
		base.Fail(c, err)
		return
	}
	base.List(c, links, "")
}

// itemLink is the link of the address, or false after answering that there is none.
func itemLink(c *gin.Context) (base.ItemScope, int64, bool) {
	scope, ok := base.DetailScope(c)
	if !ok {
		return scope, 0, false
	}
	link, err := strconv.ParseInt(c.Param("link"), 10, 64)
	if err != nil {
		base.Problem(c, base.NotFound, "")
	}
	return scope, link, err == nil
}

func (s Handlers) RemoveItemDiscussionLink(c *gin.Context) {
	scope, link, ok := itemLink(c)
	if !ok {
		return
	}
	if !answered(c, s.Service.RemoveItemLink(c.Request.Context(), scope.Actor, scope.Key, scope.ItemID, link)) {
		c.Status(204)
	}
}
