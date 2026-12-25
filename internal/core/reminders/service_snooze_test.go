package reminders

import (
	"testing"
	"time"
)

func TestSnoozeUntil(t *testing.T) {
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Skip("no time zone data")
	}
	// 23:30 in Tokyo on 25 December: tomorrow is 09:00 on the 26th there.
	now := time.Date(2026, 12, 25, 14, 30, 0, 0, time.UTC)
	if got, ok := snoozeUntil("tomorrow", now, tokyo); !ok || !got.Equal(time.Date(2026, 12, 26, 9, 0, 0, 0, tokyo)) {
		t.Error(got)
	}
	if got, _ := snoozeUntil("3h", now, tokyo); !got.Equal(now.Add(3 * time.Hour)) {
		t.Error(got)
	}
	if _, ok := snoozeUntil("1d", now, tokyo); ok {
		t.Error("an unknown choice was taken")
	}
}
