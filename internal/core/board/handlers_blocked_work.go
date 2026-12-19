package board

import (
	"kam/internal/core/base"
	"kam/internal/core/board/queries"

	"github.com/gin-gonic/gin"
)

func (s Handlers) SetBlockedRule(c *gin.Context) {
	var in SetBlockedRuleInput
	if !base.Bind(c, &in) {
		return
	}
	if _, err := s.Queries.SetBlockedRule(c.Request.Context(), queries.SetBlockedRuleParams{Rule: in.Rule, Key: c.Param("key"), Actor: base.Me(c).ID}); err != nil {
		base.ItemError(c, err)
		return
	}
	c.Status(204)
}

// SetBlockedRuleInput is what SetBlockedRule reads.
type SetBlockedRuleInput struct {
	Rule string `json:"rule,omitempty" check:"required" enum:"inform,warn,strict"`
}
