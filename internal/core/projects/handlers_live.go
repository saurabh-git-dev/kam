package projects

import (
	"time"

	"kam/internal/core/base"
	"kam/internal/core/board"

	"kam/internal/core/app"

	"github.com/gin-gonic/gin"
)

func (s Handlers) ProjectStream(c *gin.Context) {
	p := base.Me(c)
	project := app.ProjectChannel{Key: c.Param("key")}
	scope := board.BoardStatesParams{Key: project.Key, Actor: p.ID}
	changed, unsubscribe := s.Events.Subscribe(project)
	defer unsubscribe()
	states, err := board.BoardStates(c.Request.Context(), s.DB, scope)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	if len(states) == 0 {
		base.Problem(c, base.NotFound, "")
		return
	}
	c.Header("Content-Type", "text/event-stream")
	c.Header("X-Accel-Buffering", "no")
	c.SSEvent("refresh", "board")
	c.Writer.Flush()
	// Renew through the session and workspace guards before the server write deadline.
	renew := time.NewTimer(25 * time.Second)
	defer renew.Stop()
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case <-renew.C:
			return
		case <-changed:
			// One change is often announced more than once within a moment.
			select {
			case <-c.Request.Context().Done():
				return
			case <-time.After(100 * time.Millisecond):
			}
			select {
			case <-changed:
			default:
			}
			c.SSEvent("refresh", "board")
			c.Writer.Flush()
		}
	}
}
