package assistant

import (
	"strings"
	"testing"
	"time"
)

func TestWorldTimes(t *testing.T) {
	kolkata, _ := time.LoadLocation("Asia/Kolkata")
	now := time.Date(2026, 12, 26, 15, 40, 0, 0, kolkata)
	has := func(got string, err error, want ...string) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		for _, one := range want {
			if !strings.Contains(got, one) {
				t.Fatalf("%q lacks %q", got, one)
			}
		}
	}
	got, err := worldTimes(now, "", "", []string{"America/New_York"})
	has(got, err, "Saturday 2026-12-26 15:40 (UTC+05:30) in Asia/Kolkata", "Saturday 2026-12-26 05:10 (UTC-05:00) in America/New_York")
	// Summer time in Berlin is two hours ahead of UTC, winter time one.
	got, err = worldTimes(now, "2027-07-01T09:00", "Europe/Berlin", []string{"UTC"})
	has(got, err, "Thursday 2027-07-01 07:00 (UTC+00:00) in UTC")
	got, err = worldTimes(now, "09:00", "", []string{"Europe/Berlin"})
	has(got, err, "Saturday 2026-12-26 04:30 (UTC+01:00) in Europe/Berlin")
	for _, bad := range [][]string{nil, {"Mars/Olympus"}, {""}, {"Local"}} {
		if _, err := worldTimes(now, "", "", bad); err == nil {
			t.Fatal("took", bad)
		}
	}
	if _, err := worldTimes(now, "9am", "", []string{"UTC"}); err == nil {
		t.Fatal("took 9am")
	}
}
