package decide

import (
	"slices"
	"strings"

	"github.com/google/uuid"
)

var lastValueFields = []string{
	"priority", "state", "title", "description", "cycle", "module", "start date", "due date", "archive", "snooze", "blocked",
}

// Continues tells whether a later change b goes on with a: the same field of the same item, where only the last value
// matters, or the same person or label added and taken away. An empty value counts as none, as NULL does in SQL.
func Continues(a, b Change) bool {
	if a.Item != b.Item || a.Field != b.Field || a.ID >= b.ID {
		return false
	}
	switch {
	case slices.Contains(lastValueFields, a.Field) || strings.HasPrefix(a.Field, "field:"):
		return true
	case a.Field == "assignee" || a.Field == "also assigned" || a.Field == "label":
		ka, kb := subject(a), subject(b)
		return ka != "" && ka == kb || a.New != "" && a.New == b.Old
	}
	return false
}

// subject is who or what an assignee or label change is about: the value it adds, else the one it takes away.
func subject(c Change) string {
	if c.New != "" {
		return c.New
	}
	return c.Old
}

// Carries tells whether next goes on with prev for the recipient. A mention is the person's own and never folds.
func Carries(prev, next Change, recipient uuid.UUID) bool {
	return Continues(prev, next) && !slices.Contains(prev.Mentions, recipient)
}

// Undoes tells whether next takes back what the recipient was going to hear, or has unread, of prev: the value is back
// to what it was before first (the change prev itself went on with), or the person whom prev assigned is taken off.
func Undoes(first, prev, next Change, recipient uuid.UUID) bool {
	return Carries(prev, next, recipient) &&
		(first.Old == next.New || prev.Field != "label" && prev.New == recipient.String())
}

// Merges tells whether next replaces the recipient's unread entry of prev, keeping first as where the run of changes
// started: it goes on with it, mentions nobody of the two, and does not end where it began.
func Merges(first, prev, next Change, recipient uuid.UUID) bool {
	return Carries(prev, next, recipient) && !slices.Contains(next.Mentions, recipient) && first.Old != next.New
}

// Follower is someone who follows an item: an assignee or a watcher (who has a row of their own, watching or not),
// and whether they watch it.
type Follower struct {
	Person   uuid.UUID
	Watching bool
	Assigned bool
	Watcher  bool
}

// FollowersAt are the followers of an item as they were at a change, from those of now and the changes of its
// assignees since, newest first: each is taken back. Watchers keep what they have now, which has no history.
func FollowersAt(now []Follower, later []Change) []Follower {
	assigned := map[uuid.UUID]bool{}
	for _, f := range now {
		assigned[f.Person] = f.Assigned
	}
	for _, c := range later {
		if added, err := uuid.Parse(c.New); err == nil {
			assigned[added] = false
		}
		if removed, err := uuid.Parse(c.Old); err == nil {
			assigned[removed] = true
		}
	}
	var out []Follower
	for _, f := range now {
		f.Assigned = assigned[f.Person]
		delete(assigned, f.Person)
		if f.Assigned || f.Watcher {
			out = append(out, f)
		}
	}
	for person, was := range assigned {
		if was {
			out = append(out, Follower{Person: person, Watching: true, Assigned: true})
		}
	}
	slices.SortFunc(out, func(a, b Follower) int { return strings.Compare(a.Person.String(), b.Person.String()) })
	return out
}

// Recipients are who hears of a change: the followers who watch it, or whom it assigns, but not its actor nor anyone
// it undid a notice for; whoever an alert already told of what it undoes, to hear the way back; whom it mentions; and
// who wrote in the thread a comment answers, which the caller reads with their rights. Unblocking tells, blocking
// does not. The list is sorted and has each person once.
func Recipients(c Change, followers []Follower, undone, told, thread []uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	if c.Field != "blocked" || c.New == "unblocked" {
		for _, f := range followers {
			assigned := (c.Field == "assignee" || c.Field == "also assigned") && c.New == f.Person.String()
			if f.Person != c.Actor && !slices.Contains(undone, f.Person) && (f.Watching || assigned) {
				out = append(out, f.Person)
			}
		}
	}
	for _, one := range told {
		if one != c.Actor {
			out = append(out, one)
		}
	}
	out = append(out, c.Mentions...)
	if c.Field == "comment" {
		out = append(out, thread...)
	}
	slices.SortFunc(out, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	return slices.Compact(out)
}
