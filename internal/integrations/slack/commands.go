package slack

import (
	"net/http"
	"strings"

	"kam/internal/contracts/provider"

	"github.com/gin-gonic/gin"
)

func (s handlers) ConfigureCommands(c *gin.Context) {
	var input ConfigureCommandsInput
	problems, ok := s.web.Read(c, &input, 4096)
	if !ok {
		return
	}
	secret := strings.TrimSpace(input.SigningSecret)
	if !slackSecret(secret) {
		problems = append(problems, provider.FieldError{Pointer: "#/signingSecret", Detail: "Copy the full Signing Secret from Basic Information in Slack."})
	}
	if s.web.Refuse(c, problems...) {
		return
	}
	updated, err := s.store.ConfigureSlackCommands(c.Request.Context(), s.seal(secret, SigningScope))
	if err != nil {
		s.itemError(c, err)
		return
	}
	if updated == 0 {
		s.web.Problem(c, http.StatusConflict, "")
		return
	}
	c.Status(http.StatusNoContent)
}

// ConfigureCommandsInput is what ConfigureCommands reads.
type ConfigureCommandsInput struct {
	SigningSecret string `json:"signingSecret,omitempty" check:"required,max=1000" doc:"16 to 512 characters without spaces."`
}
