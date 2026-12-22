package settings

import (
	"kam/internal/contracts/provider"
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
)

type Integration struct {
	Kind   string   `json:"kind"`
	Name   string   `json:"name"`
	Points []string `json:"points" doc:"The extension points it serves, such as codehost or inference."`
}

func (s Handlers) ListIntegrations(c *gin.Context) {
	base.List(c, integrations(), "")
}

func integrations() []Integration {
	list := []Integration{}
	for _, p := range provider.Registered() {
		about := p.About()
		list = append(list, Integration{Kind: p.Kind(), Name: about.Name, Points: about.Points})
	}
	return list
}
