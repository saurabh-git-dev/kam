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
	scoped.GET("/integrations/ai/usage", middleware.Need("ai.manage"), s.Usage).Query(UsageQuery{}).Returns(200, UsageAnswer{}).Problems(400, 403)
	accounts := scoped.Group("/integrations/ai/accounts/:kind", middleware.Need("ai.manage")).Problems(403, 404)
	accounts.GET("", s.ListAccounts).Returns(200, base.Page[Account]{})
	accounts.POST("", s.AddAccount).Reads(AccountInput{}).Returns(201, AddAccountAnswer{}).Problems(400, 409, 422, 502)
	accounts.POST("/order", s.OrderAccounts).Reads(OrderAccountsInput{}).Returns(204, nil).Problems(400, 422)
	accounts.POST("/:account", s.ChangeAccount).Reads(AccountInput{}).Returns(204, nil).Problems(400, 409, 422, 502)
	accounts.POST("/:account/check", s.CheckAccount).Returns(204, nil).Problems(409, 422, 502)
	accounts.POST("/:account/remove", s.RemoveAccount).Returns(204, nil)
}
