package inbox

import (
	"strconv"

	"kam/internal/core/app"
	"kam/internal/core/base"
	"kam/internal/core/inbox/queries"

	"github.com/gin-gonic/gin"
)

func (s Handlers) Inbox(c *gin.Context) {
	p := base.Me(c)
	before, ok := base.NumberCursor(c)
	if !ok {
		return
	}
	rows, err := s.Queries.ListInbox(c.Request.Context(), queries.ListInboxParams{Actor: p.ID, Before: before, Unread: c.Query("unread") == "1"})
	if err != nil {
		base.Fail(c, err)
		return
	}
	// A page holds 100 entries, newest first; the next one starts below the lowest id shown.
	lowest := int64(0)
	for _, row := range rows {
		if lowest == 0 || row.ActivityID < lowest {
			lowest = row.ActivityID
		}
	}
	base.List(c, rows, base.NextNumber(len(rows) == 100, lowest))
}

func (s Handlers) ReadInbox(c *gin.Context) {
	p := base.Me(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	s.updateSeen(c, p, []int64{id}, true)
}

// ReadAllInbox marks every unread entry as read, also those on pages the web app has not loaded.
func (s Handlers) ReadAllInbox(c *gin.Context) {
	p := base.Me(c)
	if _, err := s.Queries.ReadAllInbox(c.Request.Context(), p.ID); err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	s.Announce(c.Request.Context(), app.PersonChannel(p.ID))
	c.Status(204)
}

func (s Handlers) SetInboxSeen(c *gin.Context) {
	var input SetInboxSeenInput
	if !base.Bind(c, &input) {
		return
	}
	s.updateSeen(c, base.Me(c), input.IDs, *input.Seen)
}

func (s Handlers) updateSeen(c *gin.Context, p app.Person, ids []int64, seen bool) {
	n, err := s.Queries.ReadInbox(c.Request.Context(), queries.ReadInboxParams{Actor: p.ID, Ids: ids, Seen: seen})
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	if n == 0 {
		base.Problem(c, base.NotFound, "")
		return
	}
	s.Announce(c.Request.Context(), app.PersonChannel(p.ID))
	c.Status(204)
}

func (s Handlers) MyWork(c *gin.Context) {
	person := base.Me(c)
	rows, err := s.Queries.MyWork(c.Request.Context(), person.ID)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	base.List(c, rows, "")
}

type InboxQuery struct {
	base.Paging
	Unread string `json:"unread,omitempty" enum:"1" doc:"1 for unread entries only."`
}

type SetInboxSeenInput struct {
	IDs  []int64 `json:"ids" check:"required,max=100"`
	Seen *bool   `json:"seen" check:"required"`
}
