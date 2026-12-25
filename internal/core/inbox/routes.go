package inbox

import (
	"kam/internal/core/base"
	"kam/internal/core/inbox/queries"
	"kam/internal/core/middleware"
	"kam/internal/core/spec"
)

func (s Handlers) Routes(scoped *spec.Group) {
	scoped.GET("/notifications/read/events", s.ReadStream).Raw(200, "text/event-stream")
	scoped.GET("/inbox", s.Inbox).Query(InboxQuery{}).Returns(200, base.Page[queries.ListInboxRow]{})
	scoped.POST("/inbox/:id/read", s.ReadInbox).Returns(204, nil).Problems(400, 404)
	scoped.POST("/inbox/read-all", s.ReadAllInbox).Returns(204, nil)
	scoped.POST("/inbox/seen", s.SetInboxSeen).Reads(SetInboxSeenInput{}).Returns(204, nil).Problems(400, 404)
	scoped.GET("/inbox/reminders", middleware.Need("reminders.read"), s.ReminderInbox).Query(InboxQuery{}).Returns(200, base.Page[queries.ReminderEntriesRow]{})
	scoped.POST("/inbox/reminders/seen", middleware.Need("reminders.read"), s.SetReminderSeen).Reads(SetInboxSeenInput{}).Returns(204, nil).Problems(400, 404)
	scoped.POST("/inbox/reminders/read-all", middleware.Need("reminders.read"), s.ReadAllReminders).Returns(204, nil)
	scoped.GET("/my-work", s.MyWork).Returns(200, base.Page[queries.MyWorkRow]{})
}
