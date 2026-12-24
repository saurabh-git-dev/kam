package ai

import (
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/spec"
)

func (s Handlers) Routes(scoped *spec.Group) {
	registry := scoped.Group("/integrations/ai/registry/:kind", middleware.Need("ai.manage")).Problems(403, 404)
	registry.GET("", s.ListModels).Returns(200, base.Page[Model]{})
	registry.POST("", s.AddModel).Reads(ModelInput{}).Returns(201, AddModelAnswer{}).Problems(400, 409, 422)
	registry.POST("/defaults", s.LoadDefaultModels).Returns(200, LoadDefaultsAnswer{})
	registry.POST("/models/:model", s.ChangeModel).Reads(ModelInput{}).Returns(204, nil).Problems(400, 422)
	registry.POST("/models/:model/remove", s.RemoveModel).Returns(204, nil)
}
