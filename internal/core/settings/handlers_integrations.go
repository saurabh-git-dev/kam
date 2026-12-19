package settings

import (
	"kam/internal/contracts/provider"
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
)

// Integration is one provider in this kam: what it is called and which extension point it fills.
type Integration struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Point string `json:"point" doc:"The extension point, such as codehost or inference."`
}

// ListIntegrations lists the providers this kam has, in their order, whether they are set up or not.
func (s Handlers) ListIntegrations(c *gin.Context) {
	list := []Integration{}
	for _, p := range provider.Registered() {
		about := p.About()
		list = append(list, Integration{Kind: p.Kind(), Name: about.Name, Point: about.Point})
	}
	base.List(c, list, "")
}
