package notifications

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"kam/internal/contracts/notify"

	"github.com/google/uuid"
)

// Events are what a place can count. A mention is split by whether the person watches the item. A reply is in a thread
// where the person wrote, and a reaction is to their comment: both reach them whether or not they watch the item.
var Events = []string{
	"mention watched", "mention unwatched", "reply", "reaction", "assignment", "reminder", "unblocked",
	"state", "comment", "assignee", "due date", "archive", "other",
	"title", "description", "label", "priority", "start date", "cycle", "module", "snooze",
}

var (
	Priorities = []string{"urgent", "high", "medium", "low", "none"}
	Relations  = []string{"assigned", "watching", "mentioned", "created"}
)

// Rule sends what matches right away (EveryMinutes 0) or in a bundle, while it is Enabled. It lists its own events, at
// least one; an empty filter of priorities or relations matches everything. Scope is all projects, or the chosen
// Projects: none chosen, it sends nothing.
// The enum tags list Events, Priorities and Relations; a test keeps them the same.
type Rule struct {
	EveryMinutes int32       `json:"everyMinutes"`
	Events       []string    `json:"events" enum:"mention watched,mention unwatched,reply,reaction,assignment,reminder,unblocked,state,comment,assignee,due date,archive,other,title,description,label,priority,start date,cycle,module,snooze" check:"max=21"`
	Priorities   []string    `json:"priorities" enum:"urgent,high,medium,low,none" check:"max=5"`
	Relations    []string    `json:"relations" enum:"assigned,watching,mentioned,created" check:"max=4"`
	Projects     []uuid.UUID `json:"projects" check:"max=100"`
	Scope        string      `json:"scope,omitempty" enum:"all,chosen" doc:"All projects when left out."`
	Enabled      *bool       `json:"enabled,omitempty" doc:"On when left out."`
}

// Scopes are the projects a rule is about: all, or the chosen ones.
var Scopes = []string{"all", "chosen"}

type Place struct {
	Rules []Rule `json:"rules" check:"max=10"`
}

type Wrong struct {
	Pointer, Detail string
}

type Invalid []Wrong

func (e Invalid) Error() string {
	parts := make([]string, len(e))
	for i, one := range e {
		parts[i] = one.Pointer + ": " + one.Detail
	}
	return strings.Join(parts, "; ")
}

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

// Validate checks a place of a channel with these boundaries before it is saved. Each place has up to ten rules, and
// none means the place is off. A rule is right away or a bundle of up to three hours; a channel that always bundles,
// such as email, takes bundles of its least minutes up to a day.
func (p *Place) Validate(timing notify.Timing) error {
	var wrong Invalid
	once := "Use each one once, from the list."
	if len(p.Rules) > MaxRules {
		wrong = append(wrong, Wrong{"#/rules", "Use at most 10 rules."})
	}
	every := []int32{0, 15, 30, 60, 180}
	if timing.LeastMinutes > 0 {
		every = slices.DeleteFunc([]int32{15, 30, 60, 180, 1440}, func(m int32) bool { return m < int32(timing.LeastMinutes) })
	}
	everyDetail := "Use " + minutesList(every) + " minutes."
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
		if r.Scope == "" {
			r.Scope = "all"
		}
		if r.Enabled == nil {
			on := true
			r.Enabled = &on
		}
		if !slices.Contains(Scopes, r.Scope) {
			wrong = append(wrong, Wrong{at + "scope", "Use all or chosen."})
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

func minutesList(every []int32) string {
	parts := make([]string, len(every))
	for i, m := range every {
		parts[i] = strconv.Itoa(int(m))
	}
	last := len(parts) - 1
	return strings.Join(parts[:last], ", ") + " or " + parts[last]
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
