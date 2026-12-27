package decide

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

var (
	ann   = uuid.MustParse("00000000-0000-4000-8000-00000000000a")
	ben   = uuid.MustParse("00000000-0000-4000-8000-00000000000b")
	cat   = uuid.MustParse("00000000-0000-4000-8000-00000000000c")
	task  = uuid.MustParse("00000000-0000-4000-8000-0000000000f1")
	other = uuid.MustParse("00000000-0000-4000-8000-0000000000f2")
)

func TestEvent(t *testing.T) {
	for _, one := range []struct {
		name string
		c    Change
		ties Ties
		want string
	}{
		{"mention of a watcher", Change{Field: "comment", Mentions: []uuid.UUID{ann}}, Ties{Watching: true}, "mention watched"},
		{"mention of someone else", Change{Field: "comment", Mentions: []uuid.UUID{ann}}, Ties{}, "mention unwatched"},
		{"a mention wins over an assignment", Change{Field: "assignee", New: ann.String(), Mentions: []uuid.UUID{ann}}, Ties{}, "mention unwatched"},
		{"created", Change{Field: "created"}, Ties{}, "assignment"},
		{"assigned to them", Change{Field: "assignee", New: ann.String()}, Ties{}, "assignment"},
		{"also assigned to them", Change{Field: "also assigned", New: ann.String()}, Ties{}, "assignment"},
		{"assigned to another", Change{Field: "assignee", New: ben.String()}, Ties{}, "assignee"},
		{"blocked either way", Change{Field: "blocked", New: "blocked"}, Ties{}, "unblocked"},
		{"due reminder", Change{Field: "reminder", New: "due soon"}, Ties{}, "due_reminder"},
		{"overdue reminder", Change{Field: "reminder", New: "overdue"}, Ties{}, "overdue_reminder"},
		{"comment", Change{Field: "comment"}, Ties{}, "comment"},
		{"reply in their thread", Change{Field: "comment"}, Ties{InThread: true}, "reply"},
		{"thread does not touch other fields", Change{Field: "state"}, Ties{InThread: true}, "state"},
		{"reaction", Change{Field: "reaction"}, Ties{}, "reaction"},
		{"custom field", Change{Field: "field:size"}, Ties{}, "other"},
		{"moved", Change{Field: "moved"}, Ties{}, "other"},
		{"merge held", Change{Field: "merge"}, Ties{}, "other"},
	} {
		if got := Event(one.c, ann, one.ties); got != one.want {
			t.Errorf("%s: got %q, want %q", one.name, got, one.want)
		}
	}
}

func TestRelations(t *testing.T) {
	for _, one := range []struct {
		name string
		c    Change
		ties Ties
		want []string
	}{
		{"none", Change{Field: "state"}, Ties{}, nil},
		{"all", Change{Field: "state", Mentions: []uuid.UUID{ann}}, Ties{Assigned: true, Watching: true, Created: true}, []string{"assigned", "watching", "mentioned", "created"}},
		{"assigned by this change", Change{Field: "also assigned", New: ann.String()}, Ties{}, []string{"assigned"}},
		{"another assigned", Change{Field: "assignee", New: ben.String()}, Ties{Watching: true}, []string{"watching"}},
	} {
		if got := Relations(one.c, ann, one.ties); !slices.Equal(got, one.want) {
			t.Errorf("%s: got %v, want %v", one.name, got, one.want)
		}
	}
}

