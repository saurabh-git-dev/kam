package notifications

import (
	"kam/internal/contracts/points/notification"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestPlaceValidate(t *testing.T) {
	timing := map[string]notification.Timing{"inbox": {}, "chat": {Bundle: notification.Item, Digests: []string{notification.EveryDay, notification.EveryWeek}}, "web": {Bundle: notification.All},
		"email": {LeastMinutes: 15, Bundle: notification.All, Digests: []string{notification.EveryDay, notification.EveryWeek, notification.EveryMonth}}}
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
	minutes := func(m int32) *int32 { return &m }
	day := func(d int16) *int16 { return &d }
	ok("inbox", Place{Rules: []Rule{{Events: st}}})
	ok("chat", Place{Rules: []Rule{{Minutes: minutes(30), Events: []string{"mention watched"}, Priorities: []string{"urgent", "high"}, Relations: []string{"watching"}}}})
	ok("web", Place{Rules: nil})
	ok("email", Place{Rules: []Rule{}})
	ok("email", Place{Rules: []Rule{{Minutes: minutes(15), Events: []string{"comment"}, Priorities: []string{"urgent"}}, {Schedule: "every_day", At: "08:00", Events: st}}})
	ok("email", Place{Rules: []Rule{{Schedule: "every_week", Day: day(0), At: "17:30", Events: st}, {Schedule: "every_month", Day: day(31), At: "09:00", Events: st}}})
	ok("chat", Place{Rules: []Rule{{Schedule: "every_week", Day: day(6), At: "23:59", Events: st}}})
	bad("email", Place{Rules: []Rule{{Minutes: minutes(0), Events: st}}})
	bad("email", Place{Rules: []Rule{{Events: st}}})
	bad("email", Place{Rules: []Rule{{Minutes: minutes(5), Events: st}}})
	bad("email", Place{Rules: []Rule{{Minutes: minutes(1440), Events: st}}})
	bad("chat", Place{Rules: []Rule{{Schedule: "every_month", Day: day(1), At: "08:00", Events: st}}})
	bad("web", Place{Rules: []Rule{{Schedule: "every_day", At: "08:00", Events: st}}})
	bad("email", Place{Rules: []Rule{{Schedule: "every_day", Events: st}}})
	bad("email", Place{Rules: []Rule{{Schedule: "every_day", At: "24:00", Events: st}}})
	bad("email", Place{Rules: []Rule{{Schedule: "every_week", At: "08:00", Events: st}}})
	bad("email", Place{Rules: []Rule{{Schedule: "every_week", Day: day(7), At: "08:00", Events: st}}})
	bad("email", Place{Rules: []Rule{{Schedule: "every_month", Day: day(0), At: "08:00", Events: st}}})
	bad("email", Place{Rules: []Rule{{Schedule: "every_hour", Events: st}}})
	// What a schedule does not use is not kept.
	digest := Place{Rules: []Rule{{Schedule: "every_day", Minutes: minutes(60), Day: day(3), At: "08:00", Events: st}}}
	ok("email", digest)
	if r := digest.Rules[0]; r.Minutes != nil || r.Day != nil {
		t.Errorf("a daily digest kept %+v", r)
	}
	bad("chat", Place{Rules: []Rule{{Events: []string{"mention"}}}})
	bad("chat", Place{Rules: []Rule{{Events: []string{"state", "state"}}}})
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
