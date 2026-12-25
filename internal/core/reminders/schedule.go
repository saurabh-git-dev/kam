package reminders

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"kam/internal/core/notifications/decide"
)

const day = 24 * time.Hour

// Schedule is when a reminder runs, kept as one JSON value. Every kind has a single At, so a reminder runs at most
// once a day.
type Schedule struct {
	Kind string `json:"kind" enum:"once,day,week,month" doc:"once, day, week or month."`
	// Every N days, weeks or months, counted from Start.
	Every int `json:"every,omitempty" doc:"Every N days, weeks or months; 1 when left out. More than 1 needs start."`
	// Week days (0 is Sunday) or month days: 1 to 31 from the start, -1 to -31 from the end, -1 is the last day.
	Days []int `json:"days,omitempty" check:"max=31" doc:"week: 0-6, 0 is Sunday. month: 1 to 31, or -1 to -31 counted back from the month's end; -1 is the last day."`
	// HH:MM, or for once a local date and time such as 2027-01-10T09:00.
	At    string `json:"at" check:"max=16" doc:"HH:MM in the reminder's time zone; for once a local date and time such as 2027-01-10T09:00."`
	Start string `json:"start,omitempty" format:"date" doc:"The date runs are counted from. Needed when every is more than 1."`
}

const (
	clockLayout = "15:04"
	onceLayout  = "2006-01-02T15:04"
	dateLayout  = "2006-01-02"
	// The longest every: about a year of days, weeks or months.
	maxEvery = 366
)

// ParseSchedule reads and checks a schedule.
func ParseSchedule(raw []byte) (Schedule, error) {
	var s Schedule
	if err := json.Unmarshal(raw, &s); err != nil {
		return Schedule{}, errors.New("the schedule is not valid JSON")
	}
	return s, s.Check()
}

// UnmarshalJSON reads a schedule, with every 1 when it is left out.
func (s *Schedule) UnmarshalJSON(raw []byte) error {
	type plain Schedule
	in := struct {
		plain
		Every *int `json:"every"`
	}{}
	if err := json.Unmarshal(raw, &in); err != nil {
		return err
	}
	*s = Schedule(in.plain)
	s.Every = 1
	if in.Every != nil {
		s.Every = *in.Every
	}
	return nil
}

// Check says what is wrong with the schedule, in words for the person or the model that wrote it.
func (s Schedule) Check() error {
	switch s.Kind {
	case "once", "day", "week", "month":
	default:
		return errors.New(`kind must be "once", "day", "week" or "month"`)
	}
	if s.Every < 1 || s.Every > maxEvery {
		return fmt.Errorf("every must be from 1 to %d", maxEvery)
	}
	if s.Start != "" {
		if _, err := time.Parse(dateLayout, s.Start); err != nil {
			return errors.New("start must be a date such as 2027-01-01")
		}
	}
	if s.Kind == "once" {
		if _, err := time.Parse(onceLayout, s.At); err != nil {
			return errors.New("at must be a local date and time such as 2027-01-10T09:00 for a once reminder")
		}
		if s.Every != 1 || len(s.Days) > 0 || s.Start != "" {
			return errors.New("a once reminder takes only at")
		}
		return nil
	}
	if _, err := time.Parse(clockLayout, s.At); err != nil {
		return errors.New("at must be a time such as 09:00")
	}
	if s.Every > 1 && s.Start == "" {
		return errors.New("start is needed when every is more than 1")
	}
	switch s.Kind {
	case "day":
		if len(s.Days) > 0 {
			return errors.New("days are only for week and month reminders")
		}
	case "week":
		if len(s.Days) == 0 {
			return errors.New("a week reminder needs days, 0 to 6, where 0 is Sunday")
		}
		for _, d := range s.Days {
			if d < 0 || d > 6 {
				return errors.New("week days are 0 to 6, where 0 is Sunday")
			}
		}
	case "month":
		if len(s.Days) == 0 {
			return errors.New("a month reminder needs days, 1 to 31 or -1 to -31")
		}
		for _, d := range s.Days {
			if d == 0 || d < -31 || d > 31 {
				return errors.New("month days are 1 to 31, or -1 to -31 counted back from the end; 0 is not one")
			}
		}
	}
	return nil
}