func TestWhoHears(t *testing.T) {
	for _, one := range []struct {
		c    Change
		want bool
	}{
		{Change{Field: "state", Via: "web"}, true},
		{Change{Field: "merge", Via: "web"}, true},
		{Change{Field: "reminder"}, false},
		{Change{Field: "code"}, false},
		{Change{Field: "comment edited"}, false},
		{Change{Field: "comment edited", Mentions: []uuid.UUID{ben}}, true},
		{Change{Field: "comment deleted"}, false},
		{Change{Field: "comment restored"}, false},
		{Change{Field: "state", Via: "import"}, false},
		{Change{Field: "state", Via: "restore"}, false},
	} {
		if Notifies(one.c) != one.want {
			t.Errorf("Notifies(%+v) is not %v", one.c, one.want)
		}
	}
	left := Change{Field: "module", Old: "m1"}
	if !Dissolved(left, false) || Dissolved(left, true) || Dissolved(Change{Field: "module", New: "m2", Old: "m1"}, false) ||
		Dissolved(Change{Field: "state", Old: "a"}, false) {
		t.Error("Dissolved is wrong")
	}
	if !Receives(false, false, false) || Receives(true, false, true) || Receives(true, true, false) || !Receives(true, true, true) {
		t.Error("Receives is wrong")
	}
	if got := AddedMentions([]uuid.UUID{ann}, []uuid.UUID{ann, ben, cat}); !slices.Equal(got, []uuid.UUID{ben, cat}) {
		t.Errorf("AddedMentions: %v", got)
	}
	r := AsReaction(Change{Field: "comment", Actor: ann, Mentions: []uuid.UUID{ben}}, cat)
	if r.Field != "reaction" || r.Actor != cat || r.Mentions != nil {
		t.Errorf("AsReaction: %+v", r)
	}
	for field, want := range map[string]string{"created": "item.created", "comment": "comment.created", "state": "item.changed"} {
		if got := WebhookEvent(field); got != want {
			t.Errorf("WebhookEvent(%s) = %s", field, got)
		}
	}
}

func TestContinues(t *testing.T) {
	a := func(id int64, field, old, new string) Change {
		return Change{ID: id, Item: task, Field: field, Old: old, New: new}
	}
	for _, one := range []struct {
		name string
		a, b Change
		want bool
	}{
		{"same field later", a(1, "state", "todo", "doing"), a(2, "state", "doing", "done"), true},
		{"earlier", a(2, "state", "", ""), a(1, "state", "", ""), false},
		{"other item", a(1, "state", "", ""), Change{ID: 2, Item: other, Field: "state"}, false},
		{"other field", a(1, "state", "", ""), a(2, "priority", "", ""), false},
		{"custom field", a(1, "field:size", "", "s"), a(2, "field:size", "s", "m"), true},
		{"comments never", a(1, "comment", "", "x"), a(2, "comment", "", "y"), false},
		{"same person added twice", a(1, "also assigned", "", "p1"), a(2, "also assigned", "", "p1"), true},
		{"added then removed", a(1, "also assigned", "", "p1"), a(2, "also assigned", "p1", ""), true},
		{"another person", a(1, "also assigned", "", "p1"), a(2, "also assigned", "", "p2"), false},
		{"assignee handed on", a(1, "assignee", "p1", "p2"), a(2, "assignee", "p2", "p3"), true},
		{"label removed", a(1, "label", "", "bug"), a(2, "label", "bug", ""), true},
		{"other label", a(1, "label", "", "bug"), a(2, "label", "", "ui"), false},
		{"empty never matches empty", a(1, "label", "", ""), a(2, "label", "", ""), false},
	} {
		if got := Continues(one.a, one.b); got != one.want {
			t.Errorf("%s: got %v", one.name, got)
		}
	}
}

func TestUndoesAndMerges(t *testing.T) {
	first := Change{ID: 1, Item: task, Field: "state", Old: "todo", New: "doing"}
	back := Change{ID: 2, Item: task, Field: "state", Old: "doing", New: "todo"}
	on := Change{ID: 2, Item: task, Field: "state", Old: "doing", New: "done"}
	if !Undoes(first, first, back, ann) || Undoes(first, first, on, ann) {
		t.Error("a state set back undoes, one set on does not")
	}
	if Merges(first, first, back, ann) || !Merges(first, first, on, ann) {
		t.Error("a state set on merges, one set back does not")
	}
	mentioned := first
	mentioned.Mentions = []uuid.UUID{ann}
	if Undoes(mentioned, mentioned, back, ann) || Merges(mentioned, mentioned, on, ann) {
		t.Error("a mention never folds")
	}
	on.Mentions = []uuid.UUID{ann}
	if Merges(first, first, on, ann) {
		t.Error("a change that mentions them stands alone")
	}
	assigned := Change{ID: 1, Item: task, Field: "assignee", Old: cat.String(), New: ann.String()}
	handed := Change{ID: 2, Item: task, Field: "assignee", Old: ann.String(), New: ben.String()}
	if !Undoes(assigned, assigned, handed, ann) || Undoes(assigned, assigned, handed, cat) {
		t.Error("handing on undoes it for whom it assigned, only")
	}
	labelled := Change{ID: 1, Item: task, Field: "label", New: ann.String()}
	unlabelled := Change{ID: 2, Item: task, Field: "label", Old: ann.String(), New: "x"}
	if Undoes(labelled, labelled, unlabelled, ann) {
		t.Error("a label is never a person")
	}
}

