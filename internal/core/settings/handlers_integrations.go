package settings

import (
	"kam/internal/contracts/provider"
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
)

type Integration struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Point string `json:"point" doc:"The extension point, such as codehost or inference."`
}

func (s Handlers) ListIntegrations(c *gin.Context) {
	list := []Integration{}
	for _, p := range provider.Registered() {
		about := p.About()
		list = append(list, Integration{Kind: p.Kind(), Name: about.Name, Point: about.Point})
	}
	base.List(c, list, "")
}
