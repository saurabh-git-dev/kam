package decide

import (
	"testing"
	"time"
	_ "time/tzdata"

	"kam/internal/contracts/points/notification"
)

// The fixed clock: Tuesday 22 December 2026, 15:07 UTC, which is 20:37 in Kolkata and 10:07 in New York.
var now = time.Date(2026, 12, 22, 15, 7, 0, 0, time.UTC)

func zone(name string) *time.Location {
	z, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return z
}

var (
	kolkata = zone("Asia/Kolkata")
	newYork = zone("America/New_York")
)

func ptr[T any](v T) *T { return &v }

func clock(h, m int) time.Duration { return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute }

func utc(month time.Month, d, h, m int) time.Time {
	return time.Date(2026, month, d, h, m, 0, 0, time.UTC)
}

func TestZone(t *testing.T) {
	for name, want := range map[string]*time.Location{"": time.UTC, "Nowhere/Else": time.UTC, "Asia/Kolkata": kolkata} {
		if got := Zone(name); got.String() != want.String() {
			t.Errorf("Zone(%q) = %v, want %v", name, got, want)
		}
	}
	if !NextBundle(now, Zone(""), 60).Equal(utc(12, 22, 16, 0)) {
		t.Error("someone with no time zone has UTC days")
	}
}

func TestNextBundle(t *testing.T) {
	for _, one := range []struct {
		name    string
		now     time.Time
		zone    *time.Location
		minutes int
		want    time.Time
	}{
		{"hour in UTC", now, time.UTC, 60, utc(12, 22, 16, 0)},
		{"on the boundary it is the next", utc(12, 22, 15, 0), time.UTC, 60, utc(12, 22, 16, 0)},
		{"quarter in UTC", now, time.UTC, 15, utc(12, 22, 15, 15)},
		{"hours start at Kolkata's midnight", now, kolkata, 60, utc(12, 22, 15, 30)},
		{"quarter in Kolkata", now, kolkata, 15, utc(12, 22, 15, 15)},
		{"a day closes at the next midnight", now, kolkata, 1440, utc(12, 22, 18, 30)},
		{"hours from midnight on the day clocks go forward", time.Date(2027, 3, 14, 12, 0, 0, 0, time.UTC), newYork, 60, time.Date(2027, 3, 14, 13, 0, 0, 0, time.UTC)},
		{"bundles not dividing the day restart at midnight", now, time.UTC, 7 * 60, utc(12, 22, 21, 0)},
	} {
		if got := NextBundle(one.now, one.zone, one.minutes); !got.Equal(one.want) {
			t.Errorf("%s: got %v, want %v", one.name, got.UTC(), one.want)
		}
	}
}

