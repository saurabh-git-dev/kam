package inbox

import (
	"errors"
	"strconv"

	"kam/internal/core/app"
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
)

// kinds are the kinds of entry the caller reads: all of them for the person, and for an app the ones it was allowed.
func (s Handlers) kinds(c *gin.Context) []string {
	me := base.Me(c)
	return s.Inbox.Kinds(!me.Web, me.Rights)
}

// Entries is one page of the caller's inbox, every kind together, newest first.
func (s Handlers) Entries(c *gin.Context) {
	limit := PageSize
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 || n > PageSize {
			base.Problem(c, base.BadRequest, "limit is 1 to 100.")
			return
		}
		limit = n
	}
	page := Page{Kinds: s.kinds(c), Cursor: c.Query(base.CursorParam), Unread: c.Query("unread") == "1", Limit: limit}
	entries, next, err := s.Inbox.List(c.Request.Context(), base.Me(c).ID, page)
	if errors.Is(err, ErrBadCursor) {
		base.Problem(c, base.BadRequest, err.Error())
		return
	}
	if err != nil {
		base.Fail(c, err)
		return
	}
	base.List(c, entries, next)
}

// Unread is how many entries of the caller's inbox are unread, of every kind.
func (s Handlers) Unread(c *gin.Context) {
	n, err := s.Inbox.Unread(c.Request.Context(), base.Me(c).ID, s.kinds(c))
	if err != nil {
		base.Fail(c, err)
		return
	}
	c.JSON(200, UnreadAnswer{Unread: n})
}

// SetEntriesSeen marks entries of the caller's inbox read or unread.
func (s Handlers) SetEntriesSeen(c *gin.Context) {
	var input SetEntriesSeenInput
	if !base.Bind(c, &input) {
		return
	}
	me := base.Me(c)
	n, err := s.Inbox.SetSeen(c.Request.Context(), me.ID, s.kinds(c), input.IDs, *input.Seen)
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

// ReadAllEntries marks every unread entry read, also those on pages not loaded.
func (s Handlers) ReadAllEntries(c *gin.Context) {
	me := base.Me(c)
	if err := s.Inbox.ReadAll(c.Request.Context(), me.ID, s.kinds(c)); err != nil {
		base.Fail(c, err)
		return
	}
	s.Announce(c.Request.Context(), app.PersonChannel(me.ID))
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

type EntriesQuery struct {
	base.Paging
	Unread string `json:"unread,omitempty" enum:"1" doc:"1 for unread entries only."`
	Limit  int    `json:"limit,omitempty" doc:"How many entries, 1 to 100. 100 when left out."`
}

type UnreadAnswer struct {
	Unread int64 `json:"unread"`
}

type SetEntriesSeenInput struct {
	IDs  []int64 `json:"ids" check:"required,min=1,max=100"`
	Seen *bool   `json:"seen" check:"required"`
}
