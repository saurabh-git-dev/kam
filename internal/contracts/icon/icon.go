// Package icon is the one table of icons that statuses, labels, views and their columns use. Each icon is written
// once, with the emoji that Slack shows in its place, so neither can be added without the other.
package icon

type Group string

const (
	States   Group = "States"
	Planning Group = "Planning"
	Building Group = "Building"
	Review   Group = "Review and testing"
	Waiting  Group = "Waiting"
	Shipping Group = "Shipping"
	Finished Group = "Finished"
	Problems Group = "Problems"
	People   Group = "People and talk"
	General  Group = "General"
)

type Icon struct {
	Name  string
	Emoji string
	Group Group
	Words string
}

// icon needs every part, so an icon written without its emoji doesn't compile.
func icon(name, emoji string, group Group, words string) Icon {
	return Icon{Name: name, Emoji: emoji, Group: group, Words: words}
}

var byName = func() map[string]Icon {
	m := make(map[string]Icon, len(All))
	for _, one := range All {
		m[one.Name] = one
	}
	return m
}()

func Names() []string {
	names := make([]string, len(All))
	for i, one := range All {
		names[i] = one.Name
	}
	return names
}

func Emoji(name string) string {
	return byName[name].Emoji
}

func Prefixed(name, text string) string {
	if e := Emoji(name); e != "" {
		return e + " " + text
	}
	return text
}

// Signal marks what a line of Pilot or of kam's bot is, at its start: at most one on a line, and only to say what the
// line is. Work item states keep their own icons.
type Signal struct {
	Emoji string
	Means string
}

var (
	Done     = Signal{"✅", "done"}
	Reminder = Signal{"⏰", "a reminder"}
	Date     = Signal{"📅", "a date"}
	Looking  = Signal{"🔎", "looking into something"}
	Guess    = Signal{"💡", "a guess or a suggestion"}
	Question = Signal{"❓", "a question back"}
	Problem  = Signal{"⚠️", "a problem"}
	Link     = Signal{"🔗", "a link"}
)

var Signals = []Signal{Done, Reminder, Date, Looking, Guess, Question, Problem, Link}

// Mark puts a signal before a line.
func (s Signal) Mark(text string) string { return s.Emoji + " " + text }
