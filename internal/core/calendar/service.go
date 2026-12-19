package calendar

import (
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/platform/product"
)

// Event takes whole days. Last is the last day that belongs to it.
type Event struct {
	ID, Title, About, URL string
	First, Last           time.Time
}

var escape = strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`, "\r", `\n`)

// Write gives the text of a calendar, in the format that calendar programs read (RFC 5545). Calendar programs use now to see which version is newer.
func Write(name string, now time.Time, events []Event) string {
	var out strings.Builder
	line := func(name, value string) { out.WriteString(fold(name+":"+value) + "\r\n") }
	line("BEGIN", "VCALENDAR")
	line("VERSION", "2.0")
	line("PRODID", "-//"+product.Name+"//Calendar//EN")
	line("CALSCALE", "GREGORIAN")
	line("METHOD", "PUBLISH")
	line("X-WR-CALNAME", escape.Replace(name))
	line("REFRESH-INTERVAL;VALUE=DURATION", "PT1H")
	line("X-PUBLISHED-TTL", "PT1H")
	for _, event := range events {
		line("BEGIN", "VEVENT")
		line("UID", event.ID)
		line("DTSTAMP", now.UTC().Format("20060102T150405Z"))
		line("DTSTART;VALUE=DATE", event.First.Format("20060102"))
		// The end is the first day after it.
		line("DTEND;VALUE=DATE", event.Last.AddDate(0, 0, 1).Format("20060102"))
		line("SUMMARY", escape.Replace(event.Title))
		line("DESCRIPTION", escape.Replace(event.About+"\n"+event.URL))
		line("URL", event.URL)
		// A date to remember. It does not make the person busy.
		line("TRANSP", "TRANSPARENT")
		line("END", "VEVENT")
	}
	line("END", "VCALENDAR")
	return out.String()
}

// fold breaks a line after 75 bytes at most, and never inside a letter.
func fold(line string) string {
	const most = 75
	var out strings.Builder
	for room := most; len(line) > room; room = most - 1 {
		cut := room
		for cut > 1 && !utf8.RuneStart(line[cut]) {
			cut--
		}
		out.WriteString(line[:cut] + "\r\n ")
		line = line[cut:]
	}
	return out.String() + line
}
