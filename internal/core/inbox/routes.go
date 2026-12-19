package inbox

import (
	"kam/internal/core/base"
	"kam/internal/core/inbox/queries"
	"kam/internal/core/spec"
)

// Routes are the inbox and the work of the person who is signed in.
func (s Handlers) Routes(scoped *spec.Group) {
	scoped.GET("/notifications/read/events", s.ReadStream).Raw(200, "text/event-stream")
	scoped.GET("/inbox", s.Inbox).Query(base.Paging{}).Returns(200, base.Page[queries.ListInboxRow]{})
	scoped.POST("/inbox/:id/read", s.ReadInbox).Returns(204, nil).Problems(400, 404)
	scoped.POST("/inbox/seen", s.SetInboxSeen).Reads(SetInboxSeenInput{}).Returns(204, nil).Problems(400, 404)
	scoped.GET("/my-work", s.MyWork).Returns(200, base.Page[queries.MyWorkRow]{})
}
