package notifications

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// Events are what a place can count. A mention is split by whether the person watches the item.
var Events = []string{
	"mention watched", "mention unwatched", "assignment", "reminder", "unblocked",
	"state", "comment", "assignee", "due date", "archive", "other",
	"title", "description", "label", "priority", "start date", "cycle", "module", "snooze",
}

var (
	Places     = []string{"inbox", "slack", "email", "web"}
	Priorities = []string{"urgent", "high", "medium", "low", "none"}
	Relations  = []string{"assigned", "watching", "mentioned", "created"}
)

// Rule sends what matches right away (EveryMinutes 0) or in a bundle. It lists its own events, at least one; an empty
// filter of priorities, relations or projects matches everything.
// The enum tags list Events, Priorities and Relations; a test keeps them the same.
type Rule struct {
	EveryMinutes int32       `json:"everyMinutes"`
	Events       []string    `json:"events" enum:"mention watched,mention unwatched,assignment,reminder,unblocked,state,comment,assignee,due date,archive,other,title,description,label,priority,start date,cycle,module,snooze" check:"max=19"`
	Priorities   []string    `json:"priorities" enum:"urgent,high,medium,low,none" check:"max=5"`
	Relations    []string    `json:"relations" enum:"assigned,watching,mentioned,created" check:"max=4"`
	Projects     []uuid.UUID `json:"projects" check:"max=100"`
}

// Place is how one place tells a person: its rules, each with its own events.
type Place struct {
	Rules []Rule `json:"rules" check:"max=10"`
}

// Wrong is one wrong field of a body, as a JSON Pointer, and what to change.
type Wrong struct {
	Pointer, Detail string
}

// Invalid is every wrong field of a body.
type Invalid []Wrong

func (e Invalid) Error() string {
	parts := make([]string, len(e))
	for i, one := range e {
		parts[i] = one.Pointer + ": " + one.Detail
	}
	return strings.Join(parts, "; ")
}

// err is nil when nothing is wrong.
func (e Invalid) err() error {
	if len(e) == 0 {
		return nil
	}
	return e
}

const MaxRules = 10

func within(list, allowed []string) bool {
	seen := map[string]bool{}
	for _, v := range list {
		if !slices.Contains(allowed, v) || seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

// Validate checks a place before it is saved. Each place has up to ten rules, and none means the place is off. A rule of
// the inbox, Slack or Web Push is right away or a bundle of up to three hours. Email is always a summary: each of its
// rules is a bundle of at least 15 minutes and at most a day.
// The wrong fields are an Invalid; a provider that is not a place is a plain error.
func (p *Place) Validate(provider string) error {
	if !slices.Contains(Places, provider) {
		return errors.New("not a place: " + provider)
	}
	var wrong Invalid
	once := "Use each one once, from the list."
	if len(p.Rules) > MaxRules {
		wrong = append(wrong, Wrong{"#/rules", "Use at most 10 rules."})
	}
	every, everyDetail := []int32{0, 15, 30, 60, 180}, "Use 0, 15, 30, 60 or 180 minutes."
	if provider == "email" {
		every, everyDetail = []int32{15, 30, 60, 180, 1440}, "Use 15, 30, 60, 180 or 1440 minutes."
	}
	for i := range p.Rules {
		r := &p.Rules[i]
		at := "#/rules/" + strconv.Itoa(i) + "/"
		if !slices.Contains(every, r.EveryMinutes) {
			wrong = append(wrong, Wrong{at + "everyMinutes", everyDetail})
		}
		if !within(r.Events, Events) {
			wrong = append(wrong, Wrong{at + "events", once})
		} else if len(r.Events) == 0 {
			wrong = append(wrong, Wrong{at + "events", "Pick at least one event."})
		}
		if !within(r.Priorities, Priorities) {
			wrong = append(wrong, Wrong{at + "priorities", once})
		}
		if !within(r.Relations, Relations) {
			wrong = append(wrong, Wrong{at + "relations", once})
		}
		if len(r.Projects) > 100 {
			wrong = append(wrong, Wrong{at + "projects", "Use at most 100 projects."})
		}
		r.Events, r.Priorities, r.Relations = orEmpty(r.Events), orEmpty(r.Priorities), orEmpty(r.Relations)
		if r.Projects == nil {
			r.Projects = []uuid.UUID{}
		}
	}
	return wrong.err()
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// Quiet is when someone is not to be disturbed: on the given days (0 is Sunday) from Start to End, "HH:MM" in their
// time zone, past midnight when End is earlier.
type Quiet struct {
	Enabled       bool    `json:"enabled"`
	Days          []int32 `json:"days" check:"max=7"`
	Start         string  `json:"start" check:"required,max=5"`
	End           string  `json:"end" check:"required,max=5"`
	UrgentThrough bool    `json:"urgentThrough"`
}

var clock = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// Snoozes are the one-off pauses someone can pick.
var Snoozes = []string{"hour", "tomorrow", "monday", "off"}

func (q *Quiet) Validate() error {
	var wrong Invalid
	seen := map[int32]bool{}
	for _, d := range q.Days {
		if d < 0 || d > 6 || seen[d] {
			wrong = append(wrong, Wrong{"#/days", "Use each day once, from 0 (Sunday) to 6."})
			break
		}
		seen[d] = true
	}
	if q.Days == nil {
		q.Days = []int32{}
	}
	if !clock.MatchString(q.Start) {
		wrong = append(wrong, Wrong{"#/start", "Use a time such as 22:00."})
	}
	if !clock.MatchString(q.End) {
		wrong = append(wrong, Wrong{"#/end", "Use a time such as 07:00."})
	} else if q.Start == q.End {
		wrong = append(wrong, Wrong{"#/end", "End at another time than the start."})
	}
	return wrong.err()
}
