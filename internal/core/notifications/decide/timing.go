package decide

import (
	"slices"
	"time"

	"kam/internal/contracts/points/notification"
)

const day = 24 * time.Hour

// Zone is the time zone the rules read a person's day in: their own, or UTC when they have none or it is unknown.
func Zone(name string) *time.Location {
	if name == "" {
		return time.UTC
	}
	zone, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return zone
}

// NextBundle is when a bundle of so many minutes closes: bundles start at midnight of the person's day.
func NextBundle(now time.Time, zone *time.Location, minutes int) time.Time {
	midnight := inZone(wallClock(now, zone).Truncate(day), zone)
	stride := time.Duration(minutes) * time.Minute
	return midnight.Add(now.Sub(midnight)/stride*stride + stride)
}

// NextDigest is the next moment of a digest after now, in the person's time zone: daily at At, weekly on Day (0 is
// Sunday) at At, monthly on Day at At, on the month's last day when it has fewer days or Day is nil. False when the
// digest has no time.
func NextDigest(now time.Time, zone *time.Location, schedule string, weekday *int, at *time.Duration) (time.Time, bool) {
	if at == nil {
		return time.Time{}, false
	}
	wall := wallClock(now, zone)
	var next time.Time
	switch schedule {
	case notification.EveryDay:
		next = bin(wall, day, time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC).Add(*at))
	case notification.EveryWeek:
		if weekday == nil {
			return time.Time{}, false
		}
		next = bin(wall, 7*day, time.Date(2000, 1, 2+*weekday, 0, 0, 0, 0, time.UTC).Add(*at))
	case notification.EveryMonth:
		next = nextMonthly(wall, weekday, *at)
	default:
		return time.Time{}, false
	}
	return inZone(next, zone), true
}

// bin is date_bin(stride, wall, origin) plus one stride: the next moment of the series strictly after wall.
func bin(wall time.Time, stride time.Duration, origin time.Time) time.Time {
	return origin.Add(wall.Sub(origin)/stride*stride + stride)
}

func nextMonthly(wall time.Time, monthDay *int, at time.Duration) time.Time {
	first := time.Date(wall.Year(), wall.Month(), 1, 0, 0, 0, 0, time.UTC)
	for _, m := range []time.Time{first, first.AddDate(0, 1, 0)} {
		d := m.AddDate(0, 1, -1).Day()
		if monthDay != nil {
			d = min(*monthDay, d)
		}
		if t := m.AddDate(0, 0, d-1).Add(at); t.After(wall) {
			return t
		}
	}
	panic("unreachable: next month's day is after now")
}

// wallClock is the person's clock time at now, kept in UTC so that days and weeks are always as long.
func wallClock(now time.Time, zone *time.Location) time.Time {
	l := now.In(zone)
	return time.Date(l.Year(), l.Month(), l.Day(), l.Hour(), l.Minute(), l.Second(), l.Nanosecond(), time.UTC)
}

// inZone is the moment of a clock time in the zone, as Postgres's AT TIME ZONE reads it: a time that comes twice, when
// clocks go back, is the later one, and a time that never comes, when they go forward, is read at the offset before.
// Both take the later of the two moments the offsets around it give; time.Date leaves the choice open.
func inZone(wall time.Time, zone *time.Location) time.Time {
	var valid, either time.Time
	for _, around := range []time.Time{wall.Add(-day), wall.Add(day)} {
		_, offset := around.In(zone).Zone()
		at := wall.Add(-time.Duration(offset) * time.Second).In(zone)
		either = maxTime(either, at)
		if _, real := at.Zone(); real == offset {
			valid = maxTime(valid, at)
		}
	}
	if valid.IsZero() {
		return either
	}
	return valid
}

// Quiet is a row of quiet_hours: a nightly window on chosen weekdays (0 is Sunday) that ends the next day when End is
// not after Start, and a one-off snooze.
type Quiet struct {
	Enabled       bool
	Days          []int
	Start, End    time.Duration
	UrgentThrough bool
	SnoozedUntil  *time.Time
}

// QuietUntil is when quiet hours or a snooze that cover at end; false when none does. An urgent item breaks through
// both when the person lets it.
func QuietUntil(q *Quiet, priority string, at time.Time, zone *time.Location) (time.Time, bool) {
	if q == nil || q.UrgentThrough && priority == "urgent" {
		return time.Time{}, false
	}
	var until time.Time
	if q.SnoozedUntil != nil && q.SnoozedUntil.After(at) {
		until = *q.SnoozedUntil
	}
	if q.Enabled {
		today := wallClock(at, zone).Truncate(day)
		for _, d := range []time.Time{today.AddDate(0, 0, -1), today} {
			if !slices.Contains(q.Days, int(d.Weekday())) {
				continue
			}
			end := d.Add(q.End)
			if q.End <= q.Start {
				end = end.Add(day)
			}
			start, finish := inZone(d.Add(q.Start), zone), inZone(end, zone)
			if !at.Before(start) && at.Before(finish) && finish.After(until) {
				until = finish
			}
		}
	}
	return until, !until.IsZero()
}

