package assistant

import (
	"strings"

	"kam/internal/core/reminders"
)

// ReminderChannels tells the model which channels can send this person's reminders, by the keys the reminder tools
// take, so that it reads "push notification" as web push and words a refusal the way the server would. The server
// still refuses whatever doesn't work.
func ReminderChannels(list []reminders.Channel) string {
	if len(list) == 0 {
		return "Reminder channels in this system: none. Reminders go only to the inbox; leave channels out.\n"
	}
	var b strings.Builder
	b.WriteString("Reminder channels in this system (the inbox always gets every reminder):\n")
	for _, one := range list {
		b.WriteString("- " + one.Key + " " + quoted(one.Name))
		if len(one.Words) > 0 {
			b.WriteString(" (also: " + strings.Join(one.Words, ", ") + ")")
		}
		if one.Available {
			b.WriteString(": available\n")
		} else {
			b.WriteString(": not available now\n")
		}
	}
	b.WriteString("\nThis person's channels:\n")
	for _, one := range list {
		b.WriteString("- " + one.Key + ": " + reachLine(one) + "\n")
	}
	b.WriteString("\nUse only these keys in channels. Match the person's words to a key by its name or its other words.\n" +
		"If a channel they ask for doesn't work, save nothing: say why in one sentence, in the words above, and offer the channels that reach them, or the inbox alone.\n" +
		"For a channel not listed, say reminders can't be sent there.\n")
	return b.String()
}

func reachLine(one reminders.Channel) string {
	switch {
	case !one.Available:
		return "not available in this system. Say: " + quoted(one.Why)
	case one.Why != "":
		return "doesn't reach them. Say: " + quoted(one.Why)
	case one.Default:
		return "reaches them, a default"
	}
	return "reaches them"
}

func quoted(text string) string { return `"` + line(text) + `"` }