func TestNextDigest(t *testing.T) {
	for _, one := range []struct {
		name     string
		now      time.Time
		zone     *time.Location
		schedule string
		day      *int
		at       *time.Duration
		want     time.Time
	}{
		{"daily, later today", now, time.UTC, notification.EveryDay, nil, ptr(clock(16, 0)), utc(12, 22, 16, 0)},
		{"daily, passed", now, time.UTC, notification.EveryDay, nil, ptr(clock(9, 0)), utc(12, 23, 9, 0)},
		{"daily, at this minute is tomorrow", now, time.UTC, notification.EveryDay, nil, ptr(clock(15, 7)), utc(12, 23, 15, 7)},
		{"daily in Kolkata", now, kolkata, notification.EveryDay, nil, ptr(clock(21, 0)), utc(12, 22, 15, 30)},
		{"daily in New York", now, newYork, notification.EveryDay, nil, ptr(clock(9, 0)), utc(12, 23, 14, 0)},
		{"weekly on Monday", now, time.UTC, notification.EveryWeek, ptr(1), ptr(clock(9, 0)), utc(12, 28, 9, 0)},
		{"weekly today, later", now, time.UTC, notification.EveryWeek, ptr(2), ptr(clock(16, 0)), utc(12, 22, 16, 0)},
		{"weekly today, passed", now, time.UTC, notification.EveryWeek, ptr(2), ptr(clock(9, 0)), utc(12, 29, 9, 0)},
		{"weekly on Sunday", now, time.UTC, notification.EveryWeek, ptr(0), ptr(clock(8, 0)), utc(12, 27, 8, 0)},
		{"monthly later this month", now, time.UTC, notification.EveryMonth, ptr(31), ptr(clock(9, 0)), utc(12, 31, 9, 0)},
		{"monthly passed", now, time.UTC, notification.EveryMonth, ptr(22), ptr(clock(9, 0)), time.Date(2027, 1, 22, 9, 0, 0, 0, time.UTC)},
		{"monthly past the month's end", time.Date(2027, 2, 10, 0, 0, 0, 0, time.UTC), time.UTC, notification.EveryMonth, ptr(31), ptr(clock(9, 0)), time.Date(2027, 2, 28, 9, 0, 0, 0, time.UTC)},
		// As Postgres reads them: a time in the spring gap at the offset before it, one in the autumn overlap as standard time.
		{"daily in the spring gap", time.Date(2027, 3, 13, 12, 0, 0, 0, time.UTC), newYork, notification.EveryDay, nil, ptr(clock(2, 30)), time.Date(2027, 3, 14, 7, 30, 0, 0, time.UTC)},
		{"daily in the autumn overlap", time.Date(2027, 11, 6, 12, 0, 0, 0, time.UTC), newYork, notification.EveryDay, nil, ptr(clock(1, 30)), time.Date(2027, 11, 7, 6, 30, 0, 0, time.UTC)},
		{"monthly with no day is the last", now, time.UTC, notification.EveryMonth, nil, ptr(clock(9, 0)), utc(12, 31, 9, 0)},
	} {
		got, ok := NextDigest(one.now, one.zone, one.schedule, one.day, one.at)
		if !ok || !got.Equal(one.want) {
			t.Errorf("%s: got %v %v, want %v", one.name, got.UTC(), ok, one.want)
		}
	}
	if _, ok := NextDigest(now, time.UTC, notification.EveryDay, nil, nil); ok {
		t.Error("a digest with no time has no moment")
	}
	if _, ok := NextDigest(now, time.UTC, notification.EveryWeek, nil, ptr(clock(9, 0))); ok {
		t.Error("a weekly digest with no day has no moment")
	}
}

func TestQuietUntil(t *testing.T) {
	night := Quiet{Enabled: true, Days: []int{0, 1, 2, 3, 4, 5, 6}, Start: clock(22, 0), End: clock(8, 0), UrgentThrough: true}
	tuesday := night
	tuesday.Days = []int{2}
	office := Quiet{Enabled: true, Days: []int{2}, Start: clock(9, 0), End: clock(17, 0)}
	snoozed := Quiet{SnoozedUntil: ptr(utc(12, 23, 6, 0))}
	nightSnoozed := night
	nightSnoozed.SnoozedUntil = ptr(utc(12, 23, 6, 0))
	for _, one := range []struct {
		name     string
		q        *Quiet
		priority string
		at       time.Time
		want     time.Time
	}{
		{"no row", nil, "", now, time.Time{}},
		{"before the night", &night, "", now, time.Time{}},
		{"in the night", &night, "", utc(12, 22, 17, 0), utc(12, 23, 2, 30)},
		{"in the night's morning", &night, "", utc(12, 23, 1, 0), utc(12, 23, 2, 30)},
		{"at its end it is over", &night, "", utc(12, 23, 2, 30), time.Time{}},
		{"urgent breaks through", &night, "urgent", utc(12, 22, 17, 0), time.Time{}},
		{"a night counts by the day it starts", &tuesday, "", utc(12, 23, 1, 0), utc(12, 23, 2, 30)},
		{"not on other days", &tuesday, "", utc(12, 23, 17, 0), time.Time{}},
		{"a window within the day", &office, "", utc(12, 22, 5, 0), utc(12, 22, 11, 30)},
		{"a snooze, quiet hours off", &snoozed, "", now, utc(12, 23, 6, 0)},
		{"a past snooze", &snoozed, "", utc(12, 23, 7, 0), time.Time{}},
		{"the later of snooze and night", &nightSnoozed, "", utc(12, 22, 17, 0), utc(12, 23, 6, 0)},
		{"urgent breaks through a snooze too", &nightSnoozed, "urgent", now, time.Time{}},
	} {
		got, ok := QuietUntil(one.q, one.priority, one.at, kolkata)
		if ok != !one.want.IsZero() || !got.Equal(one.want) {
			t.Errorf("%s: got %v %v, want %v", one.name, got.UTC(), ok, one.want)
		}
	}
}

