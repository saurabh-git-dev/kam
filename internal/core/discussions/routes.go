package discussions

import (
	"kam/internal/core/base"
	"kam/internal/core/middleware"
	"kam/internal/core/spec"
)

// Routes are the Discussions page: every read is for the members of a channel, and what changes a channel for who
// manages discussions.
func (s Handlers) Routes(scoped *spec.Group) {
	all := scoped.Group("/discussions")
	all.GET("/channels", s.ListDiscussionChannels).Returns(200, ChannelsAnswer{})
	all.GET("/channels/:channel", s.ShowDiscussionChannel).Returns(200, ChannelDetails{}).Problems(404)
	all.GET("/channels/:channel/messages", s.ListDiscussionMessages).Query(base.Paging{}).Returns(200, base.Page[Thread]{}).Problems(400, 404)
	all.GET("/channels/:channel/threads/:thread", s.ShowDiscussionThread).Returns(200, Thread{}).Problems(404)
	all.GET("/channels/:channel/files/:file", s.DownloadDiscussionFile).Query(base.FileQuery{}).Raw(200, "application/octet-stream").Raw(206, "application/octet-stream").Problems(404, 410, 502, 503)
	all.GET("/channels/:channel/members", s.ListDiscussionMembers).Returns(200, base.Page[Member]{}).Problems(404)
	manage := all.Group("", middleware.Need("discussions.manage"))
	manage.GET("/places", s.ListDiscussionPlaces).Returns(200, base.Page[Place]{}).Problems(409)
	manage.POST("/channels", s.AddDiscussionChannel).Reads(AddChannelInput{}).Returns(201, AddedChannel{}).Problems(400, 404, 409)
	manage.POST("/channels/:channel/sync", s.SetDiscussionSync).Reads(SyncInput{}).Returns(204, nil).Problems(400, 404, 409)
	manage.POST("/channels/:channel/archive", s.ArchiveDiscussionChannel).Returns(204, nil).Problems(404)
	manage.POST("/channels/:channel/members", s.AddDiscussionMember).Reads(AddMemberInput{}).Returns(201, nil).Problems(400, 404)
	manage.POST("/channels/:channel/members/:member/remove", s.RemoveDiscussionMember).Returns(204, nil).Problems(404)
}

// ItemRoutes are the addresses about one work item, among the project routes.
func (s Handlers) ItemRoutes(g *spec.Group) {
	item := g.Group("/projects/:key/items/:item")
	item.GET("/discussions", s.ListItemDiscussions).Returns(200, ItemDiscussions{}).Problems(400, 404)
	item.POST("/discussions/restore", s.RestoreItemDiscussion).Reads(RestorePlaceInput{}).Returns(204, nil).Problems(400, 404, 409)
	item.GET("/subscriptions", s.ListItemSubscriptions).Returns(200, ItemSubscriptions{}).Problems(400, 404)
	item.GET("/subscription-places", s.ListSubscriptionPlaces).Returns(200, SubscriptionPlaces{}).Problems(400, 404)
	item.POST("/subscriptions", s.SubscribeItem).Reads(SubscribeItemInput{}).Returns(204, nil).Problems(400, 404, 409, 502)
	item.POST("/subscriptions/:subscription", s.SetSubscriptionComments).Reads(SubscriptionComments{}).Returns(204, nil).Problems(400, 404)
	item.POST("/subscriptions/:subscription/take-over", s.TakeOverSubscription).Returns(204, nil).Problems(400, 404)
	item.POST("/subscriptions/:subscription/remove", s.UnsubscribeItem).Returns(204, nil).Problems(400, 404)

	links := item.Group("/discussion-links")
	links.GET("", s.ListItemDiscussionLinks).Returns(200, base.Page[ItemLink]{}).Problems(400)
	links.POST("/:link/remove", s.RemoveItemDiscussionLink).Returns(204, nil).Problems(400, 404)
}
