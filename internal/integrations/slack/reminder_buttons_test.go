package slack

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/assistant"
	"kam/internal/platform/support"

	"github.com/google/uuid"
)

func TestReminderButtonsFollowWhatPilotDid(t *testing.T) {
	id := uuid.New()
	here := &threadPlace{Channel: "C1", Thread: "1.000001", People: map[string]string{"Alex": "UALEX"}}
	raw, _ := json.Marshal(reminderButtons([]assistant.Action{{Reminder: id, Once: true, Item: "KAM-52", Others: []string{"KAM-53"}}}, here, time.Now()))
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
		raw, _ = json.Marshal(reminderButtons([]assistant.Action{action}, here, time.Now()))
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

// Every button under an answer stops working after a while, and a menu's values stay within Slack's 150 characters.
func TestReminderButtonsExpire(t *testing.T) {
	now := time.Now()
	here := &threadPlace{Channel: "C0123456789", Name: "a-long-channel-name-of-a-team", Thread: "1700000500.000001"}
	blocks := reminderButtons([]assistant.Action{{Reminder: uuid.New(), Once: true, Others: []string{"KAM-53"}}}, here, now)
	for _, block := range blocks {
		elements, _ := block["elements"].([]support.H)
		for _, element := range elements {
			values := []string{}
			if value, ok := element["value"].(string); ok {
				values = append(values, value)
			}
			options, _ := element["options"].([]support.H)
			for _, option := range options {
				value := option["value"].(string)
				if len(value) > 150 {
					t.Errorf("a menu value is longer than Slack takes: %d %s", len(value), value)
				}
				values = append(values, value)
			}
			for _, value := range values {
				var read reminderValue
				if json.Unmarshal([]byte(value), &read) != nil || read.Until != lasts(now, answerLife) {
					t.Errorf("a button works without end: %s", value)
				}
			}
		}
	}
	if expired(lasts(now, answerLife), now) || !expired(lasts(now, answerLife), now.Add(answerLife+time.Second)) || expired(0, now) {
		t.Error("a button's end is read wrong")
	}
	// Pressed after its end, a message others see keeps what it says, without its buttons.
	var pressed InteractionPayload
	pressed.Message.Blocks = append(blocks, support.H{"type": "section"})
	gone := expiredButtons(pressed)
	if kept := gone["blocks"].([]support.H); len(kept) != 3 || kept[1]["type"] != "section" || kept[2]["type"] != "context" {
		t.Errorf("an expired message: %v", gone)
	}
	pressed.Container.Ephemeral = true
	if gone := expiredButtons(pressed); gone["blocks"] != nil || gone["replace_original"] != true {
		t.Errorf("an expired message only the person sees: %v", gone)
	}
}
