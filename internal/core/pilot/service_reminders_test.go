package pilot

import (
	"strings"
	"testing"

	"kam/internal/core/reminders"
)

func TestReminderPlaceAsksForTheShortForm(t *testing.T) {
	place := reminderPlace(reminders.PilotTurn{Title: "Today"}, []string{"ATL"})
	for _, rule := range []string{"do as the prompt says instead", "One short headline line", "about 7 at most", "its key and its link",
		"two or three short sentences", "No greeting", `"Nothing due today."`, "only when the prompt asks for them", "first run", "ATL"} {
		if !strings.Contains(place, rule) {
			t.Errorf("the reminder's place lacks %q:\n%s", rule, place)
		}
	}
}

func TestNoticeKeepsAShortAnswerWhole(t *testing.T) {
	short := "Two items are due today.\n\n- ATL-1 Ship it\n- ATL-2 Test it"
	if got := notice(short); got != short {
		t.Errorf("a short answer was changed:\n%s", got)
	}
	report := "Week of 19–26 Dec.\n" + strings.Repeat("- ATL-1 a line of work that goes on for a while\n", 40)
	if got := notice(report); got != strings.TrimSpace(report) {
		t.Errorf("a weekly report of %d runes was cut:\n%s", len([]rune(report)), got)
	}
	long := "Lots due today.\n" + strings.Repeat("- ATL-1 a line of work that goes on for a while\n", 150)
	got := notice(long)
	if !strings.HasSuffix(got, "… _The rest is in the chat._") || len([]rune(got)) > noticeLength+40 {
		t.Errorf("a long answer was not cut with a pointer to the chat (%d runes):\n%s", len([]rune(got)), got)
	}
	if body := strings.TrimSuffix(got, "\n\n… _The rest is in the chat._"); !strings.HasSuffix(body, "while") {
		t.Errorf("a long answer was cut inside a line:\n%s", body)
	}
}
