package accounts

import (
	"kam/internal/core/accounts/queries"
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
)

// MySessions are the browsers where the person is signed in.
func (s Handlers) MySessions(c *gin.Context) {
	me := base.Me(c)
	sessions, err := PersonSessions(c.Request.Context(), s.DB, me.ID, me.GrantID)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	c.JSON(200, base.Page[Session]{Items: sessions})
}

// EndMySession signs the person out of another browser. The one that asks signs out on its own page.
func (s Handlers) EndMySession(c *gin.Context) {
	me := base.Me(c)
	id, ok := base.SettingsID(c, "session")
	if !ok {
		return
	}
	if id == me.GrantID {
		base.Problem(c, base.Conflict, "To end this session, sign out.")
		return
	}
	ended, err := EndPersonSession(c.Request.Context(), s.DB, me.ID, id)
	switch {
	case err != nil:
		base.Problem(c, base.Internal, "")
	case ended == 0:
		base.Problem(c, base.NotFound, "That session has ended already.")
	default:
		c.Status(204)
	}
}

// EndMyOtherSessions signs the person out of every browser but the one that asks.
func (s Handlers) EndMyOtherSessions(c *gin.Context) {
	me := base.Me(c)
	if _, err := s.Queries.EndOtherWebSessions(c.Request.Context(), queries.EndOtherWebSessionsParams{PersonID: me.ID, Keep: me.GrantID}); err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	c.Status(204)
}
