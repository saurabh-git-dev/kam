package decide

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRuns(t *testing.T) {
	state := func(id int64, old, next string) Change {
		return Change{ID: id, Item: task, Field: "state", Old: old, New: next}
	}
	mention := state(4, "review", "done")
	mention.Mentions = []uuid.UUID{ann}
	for _, one := range []struct {
		name    string
		changes []Change
		want    []int
	}{
		{"one change", []Change{state(1, "todo", "doing")}, []int{0}},
		{"a run", []Change{state(1, "todo", "doing"), state(2, "doing", "done"), state(3, "done", "review")}, []int{0, 0, 0}},
		{"back where it began starts again", []Change{state(1, "todo", "doing"), state(2, "doing", "todo")}, []int{0, 1}},
		{"a mention stands alone", []Change{state(1, "todo", "doing"), mention, state(5, "done", "x")}, []int{0, 1, 2}},
		{"other fields and items between", []Change{state(1, "todo", "doing"), {ID: 2, Item: task, Field: "priority", Old: "low", New: "high"},
			{ID: 3, Item: other, Field: "state", Old: "a", New: "b"}, state(4, "doing", "done")}, []int{0, 1, 2, 0}},
		{"labels by subject", []Change{{ID: 1, Item: task, Field: "label", New: "bug"}, {ID: 2, Item: task, Field: "label", New: "ui"},
			{ID: 3, Item: task, Field: "label", Old: "bug"}}, []int{0, 1, 2}},
	} {
		if got := Runs(one.changes, ann); !slices.Equal(got, one.want) {
			t.Errorf("%s: got %v, want %v", one.name, got, one.want)
		}
	}
}

func TestUndoRule(t *testing.T) {
	back := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	change := func(id int64, by uuid.UUID, ago time.Duration, old, next string) Change {
		return Change{ID: id, Item: task, Actor: by, Field: "state", Old: old, New: next, At: back.Add(-ago)}
	}
	// undone says which pending changes, oldest first, a change back takes away, or "kept" when it is told as usual.
	undone := func(pending []Change, read []int64, next Change) string {
		p := make([]Unread, len(pending))
		run := make([]RunChange, len(pending))
		for i, c := range pending {
			p[len(pending)-1-i] = Unread{Change: c}
			run[i] = RunChange{Change: c}
			if slices.Contains(read, c.ID) {
				run[i].ReadBy = []uuid.UUID{ann}
			}
		}
		start := UndoStart(p, next, ann)
		if start < 0 {
			return "kept"
		}
		from := p[start].ID
		run = slices.DeleteFunc(run, func(c RunChange) bool { return c.ID < from })
		if !QuickUndo(run, next, ann) {
			return "kept"
		}
		var gone []int64
		for _, c := range run {
			gone = append(gone, c.ID)
		}
		return strings.Trim(fmt.Sprint(gone), "[]")
	}
	for _, one := range []struct {
		name    string
		pending []Change
		read    []int64
		next    Change
		want    string
	}{
		{"set back by the same person within minutes", []Change{change(1, ben, 3*time.Minute, "todo", "done")}, nil,
			change(2, ben, 0, "done", "todo"), "1"},
		{"set back hours later", []Change{change(1, ben, 2*time.Hour, "todo", "done")}, nil,
			change(2, ben, 0, "done", "todo"), "kept"},
		{"only the last step set back", []Change{change(1, ben, 30*time.Minute, "todo", "doing"), change(2, ben, 2*time.Minute, "doing", "done")}, nil,
			change(3, ben, 0, "done", "doing"), "2"},
		{"set back by someone else", []Change{change(1, ben, 3*time.Minute, "todo", "done")}, nil,
			change(2, cat, 0, "done", "todo"), "kept"},
		{"read already", nil, nil, change(2, ben, 0, "done", "todo"), "kept"},
		{"a step between was read", []Change{change(1, ben, 3*time.Minute, "todo", "doing"), change(2, ben, 2*time.Minute, "doing", "done")}, []int64{2},
			change(3, ben, 0, "done", "todo"), "kept"},
		{"someone else changed it between", []Change{change(1, ben, 3*time.Minute, "todo", "doing"), change(2, cat, 2*time.Minute, "doing", "done")}, nil,
			change(3, ben, 0, "done", "todo"), "kept"},
		{"a run set back to its start", []Change{change(1, ben, 5*time.Minute, "todo", "doing"), change(2, ben, 2*time.Minute, "doing", "done")}, nil,
			change(3, ben, 0, "done", "todo"), "1 2"},
		{"not back to a value it had", []Change{change(1, ben, 3*time.Minute, "todo", "done")}, nil,
			change(2, ben, 0, "done", "review"), "kept"},
	} {
		if got := undone(one.pending, one.read, one.next); got != one.want {
			t.Errorf("%s: got %s, want %s", one.name, got, one.want)
		}
	}

	mentioned := change(1, ben, time.Minute, "todo", "done")
	mentioned.Field, mentioned.Mentions = "description", []uuid.UUID{ann}
	next := change(2, ben, 0, "done", "todo")
	next.Field = "description"
	if UndoStart([]Unread{{Change: mentioned}}, next, ann) != -1 {
		t.Error("a mention never folds")
	}
	assigned := Change{ID: 1, Item: task, Field: "assignee", Old: cat.String(), New: ann.String()}
	handed := Change{ID: 2, Item: task, Field: "assignee", Old: ann.String(), New: ben.String()}
	if UndoStart([]Unread{{Change: assigned}}, handed, ann) != 0 || UndoStart([]Unread{{Change: assigned}}, handed, cat) != -1 {
		t.Error("handing on undoes it for whom it assigned, only")
	}
	labelled := Change{ID: 1, Item: task, Field: "label", New: ann.String()}
	unlabelled := Change{ID: 2, Item: task, Field: "label", Old: ann.String(), New: "x"}
	if UndoStart([]Unread{{Change: labelled}}, unlabelled, ann) != -1 {
		t.Error("a label is never a person")
	}
	window := []RunChange{{Change: change(1, ben, UndoWindow, "todo", "done")}}
	if !QuickUndo(window, change(2, ben, 0, "done", "todo"), ann) {
		t.Error("ten minutes ago is still within the window")
	}
}
