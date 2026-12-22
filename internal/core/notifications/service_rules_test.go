package notifications

import (
	"kam/internal/contracts/notify"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestPlaceValidate(t *testing.T) {
	timing := map[string]notify.Timing{"inbox": {}, "slack": {Bundle: notify.Item}, "web": {Bundle: notify.All}, "email": {LeastMinutes: 15, Bundle: notify.All}}
	ok := func(provider string, p Place) {
		t.Helper()
		if err := p.Validate(timing[provider]); err != nil {
			t.Errorf("%s %+v: %v", provider, p, err)
		}
	}
	bad := func(provider string, p Place) {
		t.Helper()
		if err := p.Validate(timing[provider]); err == nil {
			t.Errorf("%s %+v was accepted", provider, p)
		}
	}
	st := []string{"state"}
	ok("inbox", Place{Rules: []Rule{{Events: st}}})
	ok("slack", Place{Rules: []Rule{{EveryMinutes: 30, Events: []string{"mention watched"}, Priorities: []string{"urgent", "high"}, Relations: []string{"watching"}}}})
	ok("web", Place{Rules: nil})
	ok("email", Place{Rules: []Rule{{EveryMinutes: 1440, Events: st}}})
	ok("email", Place{Rules: []Rule{}})
	ok("email", Place{Rules: []Rule{{EveryMinutes: 15, Events: []string{"comment"}, Priorities: []string{"urgent"}}, {EveryMinutes: 1440, Events: st}}})
	bad("email", Place{Rules: []Rule{{EveryMinutes: 0, Events: st}}})
	bad("email", Place{Rules: []Rule{{EveryMinutes: 5, Events: st}}})
	bad("slack", Place{Rules: []Rule{{EveryMinutes: 1440, Events: st}}})
	bad("slack", Place{Rules: []Rule{{Events: []string{"mention"}}}})
	bad("slack", Place{Rules: []Rule{{Events: []string{"state", "state"}}}})
	bad("inbox", Place{Rules: []Rule{{}}})
	bad("inbox", Place{Rules: []Rule{{Events: st, Scope: "some"}}})
	off := false
	ok("inbox", Place{Rules: []Rule{{Events: st, Scope: "chosen", Enabled: &off}}})
	bad("inbox", Place{Rules: []Rule{{Events: st, Priorities: []string{"critical"}}}})
	bad("inbox", Place{Rules: []Rule{{Events: st, Relations: []string{"everyone"}}}})
	bad("inbox", Place{Rules: make([]Rule, MaxRules+1)})
}

func TestQuietValidate(t *testing.T) {
	for _, q := range []Quiet{{Start: "22:00", End: "08:00"}, {Days: []int32{1, 2, 3, 4, 5}, Start: "12:30", End: "13:30"}} {
		if err := q.Validate(); err != nil {
			t.Errorf("%+v: %v", q, err)
		}
	}
	for _, q := range []Quiet{{Start: "22:00", End: "22:00"}, {Start: "24:00", End: "08:00"}, {Start: "8:00", End: "09:00"}, {Days: []int32{7}, Start: "22:00", End: "08:00"}, {Days: []int32{1, 1}, Start: "22:00", End: "08:00"}} {
		if err := q.Validate(); err == nil {
			t.Errorf("%+v was accepted", q)
		}
	}
}

func TestEnumTagsMatch(t *testing.T) {
	tag := func(v any, field string) string {
		f, _ := reflect.TypeOf(v).FieldByName(field)
		return f.Tag.Get("enum")
	}
	for _, c := range []struct {
		got  string
		want []string
	}{
		{tag(Rule{}, "Events"), Events},
		{tag(Rule{}, "Priorities"), Priorities}, {tag(Rule{}, "Relations"), Relations},
	} {
		if c.got != strings.Join(c.want, ",") {
			t.Errorf("enum tag %q, want %q", c.got, strings.Join(c.want, ","))
		}
	}
	if f, _ := reflect.TypeFor[Rule]().FieldByName("Events"); f.Tag.Get("check") != "max="+strconv.Itoa(len(Events)) {
		t.Errorf("Events allows %d, the tag says %s", len(Events), f.Tag.Get("check"))
	}
}
