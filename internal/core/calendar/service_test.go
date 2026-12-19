package calendar

import (
	"strings"
	"testing"
	"time"
)

func TestWrite(t *testing.T) {
	day := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	title := "TST-1 Pay; then, rest \\ " + strings.Repeat("é", 80) + "\r\nBEGIN:VEVENT"
	text := Write("kam", day.Add(time.Hour), []Event{{ID: "a@kam", Title: title, About: "Todo", URL: "https://kam.example/x", First: day, Last: day}})
	if !strings.HasSuffix(text, "END:VCALENDAR\r\n") || strings.Contains(strings.ReplaceAll(text, "\r\n", ""), "\n") {
		t.Fatalf("wrong line ends: %q", text)
	}
	for line := range strings.SplitSeq(text, "\r\n") {
		if len(line) > 75 || !strings.HasPrefix(line, " ") && strings.ToValidUTF8(line, "?") != line {
			t.Fatalf("bad line %q", line)
		}
	}
	whole := strings.ReplaceAll(text, "\r\n ", "")
	for _, want := range []string{"DTSTART;VALUE=DATE:20261231\r\n", "DTEND;VALUE=DATE:20270101\r\n", "DTSTAMP:20261231T010000Z", `SUMMARY:TST-1 Pay\; then\, rest \\ é`, `é\nBEGIN:VEVENT`, "DESCRIPTION:Todo\\nhttps://kam.example/x"} {
		if !strings.Contains(whole, want) {
			t.Fatalf("missing %q in %s", want, whole)
		}
	}
	// A title cannot add an event of its own.
	if strings.Count(whole, "\r\nBEGIN:VEVENT") != 1 {
		t.Fatal(whole)
	}
}
