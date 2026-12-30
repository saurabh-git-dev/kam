package settings

import (
	"context"

	"kam/internal/core/base"
	"kam/internal/core/settings/queries"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// ExternalApps are the switches for what people may connect to kam themselves.
type ExternalApps struct {
	CalendarLinks bool `json:"calendarLinks"`
	Mcp           bool `json:"mcp"`
	OwnApps       bool `json:"ownApps"`
}

// SaveExternalAppsInput changes only the switches it names.
type SaveExternalAppsInput struct {
	CalendarLinks *bool `json:"calendarLinks,omitempty"`
	Mcp           *bool `json:"mcp,omitempty"`
	OwnApps       *bool `json:"ownApps,omitempty"`
}

func (s Handlers) ShowExternalApps(c *gin.Context) {
	settings, err := s.Shared().InstanceSettings(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	c.JSON(200, ExternalApps{CalendarLinks: settings.CalendarLinks, Mcp: settings.Mcp, OwnApps: settings.OwnApps})
}

func (s Handlers) SaveExternalApps(c *gin.Context) {
	var input SaveExternalAppsInput
	if !base.Bind(c, &input) {
		return
	}
	if s.SettingsChange(c, "Changed the external apps", func(ctx context.Context, tx pgx.Tx) (string, error) {
		if err := s.Queries.WithTx(tx).SetExternalApps(ctx, queries.SetExternalAppsParams{Mcp: input.Mcp, OwnApps: input.OwnApps, CalendarLinks: input.CalendarLinks}); err != nil {
			return "", err
		}
		settings, err := s.Shared().WithTx(tx).InstanceSettings(ctx)
		onOff := map[bool]string{true: "on", false: "off"}
		return "MCP " + onOff[settings.Mcp] + " · OAuth apps " + onOff[settings.OwnApps] + " · Calendar links " + onOff[settings.CalendarLinks], err
	}) {
		c.Status(204)
	}
}
