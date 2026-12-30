package settings

import (
	"strings"

	aipoint "kam/internal/contracts/points/ai"
	"kam/internal/core/access"
	"kam/internal/core/base"
	"kam/internal/core/settings/queries"

	"github.com/gin-gonic/gin"
)

// rightFor is the right to manage an integration. Only people who have it read its errors.
func rightFor(integration string) string {
	kind, _, _ := strings.Cut(integration, ":")
	if _, ai := aipoint.Lookup(kind); ai {
		return "ai.manage"
	}
	switch kind {
	case "service":
		return "pilot.manage"
	case "sign-in":
		return "signin.manage"
	}
	return "integrations.manage"
}

func (s Handlers) IntegrationErrors(c *gin.Context) {
	rows, err := s.Queries.IntegrationErrors(c.Request.Context())
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	shown := []IntegrationError{}
	for _, row := range rows {
		if access.Can(base.Me(c).Permissions, rightFor(row.Integration)) {
			shown = append(shown, IntegrationError(row))
		}
	}
	base.List(c, shown, "")
}

func (s Handlers) ClearIntegrationError(c *gin.Context) {
	var input ClearIntegrationErrorInput
	if !base.Bind(c, &input) {
		return
	}
	if !access.Can(base.Me(c).Permissions, rightFor(input.Integration)) {
		base.Problem(c, base.Forbidden, "Your role does not allow this.")
		return
	}
	if err := s.Queries.ClearIntegrationError(c.Request.Context(), input.Integration); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(204)
}

// IntegrationError is the last failure of an integration, as the settings show it.
type IntegrationError queries.IntegrationErrorsRow

type ClearIntegrationErrorInput struct {
	Integration string `json:"integration,omitempty" check:"max=4000"`
}
