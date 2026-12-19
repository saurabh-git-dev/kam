package settings

import (
	"context"
	"strings"

	"kam/internal/core/base"
	"kam/internal/platform/email"
	"kam/internal/platform/product"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (s Handlers) ShowEmail(c *gin.Context) {
	if s.Email == nil {
		c.JSON(200, ShowEmailAnswer{On: false})
		return
	}
	status, err := s.Queries.EmailStatus(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	about := s.Email.About()
	c.JSON(200, ShowEmailAnswer{On: true, About: &about, Failure: &status.EmailFailure, FailedAt: &status.EmailFailedAt})
}

func (s Handlers) TestEmail(c *gin.Context) {
	var input TestEmailInput
	if !base.Bind(c, &input) {
		return
	}
	if s.Email == nil {
		base.SettingsRefusal(c, "Email is not set up on this server.")
		return
	}
	to := strings.TrimSpace(input.To)
	if !s.SettingsChange(c, "Sent a test message", func(context.Context, pgx.Tx) (string, error) { return to, nil }) {
		return
	}
	if err := s.SendEmail(c.Request.Context(), email.Message{To: to, Subject: "Test message from " + product.Name, Text: "Email from " + s.Origin + " works."}); err != nil {
		base.Problem(c, base.Upstream, "The message could not be sent: "+err.Error())
		return
	}
	c.Status(204)
}

// TestEmailInput is what TestEmail reads.
type TestEmailInput struct {
	To string `json:"to,omitempty" check:"max=4000"`
}

// ShowEmailAnswer says whether email is on and, when it is, how it is sent and its last failure.
type ShowEmailAnswer struct {
	About    *email.About        `json:"about,omitempty"`
	FailedAt *pgtype.Timestamptz `json:"failedAt,omitempty"`
	Failure  *string             `json:"failure,omitempty"`
	On       bool                `json:"on"`
}
