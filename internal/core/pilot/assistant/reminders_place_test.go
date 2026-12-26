package assistant

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestReminderShownHereToThePersonAlone(t *testing.T) {
	who := Caller{Here: Here{Kind: "slack", Place: json.RawMessage(`{"channel":"C1"}`)}}
	for raw, refused := range map[string]string{
		`{"only_me":true}`: "only_me goes with post_here",
		`{"post_here":true,"only_me":true,"mention":["Alex"]}`: "mentions nobody",
		`{"post_here":true,"only_me":true}`:                    "",
	} {
		var in reminderInput
		if err := json.Unmarshal([]byte(raw), &in); err != nil {
			t.Fatal(err)
		}
		ch, err := in.change(who)
		if refused != "" {
			if err == nil || !strings.Contains(err.Error(), refused) {
				t.Errorf("%s: %v, want %q", raw, err, refused)
			}
			continue
		}
		if err != nil || ch.Places == nil || !strings.Contains(string((*ch.Places)["slack"]), `"only_me":true`) {
			t.Errorf("%s: %v %v", raw, ch.Places, err)
		}
	}
}