var (
	web   = Channel{Kind: "web", Enabled: true, Timing: notification.Timing{Gather: 10 * time.Second, Bundle: notification.All}}
	email = Channel{Kind: "email", Enabled: true, Timing: notification.Timing{LeastMinutes: 15, Bundle: notification.All,
		Digests: []string{notification.EveryDay, notification.EveryWeek, notification.EveryMonth}}}
	chat = Channel{Kind: "chat", Enabled: true, Timing: notification.Timing{Bundle: notification.Item, Digests: []string{notification.EveryDay}}}
)

func TestSchedule(t *testing.T) {
	right := Rule{Schedule: notification.EveryMinute, Minutes: ptr(0)}
	hourly := Rule{Schedule: notification.EveryMinute, Minutes: ptr(60)}
	daily := Rule{Schedule: notification.EveryDay, At: ptr(clock(9, 0))}
	slow := web
	slow.Timing.Gather = 30 * time.Second
	sec := func(s int) time.Time { return now.Add(time.Duration(s) * time.Second) }
	for _, one := range []struct {
		name             string
		c                Channel
		r                Rule
		quiet, gathering *time.Time
		due, batch       time.Time
	}{
		{"bundle", email, hourly, nil, nil, utc(12, 22, 16, 0), now},
		{"the least bundle of the channel", email, right, nil, nil, utc(12, 22, 15, 15), now},
		{"bundle held by quiet hours", email, hourly, ptr(utc(12, 22, 18, 0)), nil, utc(12, 22, 18, 0), now},
		{"quiet hours ending first", email, hourly, ptr(utc(12, 22, 15, 30)), nil, utc(12, 22, 16, 0), now},
		{"digest, whatever the quiet", email, daily, ptr(utc(12, 23, 12, 0)), nil, utc(12, 23, 9, 0), now},
		{"right away waits ten seconds", web, right, nil, nil, sec(10), now},
		{"or as long as the channel gathers", slow, right, nil, nil, sec(30), now},
		{"a channel that gathers nothing waits too", chat, right, nil, nil, sec(10), now},
		{"right away held by quiet hours", web, right, ptr(utc(12, 23, 2, 30)), nil, utc(12, 23, 2, 30), now},
		{"joins a batch", slow, right, nil, ptr(sec(-5)), sec(25), sec(-5)},
		{"a batch waits ten seconds more", slow, right, nil, ptr(sec(-50)), sec(10), sec(-50)},
		{"but a minute at most", slow, right, nil, ptr(sec(-55)), sec(5), sec(-55)},
	} {
		got, ok := Schedule(one.c, one.r, one.quiet, one.gathering, now, time.UTC)
		if !ok || !got.Due.Equal(one.due) || !got.BatchStarted.Equal(one.batch) {
			t.Errorf("%s: got %v from %v, want %v from %v", one.name, got.Due, got.BatchStarted, one.due, one.batch)
		}
	}
}

