package settings

import (
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
)

// AdminNotices are the notices for Root, such as a failed backup.
func (s Handlers) AdminNotices(c *gin.Context) {
	rows, err := s.Queries.AdminNotices(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	base.List(c, rows, "")
}

func (s Handlers) DismissAdminNotice(c *gin.Context) {
	var input DismissAdminNoticeInput
	if !base.Bind(c, &input) {
		return
	}
	if err := s.Queries.DismissAdminNotice(c.Request.Context(), input.ID); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(204)
}

// DismissAdminNoticeInput is what DismissAdminNotice reads.
type DismissAdminNoticeInput struct {
	ID int64 `json:"id,omitempty"`
}
