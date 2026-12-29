package decide

import (
	"testing"
	"time"

	"kam/internal/contracts/points/notification"

	"github.com/google/uuid"
)

func TestMatches(t *testing.T) {
	item := Item{Project: task, Priority: "high"}
	base := Rule{Enabled: true, Scope: "all", Events: []string{"state", "comment"}}
	with := func(change func(*Rule)) Rule {
		r := base
		change(&r)
		return r
	}
	for _, one := range []struct {
		name      string
		r         Rule
		event     string
		relations []string
		want      bool
	}{
		{"its event", base, "state", nil, true},
		{"another event", base, "title", nil, false},
		{"off", with(func(r *Rule) { r.Enabled = false }), "state", nil, false},
		{"its priority", with(func(r *Rule) { r.Priorities = []string{"high", "urgent"} }), "state", nil, true},
		{"another priority", with(func(r *Rule) { r.Priorities = []string{"low"} }), "state", nil, false},
		{"a chosen project", with(func(r *Rule) { r.Scope, r.Projects = "chosen", []uuid.UUID{task} }), "state", nil, true},
		{"another project", with(func(r *Rule) { r.Scope, r.Projects = "chosen", []uuid.UUID{other} }), "state", nil, false},
		{"none chosen", with(func(r *Rule) { r.Scope = "chosen" }), "state", nil, false},
		{"one of its relations", with(func(r *Rule) { r.Relations = []string{"assigned", "created"} }), "state", []string{"watching", "created"}, true},
		{"none of its relations", with(func(r *Rule) { r.Relations = []string{"assigned"} }), "state", []string{"watching"}, false},
	} {
		if got := one.r.Matches(one.event, item, one.relations); got != one.want {
			t.Errorf("%s: got %v", one.name, got)
		}
	}
}

func TestTakes(t *testing.T) {
	r := Rule{Enabled: true, Scope: "all", Events: []string{"reaction"}, Relations: []string{"assigned"}}
	if !r.Takes("reaction", Item{}) || r.Takes("comment", Item{}) || r.Matches("reaction", Item{}, nil) {
		t.Error("a rule takes its events whatever the relations, which Matches asks for")
	}
}

func TestAllows(t *testing.T) {
	right := Rule{Schedule: notification.EveryMinute, Minutes: ptr(0)}
	unset := Rule{Schedule: notification.EveryMinute}
	bundle := Rule{Schedule: notification.EveryMinute, Minutes: ptr(15)}
	monthly := Rule{Schedule: notification.EveryMonth}
	for _, one := range []struct {
		name string
		c    Channel
		r    Rule
		want bool
	}{
		{"right away where nothing is least", web, right, true},
		{"no minutes where nothing is least", web, unset, true},
		{"not right away where a bundle is least", email, right, false},
		{"no minutes where a bundle is least", email, unset, false},
		{"a bundle", email, bundle, true},
		{"an offered digest", email, monthly, true},
		{"a digest not offered", chat, monthly, false},
	} {
		if got := one.c.Allows(one.r); got != one.want {
			t.Errorf("%s: got %v", one.name, got)
		}
	}
	if !email.Usable(false) || !(Channel{Enabled: true, NeedsAccount: true}).Usable(true) ||
		(Channel{Enabled: true, NeedsAccount: true}).Usable(false) || (Channel{Enabled: true, Hidden: true}).Usable(true) {
		t.Error("Usable is wrong")
	}
}

func TestChoose(t *testing.T) {
	item := Item{Project: task, Priority: "none"}
	rule := func(position int, schedule string, minutes *int, at *time.Duration) Rule {
		return Rule{Position: position, Enabled: true, Scope: "all", Events: []string{"state"}, Schedule: schedule, Minutes: minutes, At: at}
	}
	right := rule(3, notification.EveryMinute, ptr(0), nil)
	hour := rule(1, notification.EveryMinute, ptr(60), nil)
	quarter := rule(2, notification.EveryMinute, ptr(15), nil)
	soon := rule(0, notification.EveryDay, nil, ptr(clock(15, 10)))
	late := rule(0, notification.EveryDay, nil, ptr(clock(23, 0)))
	unset := rule(5, notification.EveryMinute, nil, nil)
	for _, one := range []struct {
		name  string
		c     Channel
		rules []Rule
		want  int
		found bool
	}{
		{"none", web, nil, 0, false},
		{"right away wins", web, []Rule{hour, right}, 3, true},
		{"the soonest bundle", email, []Rule{hour, quarter}, 2, true},
		{"a digest sooner than a bundle", email, []Rule{hour, soon}, 0, true},
		{"a bundle sooner than a digest", email, []Rule{late, hour}, 1, true},
		{"the first of two alike", email, []Rule{rule(4, notification.EveryMinute, ptr(60), nil), hour}, 1, true},
		{"one the channel cannot send", email, []Rule{right}, 0, false},
		{"minutes left out sort before right away, as NULL", web, []Rule{right, unset}, 5, true},
		{"a channel that is off", Channel{Kind: "off"}, []Rule{right}, 0, false},
	} {
		got, ok := Choose(one.c, one.rules, "state", item, nil, now, time.UTC)
		if ok != one.found || ok && got.Position != one.want {
			t.Errorf("%s: got %d %v", one.name, got.Position, ok)
		}
	}
}
