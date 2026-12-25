package inbox

import (
	"kam/internal/core/app"
	"kam/internal/core/base"
	"kam/internal/core/inbox/queries"

	"github.com/gin-gonic/gin"
)

// ReminderInbox is the runs of the caller's own reminders, which the inbox shows beside the changes to work.
func (s Handlers) ReminderInbox(c *gin.Context) {
	before, ok := base.NumberCursor(c)
	if !ok {
		return
	}
	rows, err := s.Queries.ReminderEntries(c.Request.Context(), queries.ReminderEntriesParams{Actor: base.Me(c).ID, Before: before, Unread: c.Query("unread") == "1"})
	if err != nil {
		base.Fail(c, err)
		return
	}
	lowest := int64(0)
	if len(rows) > 0 {
		lowest = rows[len(rows)-1].ID
	}
	base.List(c, rows, base.NextNumber(len(rows) == 100, lowest))
}

func (s Handlers) SetReminderSeen(c *gin.Context) {
	var input SetInboxSeenInput
	if !base.Bind(c, &input) {
		return
	}
	me := base.Me(c)
	n, err := s.Queries.ReadReminderEntries(c.Request.Context(), queries.ReadReminderEntriesParams{Actor: me.ID, Ids: input.IDs, Seen: *input.Seen})
	if err != nil {
		base.Fail(c, err)
		return
	}
	if n == 0 {
		base.Problem(c, base.NotFound, "")
		return
	}
	s.Announce(c.Request.Context(), app.PersonChannel(me.ID))
	c.Status(204)
}

func (s Handlers) ReadAllReminders(c *gin.Context) {
	me := base.Me(c)
	if err := s.Queries.ReadAllReminderEntries(c.Request.Context(), me.ID); err != nil {
		base.Fail(c, err)
		return
	}
	s.Announce(c.Request.Context(), app.PersonChannel(me.ID))
	c.Status(204)
}
