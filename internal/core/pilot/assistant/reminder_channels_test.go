package assistant

import (
	"strings"
	"testing"

	"kam/internal/core/reminders"
)

func TestReminderChannels(t *testing.T) {
	got := ReminderChannels([]reminders.Channel{
		{Key: "slack", Name: "Slack", Words: []string{"DM", "Slack message"}, Available: true, Default: true},
		{Key: "web", Name: "Web push", Words: []string{"push", "push notification", "browser"}, Available: true,
			Why: "Push isn't turned on in any of your browsers. Turn it on in your notification settings, in the browser you want it in."},
		{Key: "email", Name: "Email", Words: []string{"mail"}, Why: "Email is currently not available."},
	})
	want := `Reminder channels in this system (the inbox always gets every reminder):
- slack "Slack" (also: DM, Slack message): available
- web "Web push" (also: push, push notification, browser): available
- email "Email" (also: mail): not available now

This person's channels:
- slack: reaches them, a default
- web: doesn't reach them. Say: "Push isn't turned on in any of your browsers. Turn it on in your notification settings, in the browser you want it in."
- email: not available in this system. Say: "Email is currently not available."
`
	if !strings.HasPrefix(got, want) {
		t.Fatalf("got:\n%s", got)
	}
	if !strings.Contains(got, "Use only these keys in channels.") || !strings.Contains(got, "say reminders can't be sent there") {
		t.Fatalf("no rules:\n%s", got)
	}
	if got := ReminderChannels(nil); !strings.Contains(got, "only to the inbox") {
		t.Fatalf("none: %s", got)
	}
}
