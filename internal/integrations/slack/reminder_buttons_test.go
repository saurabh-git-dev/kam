package slack

import (
	"encoding/json"
	"strings"
	"testing"

	"kam/internal/contracts/assistant"

	"github.com/google/uuid"
)

func TestReminderButtonsFollowWhatPilotDid(t *testing.T) {
	id := uuid.New()
	here := &threadPlace{Channel: "C1", Thread: "1.000001", People: map[string]string{"Alex": "UALEX"}}
	raw, _ := json.Marshal(reminderButtons([]assistant.Action{{Reminder: id, Once: true, Item: "KAM-52", Others: []string{"KAM-53"}}}, here))
	for _, want := range []string{"Change time", "Tomorrow at 09:00", "Cancel", "Post here for everyone", "Here, only me", "💡 It is about KAM-52", "Use KAM-53"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the buttons miss %q: %s", want, raw)
		}
	}
	if strings.Contains(string(raw), "UALEX") {
		t.Errorf("a button carries the names of the question: %s", raw)
	}
	// Each place offers the other two, and a repeating reminder no new time.
	for want, action := range map[string]assistant.Action{
		"Here, only me|To me directly":          {Reminder: id, Posted: true},
		"Post here for everyone|To me directly": {Reminder: id, Posted: true, OnlyMe: true},
	} {
		raw, _ = json.Marshal(reminderButtons([]assistant.Action{action}, here))
		var labels []string
		for _, label := range []string{"Post here for everyone", "Here, only me", "To me directly"} {
			if strings.Contains(string(raw), label) {
				labels = append(labels, label)
			}
		}
		if strings.Contains(string(raw), "Change time") || strings.Join(labels, "|") != want {
			t.Errorf("%+v offers %v: %s", action, labels, raw)
		}
	}
}
