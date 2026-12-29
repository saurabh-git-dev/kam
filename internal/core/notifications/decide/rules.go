package decide

import (
	"slices"
	"time"

	"kam/internal/contracts/points/notification"

	"github.com/google/uuid"
)

// Rule is a row of notification_rules. Minutes, Day and At are nil where the row has NULL.
type Rule struct {
	Position   int
	Enabled    bool
	Schedule   string
	Minutes    *int
	Day        *int
	At         *time.Duration
	Events     []string
	Priorities []string
	Relations  []string
	Scope      string
	Projects   []uuid.UUID
}

// Channel is a row of notification_providers: what the channel declares, and Root's switch.
type Channel struct {
	Kind         string
	Enabled      bool
	Hidden       bool
	Keeps        bool
	NeedsAccount bool
	Timing       notification.Timing
}

// Item is what a rule filters a changed item by.
type Item struct {
	Project  uuid.UUID
	Priority string
}

// Matches tells whether the rule takes the event of an item with the person's relations. Empty priorities or relations
// match everything; a chosen scope matches only its projects.
func (r Rule) Matches(event string, item Item, relations []string) bool {
	return r.Enabled && slices.Contains(r.Events, event) &&
		(len(r.Priorities) == 0 || slices.Contains(r.Priorities, item.Priority)) &&
		(r.Scope == "all" || slices.Contains(r.Projects, item.Project)) &&
		(len(r.Relations) == 0 || slices.ContainsFunc(r.Relations, func(one string) bool { return slices.Contains(relations, one) }))
}

// Takes tells whether the rule takes the event of the item, whatever the person's relations to it.
func (r Rule) Takes(event string, item Item) bool {
	return r.Matches(event, item, r.Relations)
}

// Allows tells whether the channel can send as the rule asks: right away only where it takes no least bundle, and only
// the digests it offers.
func (c Channel) Allows(r Rule) bool {
	if r.Schedule != notification.EveryMinute {
		return slices.Contains(c.Timing.Digests, r.Schedule)
	}
	if c.Timing.LeastMinutes == 0 {
		return true
	}
	return r.Minutes != nil && *r.Minutes > 0
}

// Usable tells whether the channel can tell the person anything.
func (c Channel) Usable(hasAccount bool) bool {
	return c.Enabled && !c.Hidden && (!c.NeedsAccount || hasAccount)
}

// Choose picks the rule of a person's place that decides when the event goes out in the channel; false when none
// matches. Right away wins, then the rule that sends soonest, then the first.
func Choose(c Channel, rules []Rule, event string, item Item, relations []string, now time.Time, zone *time.Location) (Rule, bool) {
	var (
		best     Rule
		bestRank int
		bestDue  time.Time
		found    bool
	)
	for _, r := range rules {
		if !c.Enabled || c.Hidden || !r.Matches(event, item, relations) || !c.Allows(r) {
			continue
		}
		rank, due := rightAwayRank(r), sortDue(c, r, now, zone)
		if !found || rank > bestRank || rank == bestRank && (due.Before(bestDue) || due.Equal(bestDue) && r.Position < best.Position) {
			best, bestRank, bestDue, found = r, rank, due, true
		}
	}
	return best, found
}

// rightAwayRank orders as `schedule='every_minute' AND minutes=0 DESC` does in SQL, where NULL sorts first.
func rightAwayRank(r Rule) int {
	switch {
	case r.Schedule != notification.EveryMinute:
		return 0
	case r.Minutes == nil:
		return 2
	case *r.Minutes == 0:
		return 1
	}
	return 0
}

// sortDue is when a rule would send, as the choice compares them. A digest with no time sorts last, as NULL does.
func sortDue(c Channel, r Rule, now time.Time, zone *time.Location) time.Time {
	if r.Schedule == notification.EveryMinute {
		return NextBundle(now, zone, max(minutes(r.Minutes), c.Timing.LeastMinutes, 15))
	}
	due, ok := NextDigest(now, zone, r.Schedule, r.Day, r.At)
	if !ok {
		return time.Unix(1<<40, 0)
	}
	return due
}

func minutes(m *int) int {
	if m == nil {
		return 0
	}
	return *m
}
