package bots

import (
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/spec"
)

// Routes are the bots in Settings, where an admin turns each on or off.
func (s Handlers) Routes(settings *spec.Group) {
	bots := settings.Group("/bots", middleware.Need("integrations.manage")).Problems(403)
	bots.GET("", s.ListBots).Returns(200, base.Page[Bot]{})
	bots.POST("/:bot", s.SetBot).Reads(SetBotInput{}).Returns(204, nil).Problems(404, 422)
}
