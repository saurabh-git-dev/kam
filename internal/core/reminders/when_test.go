package reminders

import (
	"testing"
	"time"
)

func TestWhenSaysClockAndDistance(t *testing.T) {
	zone := time.FixedZone("Berlin", 3600)
	now := time.Date(2026, 12, 26, 11, 51, 0, 0, time.UTC) // 12:51 in Berlin
	for _, c := range []struct {
		at   time.Time
		want string
	}{
		{now.Add(2 * time.Minute), "12:53 (in 2 min)"},
		{now.Add(20 * time.Second), "12:51 (now)"},
		{now.Add(-3 * time.Hour), "09:51 (3 h ago)"},
		{now.Add(59*time.Minute + 50*time.Second), "13:50 (in 1 h)"},
		{time.Date(2026, 12, 27, 8, 0, 0, 0, time.UTC), "tomorrow at 09:00 (in 20 h)"},
		{time.Date(2026, 12, 25, 8, 0, 0, 0, time.UTC), "yesterday at 09:00 (28 h ago)"},
		{time.Date(2026, 12, 29, 8, 0, 0, 0, time.UTC), "Tue at 09:00 (in 3 days)"},
		{time.Date(2027, 1, 10, 8, 0, 0, 0, time.UTC), "Sun 10 Jan 2027 at 09:00 (in 15 days)"},
		{time.Date(2026, 11, 2, 8, 0, 0, 0, time.UTC), "Mon 2 Nov at 09:00 (54 days ago)"},
	} {
		if got := When(c.at, now, zone); got != c.want {
			t.Errorf("When(%s) = %q, want %q", c.at, got, c.want)
		}
	}
	// Late in the evening in Berlin, the next morning there is tomorrow, though it is the same day in UTC.
	late := time.Date(2026, 12, 26, 23, 30, 0, 0, time.UTC)
	if got := Day(late, now, zone); got != "tomorrow" {
		t.Errorf("a moment after midnight in the zone is %q", got)
	}
	if (Schedule{Kind: "once", At: "2027-01-10T09:00"}).Repeat() != "one-time" || (Schedule{Kind: "week", Every: 1, Days: []int{1, 2, 3, 4, 5}, At: "09:00"}).Repeat() != "Weekdays at 09:00" {
		t.Error("Repeat says one-time for once, else the schedule in words")
	}
}