// Delivery is when a notice goes out in a channel, and the batch it is part of.
type Delivery struct {
	Due, BatchStarted time.Time
}

// Schedule is when a notice goes out in a channel that does not keep it, by the rule that took it. A digest goes at its
// moment whatever the quiet hours; a bundle closes on time but not before the quiet ends; what goes right away waits
// for the quiet to end, or gathers with the batch that started at gathering (nil: a new batch). Then the others of that
// batch move to the same Due.
func Schedule(c Channel, r Rule, quiet *time.Time, gathering *time.Time, now time.Time, zone *time.Location) (Delivery, bool) {
	if r.Schedule != notification.EveryMinute {
		due, ok := NextDigest(now, zone, r.Schedule, r.Day, r.At)
		return Delivery{Due: due, BatchStarted: now}, ok
	}
	if c.Timing.LeastMinutes > 0 || minutes(r.Minutes) > 0 {
		due := NextBundle(now, zone, max(minutes(r.Minutes), c.Timing.LeastMinutes, 15))
		if quiet != nil && quiet.After(due) {
			due = *quiet
		}
		return Delivery{Due: due, BatchStarted: now}, true
	}
	if quiet != nil {
		return Delivery{Due: *quiet, BatchStarted: now}, true
	}
	started := now
	if gathering != nil {
		started = *gathering
	}
	// Even a channel that gathers nothing waits a little, so that a burst of changes goes out together.
	due := minTime(started.Add(time.Minute), maxTime(now.Add(10*time.Second), started.Add(c.Timing.Gather)))
	return Delivery{Due: due, BatchStarted: started}, true
}

// Held is when a notice that waits to go out right away or in a bundle goes, after the person's quiet hours changed:
// when its rule says, but not later than it was due, and held to the end of the quiet hours that cover it now.
func Held(c Channel, ruleMinutes *int, due time.Time, quiet *time.Time, now time.Time, zone *time.Location) time.Time {
	next := now.Add(20 * time.Second)
	if c.Timing.LeastMinutes > 0 || minutes(ruleMinutes) > 0 {
		next = NextBundle(now, zone, max(minutes(ruleMinutes), c.Timing.LeastMinutes, 15))
	}
	next = minTime(due, next)
	if quiet != nil {
		next = maxTime(next, *quiet)
	}
	return next
}

// Pending is a delivery that waits to go out.
type Pending struct {
	Schedule string
	Minutes  *int
	Attempts int
	Due      time.Time
	SameItem bool
}

// JoinsBatch tells whether a new notice sent right away gathers with a pending one: both right away, not tried yet, due
// within the minute, and of the same item when the channel bundles each item apart.
func JoinsBatch(c Channel, p Pending, now time.Time) bool {
	return p.Schedule == notification.EveryMinute && p.Minutes != nil && *p.Minutes == 0 && p.Attempts == 0 &&
		p.Due.After(now) && !p.Due.After(now.Add(time.Minute)) && (c.Timing.Bundle != notification.Item || p.SameItem)
}

// ShownAt is when an inbox entry shows, by the minutes of the inbox rule that took it: false when no rule did, now
// when it goes right away, else when its bundle closes. A reaction shows at once.
func ShownAt(ruleMinutes *int, reaction bool, now time.Time, zone *time.Location) (time.Time, bool) {
	switch {
	case reaction:
		return now, true
	case ruleMinutes == nil:
		return time.Time{}, false
	case *ruleMinutes == 0:
		return now, true
	}
	return NextBundle(now, zone, *ruleMinutes), true
}

// Queue is when a change to a person enters the inbox. A comment, mention, assignment or reaction is ready at once. Anything
// else gathers with what waits for the person on the same item, from the earliest of since (carried from a change
// this one goes on with) and waiting (the earliest start of what waits): two minutes from that start, or 20 seconds
// from now if that comes first. What waits on the item moves to the same ready time.
func Queue(kind string, since, waiting *time.Time, now time.Time) (start, ready time.Time) {
	if AtOnce(kind) {
		return now, now
	}
	start = now
	for _, t := range []*time.Time{since, waiting} {
		if t != nil && t.Before(start) {
			start = *t
		}
	}
	return start, minTime(start.Add(2*time.Minute), now.Add(20*time.Second))
}

// AtOnce tells whether a change of this kind enters the inbox at once, rather than gathering with others.
func AtOnce(kind string) bool {
	return kind == "comment" || kind == "mention" || kind == "assignment" || kind == "reaction"
}

// ReminderKind is the reminder an assignee gets for a due date on their today: overdue up to three days past it,
// due soon the day before and on the day, else none.
func ReminderKind(due, today time.Time) (string, bool) {
	switch {
	case due.Before(today.AddDate(0, 0, -3)) || due.After(today.AddDate(0, 0, 1)):
		return "", false
	case due.Before(today):
		return "overdue", true
	}
	return "due soon", true
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

// WallClock is the person's clock time at now, kept in UTC, as the rules read it.
func WallClock(now time.Time, zone *time.Location) time.Time { return wallClock(now, zone) }

// InZone is the moment of a clock time in the zone, as the rules read it.
func InZone(wall time.Time, zone *time.Location) time.Time { return inZone(wall, zone) }
