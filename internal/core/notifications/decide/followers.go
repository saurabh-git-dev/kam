package decide

import (
	"slices"
	"strings"

	"github.com/google/uuid"
)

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
