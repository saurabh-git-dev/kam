package discussions

import "kam/internal/core/spec"

// ItemRoutes are the addresses about one work item, among the project routes.
func (s Handlers) ItemRoutes(g *spec.Group) {
	item := g.Group("/projects/:key/items/:item")
	item.GET("/subscriptions", s.ListItemSubscriptions).Returns(200, ItemSubscriptions{}).Problems(400, 404)
	item.GET("/subscription-places", s.ListSubscriptionPlaces).Returns(200, SubscriptionPlaces{}).Problems(400, 404)
	item.POST("/subscriptions", s.SubscribeItem).Reads(SubscribeItemInput{}).Returns(204, nil).Problems(400, 404, 409, 502)
	item.POST("/subscriptions/:subscription", s.SetSubscriptionComments).Reads(SubscriptionComments{}).Returns(204, nil).Problems(400, 404)
	item.POST("/subscriptions/:subscription/take-over", s.TakeOverSubscription).Returns(204, nil).Problems(400, 404)
	item.POST("/subscriptions/:subscription/remove", s.UnsubscribeItem).Returns(204, nil).Problems(400, 404)
}
