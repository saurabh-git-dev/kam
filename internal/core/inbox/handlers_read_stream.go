package inbox

import (
	"kam/internal/core/base"
	"time"

	"github.com/gin-gonic/gin"
	"kam/internal/core/app"
)

// ReadStream tells each open screen of a person when they read something elsewhere: in another tab, browser or device.
func (s Handlers) ReadStream(c *gin.Context) {
	p := base.Me(c)
	read, unsubscribe := s.Events.Subscribe(app.PersonChannel(p.ID))
	defer unsubscribe()
	c.Header("Content-Type", "text/event-stream")
	c.Header("X-Accel-Buffering", "no")
	c.SSEvent("ready", "read")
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
		case <-read:
			c.SSEvent("read", "changes")
			c.Writer.Flush()
		}
	}
}
