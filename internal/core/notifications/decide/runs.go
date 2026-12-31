package decide

import (
	"slices"
	"strings"
	"time"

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

// Runs tells, for changes told to one person, oldest first, where the run of each starts: the index of the run's first
// change, its own when it starts one. A change goes on with the run of the latest earlier change it continues when
// neither mentions the person and it does not end where the run began. One line tells of a run: the old value of its
// first change and the new value of its last.
func Runs(changes []Change, recipient uuid.UUID) []int {
	starts := make([]int, len(changes))
	for j, next := range changes {
		starts[j] = j
		for i := j - 1; i >= 0; i-- {
			if !Continues(changes[i], next) {
				continue
			}
			if Carries(changes[i], next, recipient) && !slices.Contains(next.Mentions, recipient) && changes[starts[i]].Old != next.New {
				starts[j] = starts[i]
			}
			break
		}
	}
	return starts
}

// UndoWindow is how long after a change its author can set it back without anyone hearing of either.
const UndoWindow = 10 * time.Minute

// Unread is a change a person has not read yet: waiting to enter their inbox, or there unread.
type Unread struct {
	Change
	Waiting bool
	Alerted bool
}

// UndoStart is where the run starts that next sets back for the person, among their unread changes of its field,
// newest first: the newest one that started from the value next sets back, or that assigned the person whom next
// takes off. It is -1 when there is none, or when a change of the run is one they hear of on its own, a mention.
func UndoStart(unread []Unread, next Change, recipient uuid.UUID) int {
	for i, p := range unread {
		if !Continues(p.Change, next) {
			continue
		}
		if slices.Contains(p.Mentions, recipient) {
			return -1
		}
		if p.Old == next.New || p.Field != "label" && p.New == recipient.String() {
			return i
		}
	}
	return -1
}

// RunChange is a change of the run a change back sets back, with who has read its inbox entry.
type RunChange struct {
	Change
	ReadBy []uuid.UUID
}

// QuickUndo tells whether next sets back its run soon enough to tell the person nothing of either: each change of the
// run that next goes on with was made by next's actor at most UndoWindow before next, and the person read none of them.
func QuickUndo(run []RunChange, next Change, recipient uuid.UUID) bool {
	for _, c := range run {
		if !Continues(c.Change, next) {
			continue
		}
		if c.Actor != next.Actor || next.At.Sub(c.At) > UndoWindow || slices.Contains(c.ReadBy, recipient) {
			return false
		}
	}
	return true
}