// Next is the first run strictly after after, read in the zone; false when there is none: a once reminder whose time
// has passed, or a run that would fall after endsOn (a date, nil for none).
func (s Schedule) Next(after time.Time, zone *time.Location, endsOn *time.Time) (time.Time, bool) {
	if s.Kind == "once" {
		wall, err := time.Parse(onceLayout, s.At)
		if err != nil {
			return time.Time{}, false
		}
		at := decide.InZone(wall, zone)
		return at, at.After(after) && !pastEnd(wall, endsOn)
	}
	clock, err := time.Parse(clockLayout, s.At)
	if err != nil {
		return time.Time{}, false
	}
	at := time.Duration(clock.Hour())*time.Hour + time.Duration(clock.Minute())*time.Minute
	wall := decide.WallClock(after, zone).Truncate(day)
	start := s.start()
	if start.After(wall) {
		wall = start
	}
	// A run is at most a year of months away, plus a margin for a month that is too short.
	for range (s.Every + 1) * 372 {
		if pastEnd(wall, endsOn) {
			return time.Time{}, false
		}
		if s.matches(wall, start) {
			if moment := decide.InZone(wall.Add(at), zone); moment.After(after) {
				return moment, true
			}
		}
		wall = wall.AddDate(0, 0, 1)
	}
	return time.Time{}, false
}

// Upcoming are the next runs after after, at most n.
func (s Schedule) Upcoming(after time.Time, zone *time.Location, endsOn *time.Time, n int) []time.Time {
	runs := []time.Time{}
	for len(runs) < n {
		next, ok := s.Next(after, zone, endsOn)
		if !ok {
			break
		}
		runs = append(runs, next)
		after = next
	}
	return runs
}

func pastEnd(wall time.Time, endsOn *time.Time) bool {
	return endsOn != nil && wall.Truncate(day).After(*endsOn)
}

// start is the date runs are counted from; with none, a long-past Sunday that every count divides.
func (s Schedule) start() time.Time {
	if t, err := time.Parse(dateLayout, s.Start); err == nil {
		return t
	}
	return time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)
}

func (s Schedule) matches(d, start time.Time) bool {
	switch s.Kind {
	case "day":
		return int(d.Sub(start)/day)%s.Every == 0
	case "week":
		sunday := start.AddDate(0, 0, -int(start.Weekday()))
		return int(d.Sub(sunday)/(7*day))%s.Every == 0 && slices.Contains(s.Days, int(d.Weekday()))
	case "month":
		months := (d.Year()-start.Year())*12 + int(d.Month()) - int(start.Month())
		return months%s.Every == 0 && slices.Contains(MonthDates(s.Days, daysIn(d)), d.Day())
	}
	return false
}

func daysIn(d time.Time) int {
	return time.Date(d.Year(), d.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// MonthDates are the dates of a month of so many days that the month days fall on, without repeats, in order: a day
// past the month's end is its last day, and a day counted back past its start is the 1st.
func MonthDates(days []int, length int) []int {
	dates := []int{}
	for _, d := range days {
		date := min(d, length)
		if d < 0 {
			date = max(length+d+1, 1)
		}
		if !slices.Contains(dates, date) {
			dates = append(dates, date)
		}
	}
	slices.Sort(dates)
	return dates
}

var weekdayNames = []string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}

// Words says the schedule in plain English, such as "Weekdays at 09:00".
func (s Schedule) Words() string {
	if s.Kind == "once" {
		if t, err := time.Parse(onceLayout, s.At); err == nil {
			return "Once on " + t.Format("2 Jan 2006 at 15:04")
		}
		return "Once"
	}
	unit := map[string]string{"day": "day", "week": "week", "month": "month"}[s.Kind]
	every := "Every " + unit
	if s.Every > 1 {
		every = fmt.Sprintf("Every %d %ss", s.Every, unit)
	}
	switch s.Kind {
	case "week":
		days := slices.Sorted(slices.Values(s.Days))
		days = slices.Compact(days)
		switch {
		case s.Every == 1 && slices.Equal(days, []int{1, 2, 3, 4, 5}):
			return "Weekdays at " + s.At
		case s.Every == 1 && len(days) == 7:
			return "Every day at " + s.At
		}
		names := make([]string, len(days))
		for i, d := range days {
			names[i] = weekdayNames[d]
		}
		return every + " on " + strings.Join(names, ", ") + " at " + s.At
	case "month":
		names := make([]string, len(s.Days))
		for i, d := range s.Days {
			names[i] = monthDayWords(d)
		}
		return every + " on " + strings.Join(names, ", ") + " at " + s.At
	}
	return every + " at " + s.At
}

func monthDayWords(d int) string {
	switch {
	case d == -1:
		return "the last day"
	case d < 0:
		return fmt.Sprintf("%d days before the end", -d-1)
	}
	suffix := "th"
	if d < 11 || d > 13 {
		switch d % 10 {
		case 1:
			suffix = "st"
		case 2:
			suffix = "nd"
		case 3:
			suffix = "rd"
		}
	}
	return fmt.Sprintf("the %d%s", d, suffix)
}
