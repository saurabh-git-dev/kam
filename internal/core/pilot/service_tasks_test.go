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
		{ID: opus, Model: startModel, EffortLevels: []string{"low", "medium", "high"}},
	}
	names := func(list []TaskModel) (out string) {
		for _, m := range list {
			out += m.Model + ":" + m.Effort + " "
		}
		return out
	}
	for name, test := range map[string]struct {
		task string
		set  []Chosen
		have []ai.Available
		want string
	}{
		"nothing set uses the start model":       {TaskSummary, nil, available, startModel + ":low "},
		"nothing set, start model cannot answer": {TaskChat, nil, available[:1], "plain: "},
		"nothing can answer":                     {TaskChat, nil, nil, ""},
		"the set order, without what is gone":    {TaskGeneral, []Chosen{{plain, "high"}, {gone, ""}, {opus, "high"}}, available, "plain: " + startModel + ":high "},
		"what was set is gone, no other is used": {TaskGeneral, []Chosen{{gone, ""}}, available, ""},
	} {
		if got := names(taskModels(test.task, test.set, test.have)); got != test.want {
			t.Errorf("%s: got %q, want %q", name, got, test.want)
		}
	}
	// Levels that are not known are asked for as set.
	if got := fitEffort("max", ai.Available{}); got != "max" {
		t.Errorf("unknown levels gave %q", got)
	}
}
