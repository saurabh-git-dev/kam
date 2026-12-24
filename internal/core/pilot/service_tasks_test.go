package pilot

import (
	"testing"

	"kam/internal/core/ai"

	"github.com/google/uuid"
)

func TestTaskModels(t *testing.T) {
	plain, opus, gone := uuid.New(), uuid.New(), uuid.New()
	available := []ai.Available{
		{ID: plain, Model: "plain", EffortLevels: []string{}},
		{ID: opus, Model: "opus", EffortLevels: []string{"low", "medium", "high"}},
	}
	names := func(list []TaskModel) (out string) {
		for _, m := range list {
			out += m.Model + ":" + m.Effort + " "
		}
		return out
	}
	for name, test := range map[string]struct {
		set  []Chosen
		have []ai.Available
		want string
	}{
		"nothing set, nothing used":              {nil, available, ""},
		"the set order, without what is gone":    {[]Chosen{{plain, "high"}, {gone, ""}, {opus, "high"}}, available, "plain: opus:high "},
		"what was set is gone, no other is used": {[]Chosen{{gone, ""}}, available, ""},
		"what was set cannot answer":             {[]Chosen{{opus, "low"}}, available[:1], ""},
	} {
		if got := names(taskModels(test.set, test.have)); got != test.want {
			t.Errorf("%s: got %q, want %q", name, got, test.want)
		}
	}
	// Levels that are not known are asked for as set.
	if got := fitEffort("max", ai.Available{}); got != "max" {
		t.Errorf("unknown levels gave %q", got)
	}
}
