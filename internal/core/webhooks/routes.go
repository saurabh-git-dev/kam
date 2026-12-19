package webhooks

import (
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/spec"
)

// Routes are the addresses that kam calls when something changes.
func (s Handlers) Routes(scoped *spec.Group) {
	webhooks := scoped.Group("/webhooks", middleware.Need("integrations.manage")).Problems(403)
	webhooks.GET("", s.ListWebhooks).Returns(200, base.Page[Webhook]{})
	webhooks.POST("", s.AddWebhook).Reads(WebhookChange{}).Returns(201, WebhookSecret{}).Problems(400)
	webhooks.GET("/:webhook", s.GetWebhook).Returns(200, Webhook{}).Problems(404)
	webhooks.POST("/:webhook", s.ChangeWebhook).Reads(WebhookChange{}).Returns(204, nil).Problems(400, 404)
	webhooks.POST("/:webhook/stop", s.StopWebhook).Returns(204, nil).Problems(404)
	webhooks.POST("/:webhook/remove", s.RemoveWebhook).Returns(204, nil).Problems(404)
	webhooks.POST("/:webhook/secret", s.RenewWebhookSecret).Returns(200, WebhookSecret{}).Problems(404)
	webhooks.POST("/:webhook/test", s.TestWebhook).Returns(204, nil).Problems(404)
	webhooks.GET("/:webhook/deliveries", s.WebhookDeliveries).Query(base.Paging{}).Returns(200, base.Page[Delivery]{}).Problems(400, 404)
	webhooks.POST("/:webhook/deliveries/:delivery", s.RepeatWebhookDelivery).Returns(204, nil).Problems(404)
}
