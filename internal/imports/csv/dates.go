package csv

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var layouts = []string{"2006-01-02", time.RFC3339, "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02T15:04:05", "2006/01/02", "Jan 2, 2006", "2 Jan 2006",
	"2/Jan/06", "2/Jan/06 3:04 PM", "2/Jan/2006", "2/Jan/2006 3:04 PM", "January 2, 2006"}

// numeric matches dates that give the day and the month as numbers before the year, such as 03/04/2026 or 3.4.26, with
// or without a time. With dashes the year has four digits, so 26-04-03 is none of them.
var numeric = regexp.MustCompile(`(?i)^(\d{1,2})(?:[/.](\d{1,2})[/.](\d{4}|\d{2})|-(\d{1,2})-(\d{4}))(?:,?\s+(\d{1,2}:\d{2})(?::\d{2})?\s*([ap]m)?)?$`)

// dayOrder is which part of a numeric date comes first. A column says it with a part above 12.
type dayOrder int

const (
	noNumbers dayOrder = iota
	openOrder
	dayFirst
	monthFirst
)

// orderOf reads the order that the dates of one column allow. It is open when every date fits both orders, and also when
// some fit only one and others only the other.
func orderOf(values []string) dayOrder {
	order := noNumbers
	for _, value := range values {
		parts := numeric.FindStringSubmatch(value)
		if parts == nil {
			continue
		}
		first, second := numbers(parts)
		one := openOrder
		switch {
		case first > 12 && second <= 12:
			one = dayFirst
		case second > 12 && first <= 12:
			one = monthFirst
		}
		switch {
		case order == noNumbers || order == openOrder:
			order = one
		case one != openOrder && one != order:
			return openOrder
		}
	}
	return order
}

func numbers(parts []string) (first, second int) {
	first, _ = strconv.Atoi(parts[1])
	second, _ = strconv.Atoi(parts[2] + parts[4])
	return first, second
}

// readDate reads a date with its time, if it has one. open means that the order of its day and month is not known.
func readDate(value string, order dayOrder) (at time.Time, understood, open bool) {
	for _, layout := range layouts {
		if t, err := time.Parse(layout, value); err == nil {
			return t, true, false
		}
	}
	parts := numeric.FindStringSubmatch(value)
	if parts == nil {
		return time.Time{}, false, false
	}
	if order != dayFirst && order != monthFirst {
		return time.Time{}, false, true
	}
	day, month := numbers(parts)
	if order == monthFirst {
		day, month = month, day
	}
	year, _ := strconv.Atoi(parts[3] + parts[5])
	if year < 100 {
		year += 2000
	}
	at = time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if month < 1 || month > 12 || at.Day() != day {
		return time.Time{}, false, false
	}
	clock, layout := parts[6], "15:04"
	if parts[7] != "" {
		clock, layout = clock+strings.ToUpper(parts[7]), "3:04PM"
	}
	if t, err := time.Parse(layout, clock); err == nil {
		at = at.Add(time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute)
	}
	return at, true, false
}
