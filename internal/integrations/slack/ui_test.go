package slack

import (
	"testing"
)

// Each status and label shows its icon's emoji from the icon table; an unknown icon shows none.
func TestSlackItemFields(t *testing.T) {
	for want, item := range map[string]slackItemSummary{
		"": {},
		"🚧 In QA  ·  🔸 Medium priority  ·  🐛 Defect  ·  👀 Review  ·  🏷️ Ops: &lt;EU&gt;  ·  Module: API": {
			State: "In QA", StateGroup: "started", StateIcon: "progress", Priority: "medium", Module: "API", Labels: []string{"bug:Defect", "review:Review", "tag:Ops: <EU>"}},
		"✅ Done  ·  Due Wed 1 Jan 2020":                           {State: "Done", StateGroup: "completed", StateIcon: "done", Priority: "none", Due: "2020-01-01"},
		"Todo  ·  ⏰ Due Wed 1 Jan 2020 (overdue)":                 {State: "Todo", StateGroup: "unstarted", StateIcon: "gone", Due: "2020-01-01"},
		"a  ·  b  ·  c  ·  d  ·  e  ·  f  ·  g  ·  h  ·  +2 more": {Labels: []string{":a", ":b", ":c", ":d", ":e", ":f", ":g", ":h", ":i", ":j"}},
	} {
		if got := item.fields(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
