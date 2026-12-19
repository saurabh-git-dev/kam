package intent

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	weekday  = `(?:monday|mon|tuesday|tues|tue|wednesday|wed|thursday|thurs|thur|thu|friday|fri|saturday|sat|sunday|sun)`
	month    = `(?:january|jan|february|feb|march|mar|april|apr|may|june|jun|july|jul|august|aug|september|sept|sep|october|oct|november|nov|december|dec)`
	dateText = `(?:today|tonight|tomorrow|(?:(?:this|next|coming) )?` + weekday + `|next week|(?:the )?end of (?:the |this |next )?(?:week|month)|eow|eom|in (?:a|[0-9]{1,3}) (?:day|week|month)s?|` +
		`[0-9]{4}-[0-9]{2}-[0-9]{2}|[0-9]{1,2}(?:st|nd|rd|th)?(?: of)? ` + month + `\.?(?:,? [0-9]{4})?|` + month + `\.? [0-9]{1,2}(?:st|nd|rd|th)?(?:,? [0-9]{4})?)`
)

var (
	dueBody = rule(`(?:the |its |with )?(?:a )?(?:due(?: date)?|deadline)(?: (?:is|to|on|by|for|at|as|of)| ?[:=])* (.+)`)
	noDue   = rule(`(?:remove|clear|delete|drop)(?: the| its)? (?:due date|deadline)`)
	dueTail = regexp.MustCompile(`(?i)(?:^|[\s,;:.–—-]+)(?:(?:and )?(?:it(?:'s|’s| is) |is )?due(?: date)?|(?:with )?(?:a |the )?deadline(?: is)?|by)(?: (?:on|by|is|of))*:? (` + dateText + `)[\s.!]*$`)
	// Enough to know that the sender's own day matters. It decides nothing else.
	datedText = regexp.MustCompile(`(?i)\b(?:due|deadline|by)\b.*\b` + dateText + `\b`)

	dayMonth = rule(`([0-9]{1,2})(?:st|nd|rd|th)?(?: of)? (` + month + `)\.?(?:,? ([0-9]{4}))?`)
	monthDay = rule(`(` + month + `)\.? ([0-9]{1,2})(?:st|nd|rd|th)?(?:,? ([0-9]{4}))?`)
	inSome   = rule(`in (a|[0-9]{1,3}) (day|week|month)s?`)
)

// NeedsToday reports whether a message may name a due date, which depends on where the sender is.
func NeedsToday(message string) bool { return datedText.MatchString(message) }

// day reads a date such as "Friday", "next Monday", "20 Dec" or "in 2 weeks". Numbers like 3/4 are left out, because
// people read them in two ways.
func day(text string, today time.Time) (string, bool) {
	if today.IsZero() {
		return "", false
	}
	text = strings.ToLower(strings.Join(strings.Fields(text), " "))
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	found := func(date time.Time) (string, bool) { return date.Format(time.DateOnly), true }
	monday := today.AddDate(0, 0, -(int(today.Weekday())+6)%7)
	switch strings.TrimPrefix(text, "the ") {
	case "today", "tonight":
		return found(today)
	case "tomorrow":
		return found(today.AddDate(0, 0, 1))
	case "next week":
		return found(monday.AddDate(0, 0, 7))
	case "end of week", "end of the week", "end of this week", "eow":
		if friday := monday.AddDate(0, 0, 4); !friday.Before(today) {
			return found(friday)
		}
		return found(monday.AddDate(0, 0, 11))
	case "end of next week":
		return found(monday.AddDate(0, 0, 11))
	case "end of month", "end of the month", "end of this month", "eom":
		return found(time.Date(today.Year(), today.Month()+1, 0, 0, 0, 0, 0, time.UTC))
	case "end of next month":
		return found(time.Date(today.Year(), today.Month()+2, 0, 0, 0, 0, 0, time.UTC))
	}
	if date, err := time.Parse(time.DateOnly, text); err == nil {
		return text, date.Year() >= 2000 && date.Year() < 2200
	}
	if match := inSome.FindStringSubmatch(text); match != nil {
		count, err := strconv.Atoi(match[1])
		if err != nil {
			count = 1
		}
		switch match[2] {
		case "day":
			return found(today.AddDate(0, 0, count))
		case "week":
			return found(today.AddDate(0, 0, 7*count))
		}
		return found(today.AddDate(0, count, 0))
	}
	number, name, year := "", "", ""
	if match := dayMonth.FindStringSubmatch(text); match != nil {
		number, name, year = match[1], match[2], match[3]
	} else if match := monthDay.FindStringSubmatch(text); match != nil {
		name, number, year = match[1], match[2], match[3]
	}
	if name != "" {
		parsed, err := time.Parse("Jan", strings.ToUpper(name[:1])+name[1:3])
		count, _ := strconv.Atoi(number)
		if err != nil {
			return "", false
		}
		in, _ := strconv.Atoi(year)
		if year == "" {
			in = today.Year()
		}
		date := time.Date(in, parsed.Month(), count, 0, 0, 0, 0, time.UTC)
		if year == "" && date.Before(today) {
			date = time.Date(in+1, parsed.Month(), count, 0, 0, 0, 0, time.UTC)
		}
		// 31 Feb would silently become March.
		if date.Day() != count || date.Year() < 2000 || date.Year() >= 2200 {
			return "", false
		}
		return found(date)
	}
	// "Friday" is the next one, including today. "Next Friday" is the one in the next calendar week.
	rest, next := strings.CutPrefix(text, "next ")
	rest = strings.TrimPrefix(strings.TrimPrefix(rest, "this "), "coming ")
	if len(rest) < 3 || !rule(weekday).MatchString(rest) {
		return "", false
	}
	for offset := range 7 {
		date := today.AddDate(0, 0, offset)
		if next {
			date = monday.AddDate(0, 0, 7+offset)
		}
		if strings.HasPrefix(strings.ToLower(date.Weekday().String()), rest[:3]) {
			return found(date)
		}
	}
	return "", false
}

// cutDue takes "due Friday" or "by 20 Dec" off the end of a title. The draft shows the date instead.
func cutDue(title string, today time.Time) (string, string) {
	if strings.Contains(title, "\n") {
		return title, ""
	}
	match := dueTail.FindStringSubmatchIndex(title)
	if match == nil {
		return title, ""
	}
	due, ok := day(title[match[2]:match[3]], today)
	if !ok {
		return title, ""
	}
	return strings.TrimSpace(title[:match[0]]), due
}
