package reminders

import (
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"kam/internal/core/app"
	"kam/internal/core/base"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handlers struct {
	base.Controller
	Service Service
}

func NewHandlers(b base.Controller, service Service) Handlers {
	return Handlers{Controller: b, Service: service}
}

type ListQuery struct {
	Removed string `json:"removed,omitempty" enum:"1" doc:"1 for the reminders deleted in the last 90 days."`
}

type RunsQuery struct {
	base.Paging
}

// ReminderInput is a new reminder.
type ReminderInput struct {
	Kind     string   `json:"kind" enum:"note,pilot"`
	Title    string   `json:"title" check:"max=400"`
	Body     string   `json:"body" check:"max=20000" doc:"The note's Markdown, or what Pilot should do."`
	Projects []string `json:"projects,omitempty" check:"max=100" doc:"Keys of the projects a Pilot reminder looks at; none is every project you can open."`
	Schedule Schedule `json:"schedule"`
	TimeZone string   `json:"timeZone,omitempty" check:"max=64" doc:"Its own time zone; leave it out to follow yours."`
	EndsOn   string   `json:"endsOn,omitempty" check:"max=10" doc:"The last date it runs."`
	Channels []string `json:"channels,omitempty" check:"max=20" doc:"Where it goes besides the inbox."`
	Paused   bool     `json:"paused,omitempty"`
}

// ReminderChange changes a reminder; a field left out stays as it is.
type ReminderChange struct {
	Title    *string   `json:"title,omitempty" check:"max=400"`
	Body     *string   `json:"body,omitempty" check:"max=20000"`
	Projects *[]string `json:"projects,omitempty" check:"max=100"`
	Schedule *Schedule `json:"schedule,omitempty"`
	TimeZone *string   `json:"timeZone,omitempty" check:"max=64"`
	EndsOn   *string   `json:"endsOn,omitempty" check:"max=10" doc:"Empty for none."`
	Channels *[]string `json:"channels,omitempty" check:"max=20"`
	Paused   *bool     `json:"paused,omitempty"`
	OnlyMe   bool      `json:"onlyMe,omitempty" doc:"True to stop posting it for everyone where it was asked for; it goes to you alone. A place is set only where it was asked for."`
}

type PreviewInput struct {
	Schedule Schedule `json:"schedule"`
	TimeZone string   `json:"timeZone,omitempty" check:"max=64"`
	EndsOn   string   `json:"endsOn,omitempty" check:"max=10"`
}

func (s Handlers) ListReminders(c *gin.Context) {
	list, err := s.Service.List(c.Request.Context(), base.Me(c).ID, c.Query("removed") == "1")
	if err != nil {
		base.Fail(c, err)
		return
	}
	base.List(c, list, "")
}

func (s Handlers) ReminderChannels(c *gin.Context) {
	list, err := s.Service.Channels(c.Request.Context(), base.Me(c).ID)
	if err != nil {
		base.Fail(c, err)
		return
	}
	base.List(c, list, "")
}

type SnoozeInput struct {
	For string `json:"for" enum:"10m,1h,3h,tomorrow" doc:"How long: 10 minutes, 1 or 3 hours, or until 09:00 tomorrow in the reminder's time zone."`
}

type Snoozed struct {
	Until time.Time `json:"until"`
}

// SnoozeRun takes one of the person's reminder runs out of the inbox until later, when it comes back unread.
func (s Handlers) SnoozeRun(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("run"), 10, 64)
	if err != nil {
		base.Problem(c, base.NotFound, "")
		return
	}
	var in SnoozeInput
	if problems, ok := base.Read(c, &in, 1024); !ok || base.Refuse(c, problems...) {
		return
	}
	me := base.Me(c).ID
	until, err := s.Service.SnoozeRun(c.Request.Context(), me, id, in.For)
	if !answered(c, err) {
		s.Announce(c.Request.Context(), app.PersonChannel(me))
		c.JSON(200, Snoozed{Until: until})
	}
}

