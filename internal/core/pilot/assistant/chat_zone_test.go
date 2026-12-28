package assistant

import (
	"strings"
	"testing"
	"time"
)

func TestQuestionDayInZone(t *testing.T) {
	ask := func(zone string) string {
		// 20:00 UTC on Monday is already Tuesday in Kolkata.
		now := time.Date(2026, 12, 14, 20, 0, 0, 0, time.UTC)
		return string(Question("hi", InZone(now, zone), "Robin", nil, nil, nil, "", nil).Content)
	}
	if got := ask("Asia/Kolkata"); !strings.Contains(got, "Today is Tuesday 2026-12-15 01:30 (Asia/Kolkata)") {
		t.Fatal(got)
	}
	if got := ask(""); !strings.Contains(got, "Today is Monday 2026-12-14 20:00 (UTC)") {
		t.Fatal(got)
	}
	if got := ask("Mars/Olympus"); !strings.Contains(got, "Today is Monday 2026-12-14 20:00 (UTC)") {
		t.Fatal(got)
	}
}

// A summary is written for the day of the person who asked, not the UTC day.
func TestSummaryDayInZone(t *testing.T) {
	now := time.Date(2026, 12, 14, 21, 30, 0, 0, time.UTC)
	for _, request := range []Request{ItemSummary("x", "", InZone(now, "Asia/Kolkata")), ProjectSummary("x", "", InZone(now, "Asia/Kolkata"))} {
		if !strings.Contains(request.Prompt, "Today is 2026-12-15.") {
			t.Fatal(request.Prompt)
		}
	}
}