func TestFollowersAt(t *testing.T) {
	now := []Follower{
		{Person: ann, Watching: true, Assigned: true},
		{Person: ben, Watching: false, Watcher: true, Assigned: true},
		{Person: cat, Watching: true, Watcher: true},
	}
	for _, one := range []struct {
		name  string
		later []Change
		want  []Follower
	}{
		{"nothing since", nil, now},
		{"assigned since", []Change{{New: ann.String()}}, now[1:]},
		{"a watcher assigned since still watches", []Change{{New: cat.String()}}, now},
		{"handed on since", []Change{{Old: ann.String(), New: ben.String()}}, []Follower{now[0], {Person: ben, Watcher: true}, now[2]}},
		{"taken off since", []Change{{Old: other.String()}}, append(slices.Clone(now), Follower{Person: other, Watching: true, Assigned: true})},
		{"taken off, then assigned again", []Change{{New: ann.String()}, {Old: ann.String()}}, now},
	} {
		got := FollowersAt(now, one.later)
		want := slices.Clone(one.want)
		slices.SortFunc(want, func(a, b Follower) int { return strings.Compare(a.Person.String(), b.Person.String()) })
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %+v, want %+v", one.name, got, want)
		}
	}
}

func TestRecipients(t *testing.T) {
	followers := []Follower{{Person: ann, Watching: true}, {Person: ben}, {Person: cat, Watching: true}}
	for _, one := range []struct {
		name                 string
		c                    Change
		undone, told, thread []uuid.UUID
		want                 []uuid.UUID
	}{
		{"watchers but the actor", Change{Field: "state", Actor: cat}, nil, nil, nil, []uuid.UUID{ann}},
		{"blocking tells nobody", Change{Field: "blocked", New: "blocked"}, nil, nil, nil, nil},
		{"unblocking tells", Change{Field: "blocked", New: "unblocked", Actor: cat}, nil, nil, nil, []uuid.UUID{ann}},
		{"whom it assigns, though not watching", Change{Field: "assignee", New: ben.String(), Actor: cat}, nil, nil, nil, []uuid.UUID{ann, ben}},
		{"not whom it undid", Change{Field: "state", Actor: cat}, []uuid.UUID{ann}, nil, nil, nil},
		{"the way back to whom an alert told", Change{Field: "state", Actor: cat}, []uuid.UUID{ann}, []uuid.UUID{ben, cat}, nil, []uuid.UUID{ben}},
		{"mentions, the actor too", Change{Field: "comment", Actor: cat, Mentions: []uuid.UUID{cat, ben}}, nil, nil, nil, []uuid.UUID{ann, ben, cat}},
		{"thread of a comment", Change{Field: "comment", Actor: cat}, nil, nil, []uuid.UUID{ben}, []uuid.UUID{ann, ben}},
		{"thread only for comments", Change{Field: "state", Actor: cat}, nil, nil, []uuid.UUID{ben}, []uuid.UUID{ann}},
	} {
		if got := Recipients(one.c, followers, one.undone, one.told, one.thread); !slices.Equal(got, one.want) {
			t.Errorf("%s: got %v, want %v", one.name, got, one.want)
		}
	}
}
