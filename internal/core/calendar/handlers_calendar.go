package calendar

import (
	"errors"
	"log"
	"net/url"
	"strconv"
	"strings"
	"time"

	"kam/internal/core/base"
	"kam/internal/core/calendar/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// CalendarPath is read by calendar programs. They cannot sign in, so the secret is part of the address.
const CalendarPath = "/api/calendar/"

// CalendarLink says whether the person has a link. The link itself is shown only once, when it is made.
func (s Handlers) CalendarLink(c *gin.Context) {
	ctx := c.Request.Context()
	settings, err := s.App.Shared().InstanceSettings(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	link, err := s.Queries.CalendarLink(ctx, base.Me(c).ID)
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(200, CalendarLinkAnswer{On: settings.CalendarLinks})
		return
	}
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	c.JSON(200, CalendarLinkAnswer{On: settings.CalendarLinks, Link: &CalendarLinkDates{CreatedAt: link.CreatedAt, UsedAt: link.UsedAt}})
}

// NewCalendarLink makes a link. An earlier one stops working.
func (s Handlers) NewCalendarLink(c *gin.Context) {
	ctx := c.Request.Context()
	settings, err := s.App.Shared().InstanceSettings(ctx)
	if err != nil {
		base.SettingsError(c, err)
		return
	}
	if !settings.CalendarLinks {
		base.SettingsRefusal(c, "Calendar links are switched off in this "+product.Name+".")
		return
	}
	token := support.Token()
	if err := s.Queries.SetCalendarLink(ctx, queries.SetCalendarLinkParams{Person: base.Me(c).ID, TokenHash: support.Digest(token)}); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.JSON(200, NewCalendarLinkAnswer{URL: s.Origin + CalendarPath + token + ".ics"})
}

func (s Handlers) RemoveCalendarLink(c *gin.Context) {
	if err := s.Queries.RemoveCalendarLink(c.Request.Context(), base.Me(c).ID); err != nil {
		base.SettingsError(c, err)
		return
	}
	c.Status(204)
}

// Calendar answers a calendar program with what the person of this link may see now.
func (s Handlers) Calendar(c *gin.Context) {
	ctx := c.Request.Context()
	fail := func(err error) {
		log.Printf("A calendar could not be written: %v", err)
		base.Problem(c, base.Internal, "")
	}
	person, err := s.Queries.CalendarPerson(ctx, support.Digest(strings.TrimSuffix(c.Param("token"), ".ics")))
	if errors.Is(err, pgx.ErrNoRows) {
		base.Problem(c, base.NotFound, "")
		return
	}
	if err != nil {
		fail(err)
		return
	}
	items, err := s.Queries.CalendarItems(ctx, person)
	if err != nil {
		fail(err)
		return
	}
	cycles, err := s.Queries.CalendarCycles(ctx, person)
	if err != nil {
		fail(err)
		return
	}
	events := make([]Event, 0, len(items)+len(cycles))
	for _, one := range items {
		key := one.ProjectKey + "-" + strconv.Itoa(int(one.Number))
		about := one.ProjectName + " · " + one.State
		if one.Priority != "none" {
			about += " · " + one.Priority
		}
		events = append(events, Event{ID: "item-" + one.ID.String() + "@" + product.Name, Title: key + " " + one.Title, About: about,
			URL: s.Origin + "/projects/" + one.ProjectKey + "?item=" + key, First: one.DueDate.Time, Last: one.DueDate.Time})
	}
	for _, one := range cycles {
		events = append(events, Event{ID: "cycle-" + one.ID.String() + "@" + product.Name, Title: one.ProjectKey + ": " + one.Name, About: "Cycle of " + one.ProjectName,
			URL: s.Origin + "/projects/" + url.PathEscape(one.ProjectKey), First: one.StartsOn.Time, Last: one.EndsOn.Time})
	}
	c.Header("Content-Disposition", `inline; filename="`+product.Name+`.ics"`)
	c.Data(200, "text/calendar; charset=utf-8", []byte(Write(product.Name, time.Now(), events)))
}

// CalendarLinkDates says when someone's calendar link was made and last read.
type CalendarLinkDates struct {
	CreatedAt pgtype.Timestamptz `json:"createdAt"`
	UsedAt    pgtype.Timestamptz `json:"usedAt"`
}

// CalendarLinkAnswer says whether calendar links are on here, and about someone's link when they have one.
type CalendarLinkAnswer struct {
	Link *CalendarLinkDates `json:"link"`
	On   bool               `json:"on"`
}

// NewCalendarLinkAnswer is what NewCalendarLink answers.
type NewCalendarLinkAnswer struct {
	URL string `json:"url"`
}
