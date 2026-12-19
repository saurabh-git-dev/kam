package notifications

import (
	"kam/internal/core/base"
	"kam/internal/core/inbox"
	"kam/internal/core/middleware"
	"kam/internal/core/notifications/queries"
	"kam/internal/core/spec"
)

// Routes are the notification settings of the person who is signed in, and how this kam delivers them.
func (s Handlers) Routes(scoped *spec.Group) {
	// The web app's client has these under inbox, as before they had a folder of their own.
	scoped = scoped.In("inbox")
	scoped.GET("/integrations/delivery", s.GetDelivery).Returns(200, GetDeliveryAnswer{})
	scoped.POST("/notifications/device", s.PushDevice).Reads(PushDeviceInput{}).Returns(204, nil).Problems(400, 409)
	scoped.POST("/notifications/device/test", s.TestPush).Returns(204, nil).Problems(409, 410, 429, 502)
	scoped.GET("/notifications", s.NotificationPreferences).Returns(200, NotificationPreferencesAnswer{})
	scoped.PUT("/notifications/places/:provider", s.SetNotificationPlace).Reads(Place{}).Returns(204, nil).Problems(400)
	scoped.POST("/notifications/places/:provider/reset", s.ResetNotificationPlace).Returns(204, nil).Problems(400)
	scoped.POST("/notifications/web", s.WebNotifications).Query(WebNotificationsQuery{}).ReturnsOneOf(200, base.Page[inbox.Entry]{}, base.Page[WebAlert]{})
	scoped.GET("/notifications/reactions", s.ReactionNotes).Returns(200, ReactionNotesAnswer{})
	scoped.POST("/notifications/reactions", s.SetReactionNotes).Reads(SetReactionNotesInput{}).Returns(204, nil).Problems(400)
	scoped.PUT("/notifications/quiet", s.SetQuietHours).Reads(Quiet{}).Returns(204, nil).Problems(400)
	scoped.POST("/notifications/snooze", s.SnoozeNotifications).Reads(SnoozeNotificationsInput{}).Returns(204, nil).Problems(400)
	scoped.GET("/notifications/live", s.LiveChanges).Returns(200, queries.LiveChangeSettingsRow{})
	scoped.POST("/notifications/live", s.SetLiveChanges).Reads(SetLiveChangesInput{}).Returns(204, nil).Problems(400)
	scoped.POST("/integrations/delivery", middleware.Need("integrations.manage"), s.SetDelivery).Reads(SetDeliveryInput{}).Returns(204, nil).Problems(400)
}
