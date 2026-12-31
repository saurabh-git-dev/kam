package discussions

import (
	"strconv"

	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
)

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

type SetLinkSyncedInput struct {
	Synced *bool `json:"synced,omitempty" check:"required" doc:"True to store the thread's messages from now on, with the earlier ones."`
}

func (s Handlers) SetDiscussionLinkSync(c *gin.Context) {
	scope, link, ok := itemLink(c)
	if !ok {
		return
	}
	var in SetLinkSyncedInput
	if problems, ok := base.Read(c, &in, 1024); !ok || base.Refuse(c, problems...) {
		return
	}
	if !answered(c, s.Service.SetLinkSynced(c.Request.Context(), scope.Actor, scope.Key, scope.ItemID, link, *in.Synced)) {
		c.Status(204)
	}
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