func (s Handlers) AddReminder(c *gin.Context) {
	var in ReminderInput
	if problems, ok := base.Read(c, &in, 64<<10); !ok || base.Refuse(c, problems...) {
		return
	}
	via := ""
	if app := base.Me(c).App; app != "" {
		via = "app:" + app
	}
	r, err := s.Service.Create(c.Request.Context(), base.Me(c).ID, Input{Kind: in.Kind, Title: in.Title, Body: in.Body, Projects: in.Projects,
		Schedule: in.Schedule, TimeZone: in.TimeZone, EndsOn: in.EndsOn, Channels: in.Channels, Paused: in.Paused, Via: via})
	if answered(c, err) {
		return
	}
	base.Created(c, "/api/v1/reminders/"+r.ID.String(), r)
}

func (s Handlers) ShowReminder(c *gin.Context) {
	id, ok := reminderID(c)
	if !ok {
		return
	}
	r, err := s.Service.Get(c.Request.Context(), base.Me(c).ID, id)
	if !answered(c, err) {
		c.JSON(200, r)
	}
}

func (s Handlers) ChangeReminder(c *gin.Context) {
	id, ok := reminderID(c)
	if !ok {
		return
	}
	var in ReminderChange
	if problems, ok := base.Read(c, &in, 64<<10); !ok || base.Refuse(c, problems...) {
		return
	}
	ch := Change{Title: in.Title, Body: in.Body, Projects: in.Projects,
		Schedule: in.Schedule, TimeZone: in.TimeZone, EndsOn: in.EndsOn, Channels: in.Channels, Paused: in.Paused}
	if in.OnlyMe {
		ch.Places = &map[string]json.RawMessage{}
	}
	r, err := s.Service.Edit(c.Request.Context(), base.Me(c).ID, id, ch)
	if !answered(c, err) {
		c.JSON(200, r)
	}
}

func (s Handlers) RemoveReminder(c *gin.Context) {
	id, ok := reminderID(c)
	if !ok {
		return
	}
	r, err := s.Service.Remove(c.Request.Context(), base.Me(c).ID, id)
	if !answered(c, err) {
		c.JSON(200, r)
	}
}

func (s Handlers) RestoreReminder(c *gin.Context) {
	id, ok := reminderID(c)
	if !ok {
		return
	}
	r, err := s.Service.Restore(c.Request.Context(), base.Me(c).ID, id)
	if !answered(c, err) {
		c.JSON(200, r)
	}
}

func (s Handlers) RunReminder(c *gin.Context) {
	id, ok := reminderID(c)
	if !ok {
		return
	}
	r, err := s.Service.RunNow(c.Request.Context(), base.Me(c).ID, id)
	if !answered(c, err) {
		s.Announce(c.Request.Context(), app.PersonChannel(base.Me(c).ID))
		c.JSON(200, r)
	}
}

func (s Handlers) ReminderRuns(c *gin.Context) {
	id, ok := reminderID(c)
	if !ok {
		return
	}
	before, ok := base.NumberCursor(c)
	if !ok {
		return
	}
	runs, err := s.Service.Runs(c.Request.Context(), base.Me(c).ID, id, before)
	if answered(c, err) {
		return
	}
	lowest := int64(0)
	if len(runs) > 0 {
		lowest = runs[len(runs)-1].ID
	}
	base.List(c, runs, base.NextNumber(len(runs) == 50, lowest))
}

func (s Handlers) PreviewReminder(c *gin.Context) {
	var in PreviewInput
	if problems, ok := base.Read(c, &in, 16<<10); !ok || base.Refuse(c, problems...) {
		return
	}
	p, err := s.Service.Preview(c.Request.Context(), base.Me(c).ID, in.Schedule, in.TimeZone, in.EndsOn)
	if !answered(c, err) {
		c.JSON(200, p)
	}
}

func reminderID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("reminder"))
	if err != nil {
		base.Problem(c, base.NotFound, "")
	}
	return id, err == nil
}

// answered answers an error of the service, and says whether there was one.
func answered(c *gin.Context, err error) bool {
	var refusal Refusal
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrNotFound):
		base.Problem(c, base.NotFound, "")
	case errors.As(err, &refusal):
		base.Refuse(c, base.FieldError{Pointer: "#/" + refusal.Field, Detail: refusal.Detail})
	default:
		base.Fail(c, err)
	}
	return true
}
