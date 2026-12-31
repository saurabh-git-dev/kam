package inbox

import (
	"kam/internal/core/base"
	"kam/internal/core/inbox/queries"
	"kam/internal/core/spec"
)

func (s Handlers) Routes(scoped *spec.Group) {
	scoped.GET("/notifications/read/events", s.ReadStream).Raw(200, "text/event-stream")
	scoped.GET("/inbox/entries", s.Entries).Query(EntriesQuery{}).Returns(200, base.Page[Entry]{}).Problems(400)
	scoped.GET("/inbox/unread", s.Unread).Returns(200, UnreadAnswer{})
	scoped.POST("/inbox/entries/seen", s.SetEntriesSeen).Reads(SetEntriesSeenInput{}).Returns(204, nil).Problems(400, 404, 422)
	scoped.POST("/inbox/entries/read-all", s.ReadAllEntries).Returns(204, nil)
	scoped.GET("/my-work", s.MyWork).Returns(200, base.Page[queries.MyWorkRow]{})
	// What each kind adds to an entry, for clients to read its detail by.
	scoped.Describe(s.Inbox.Details()...)
	// Pilot's engine has an Entry too; the client knows this one by its own name whichever registers first.
	scoped.Named(Entry{}, "InboxEntry")
	scoped.Named(base.Page[Entry]{}, "PageOfInboxEntry")
}
