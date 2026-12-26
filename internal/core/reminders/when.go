package reminders

import (
	"fmt"
	"math"
	"time"
)

// How a reminder's times are said to people: the clock where they are and how far it is from now, such as
// "12:53 (in 2 min)", so a time is never a bare timestamp to work out.

// When is a moment as its clock and its distance: "12:53 (in 2 min)", "tomorrow at 09:00 (in 20 h)".
func When(at, now time.Time, zone *time.Location) string {
	return Clock(at, now, zone) + " (" + Distance(at, now) + ")"
}

// Clock says a moment in the zone, with its day when that is not today: "12:53", "tomorrow at 09:00",
// "Mon 4 Jan at 09:00".
func Clock(at, now time.Time, zone *time.Location) string {
	day := Day(at, now, zone)
	if day == "today" {
		return at.In(zone).Format("15:04")
	}
	return day + " at " + at.In(zone).Format("15:04")
}

// Day names the moment's day in the zone, as near words when it is close: today, tomorrow, yesterday, a weekday
// within the week, else the date.
func Day(at, now time.Time, zone *time.Location) string {
	at, now = at.In(zone), now.In(zone)
	days := dayNumber(at) - dayNumber(now)
	switch {
	case days == 0:
		return "today"
	case days == 1:
		return "tomorrow"
	case days == -1:
		return "yesterday"
	case days > 1 && days < 7:
		return at.Format("Mon")
	case at.Year() != now.Year():
		return at.Format("Mon 2 Jan 2006")
	}
	return at.Format("Mon 2 Jan")
}

func dayNumber(t time.Time) int {
	return int(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

// Distance says how far a moment is from now, rounded to what a person counts in: "in 2 min", "3 h ago",
// "in 4 days", or "now" within a minute.
func Distance(at, now time.Time) string {
	gap := at.Sub(now)
	ahead := gap > 0
	gap = gap.Abs()
	var span string
	switch {
	case gap < time.Minute:
		return "now"
	case gap < time.Hour:
		span = fmt.Sprintf("%d min", int(math.Round(gap.Minutes())))
	case gap < 48*time.Hour:
		span = fmt.Sprintf("%d h", int(math.Round(gap.Hours())))
	default:
		span = fmt.Sprintf("%d days", int(math.Round(gap.Hours()/24)))
	}
	if span == "60 min" {
		span = "1 h"
	}
	if ahead {
		return "in " + span
	}
	return span + " ago"
}

// Repeat says how often it runs: "one-time", or the schedule in words.
func (s Schedule) Repeat() string {
	if s.Kind == "once" {
		return "one-time"
	}
	return s.Words()
}
