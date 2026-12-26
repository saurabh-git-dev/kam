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
	for _, want := range []string{"Change time", "Tomorrow at 09:00", "Cancel", "Post here instead", "💡 It is about KAM-52", "Use KAM-53"} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("the buttons miss %q: %s", want, raw)
		}
	}
	if strings.Contains(string(raw), "UALEX") {
		t.Errorf("a button carries the names of the question: %s", raw)
	}
	// A repeating reminder posted here offers neither a new time nor posting here again.
	raw, _ = json.Marshal(reminderButtons([]assistant.Action{{Reminder: id, Posted: true}}, here))
	if strings.Contains(string(raw), "Change time") || strings.Contains(string(raw), "Post here") || !strings.Contains(string(raw), "Only me instead") {
		t.Errorf("a posted repeating reminder: %s", raw)
	}
}