func TestHeld(t *testing.T) {
	later := now.Add(3 * time.Hour)
	for _, one := range []struct {
		name    string
		c       Channel
		minutes *int
		due     time.Time
		quiet   *time.Time
		want    time.Time
	}{
		{"right away goes soon", web, ptr(0), later, nil, now.Add(20 * time.Second)},
		{"but not later than it was due", web, ptr(0), now.Add(5 * time.Second), nil, now.Add(5 * time.Second)},
		{"a bundle goes when it closes", email, ptr(60), later, nil, utc(12, 22, 16, 0)},
		{"held by quiet hours", web, ptr(0), later, ptr(utc(12, 23, 2, 30)), utc(12, 23, 2, 30)},
	} {
		if got := Held(one.c, one.minutes, one.due, one.quiet, now, time.UTC); !got.Equal(one.want) {
			t.Errorf("%s: got %v, want %v", one.name, got, one.want)
		}
	}
}

func TestJoinsBatch(t *testing.T) {
	soon := Pending{Schedule: notification.EveryMinute, Minutes: ptr(0), Due: now.Add(20 * time.Second)}
	if !JoinsBatch(web, soon, now) {
		t.Error("a pending notice due soon gathers")
	}
	for name, p := range map[string]Pending{
		"tried":           {Schedule: notification.EveryMinute, Minutes: ptr(0), Due: soon.Due, Attempts: 1},
		"due":             {Schedule: notification.EveryMinute, Minutes: ptr(0), Due: now},
		"past the minute": {Schedule: notification.EveryMinute, Minutes: ptr(0), Due: now.Add(61 * time.Second)},
		"bundled":         {Schedule: notification.EveryMinute, Minutes: ptr(60), Due: soon.Due},
		"digest":          {Schedule: notification.EveryDay, Minutes: ptr(0), Due: soon.Due},
	} {
		if JoinsBatch(web, p, now) {
			t.Errorf("%s joins", name)
		}
	}
	if JoinsBatch(chat, soon, now) || !JoinsBatch(chat, Pending{Schedule: notification.EveryMinute, Minutes: ptr(0), Due: soon.Due, SameItem: true}, now) {
		t.Error("a channel that bundles each item gathers only the same item")
	}
}

func TestShownAt(t *testing.T) {
	if got, ok := ShownAt(nil, true, now, time.UTC); !ok || !got.Equal(now) {
		t.Error("a reaction shows at once")
	}
	if _, ok := ShownAt(nil, false, now, time.UTC); ok {
		t.Error("no inbox rule, not shown")
	}
	if got, ok := ShownAt(ptr(0), false, now, time.UTC); !ok || !got.Equal(now) {
		t.Error("right away shows now")
	}
	if got, ok := ShownAt(ptr(30), false, now, kolkata); !ok || !got.Equal(utc(12, 22, 15, 30)) {
		t.Errorf("a bundle shows when it closes: %v", got)
	}
}

func TestQueue(t *testing.T) {
	early := now.Add(-time.Minute)
	earlier := now.Add(-110 * time.Second)
	for _, one := range []struct {
		name           string
		kind           string
		since, waiting *time.Time
		start, ready   time.Time
	}{
		{"a comment is ready", "comment", ptr(early), nil, now, now},
		{"a mention is ready", "mention", nil, nil, now, now},
		{"an assignment is ready", "assignment", nil, nil, now, now},
		{"a reaction is ready", "reaction", nil, ptr(early), now, now},
		{"a change waits twenty seconds", "state", nil, nil, now, now.Add(20 * time.Second)},
		{"gathers with what waits", "state", nil, ptr(early), early, now.Add(20 * time.Second)},
		{"two minutes at most", "state", ptr(earlier), ptr(early), earlier, earlier.Add(2 * time.Minute)},
	} {
		start, ready := Queue(one.kind, one.since, one.waiting, now)
		if !start.Equal(one.start) || !ready.Equal(one.ready) {
			t.Errorf("%s: got %v %v", one.name, start, ready)
		}
	}
}

func TestReminderKind(t *testing.T) {
	today := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	for offset, want := range map[int]string{-4: "", -3: "overdue", -1: "overdue", 0: "due soon", 1: "due soon", 2: ""} {
		got, ok := ReminderKind(today.AddDate(0, 0, offset), today)
		if got != want || ok != (want != "") {
			t.Errorf("due %+d days: got %q", offset, got)
		}
	}
}
