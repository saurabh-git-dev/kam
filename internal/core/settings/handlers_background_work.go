package settings

import (
	"context"
	"time"

	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
)

// BackgroundWork is how each kind of background work went the last time, for Root.
func (s Handlers) BackgroundWork(c *gin.Context) {
	rows, err := s.Queries.BackgroundWork(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	base.List(c, rows, "")
}

// ClearWorkError forgets the last error of a kind of background work. Its next failure shows again.
func (s Handlers) ClearWorkError(c *gin.Context) {
	var input ClearWorkErrorInput
	if !base.Bind(c, &input) {
		return
	}
	if err := s.Queries.ClearWorkError(c.Request.Context(), input.Name); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(204)
}

// Health answers 204 while this process can reach the database. It says nothing else, since anyone may ask.
func (s Handlers) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := s.DB.Ping(ctx); err != nil {
		base.Problem(c, base.Unavailable, "The database does not answer.")
		return
	}
	c.Status(204)
}

// Ready is Health, and also that background work ran in the last few minutes on some kam process.
func (s Handlers) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()
	if err := s.DB.Ping(ctx); err != nil {
		base.Problem(c, base.Unavailable, "The database does not answer.")
		return
	}
	ran, err := s.Queries.WorkRanRecently(ctx)
	if err != nil || !ran {
		base.Problem(c, base.Unavailable, "No background work ran in the last few minutes.")
		return
	}
	c.Status(204)
}

// ClearWorkErrorInput is what ClearWorkError reads.
type ClearWorkErrorInput struct {
	Name string `json:"name,omitempty" check:"max=4000"`
}
