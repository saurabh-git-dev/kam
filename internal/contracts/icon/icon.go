// Package icon is the one table of icons that statuses, labels, views and their columns use. Each icon is written
// once, with the emoji that Slack shows in its place, so neither can be added without the other.
package icon

// Group is where the picker shows an icon.
type Group string

// The groups, in the picker's order.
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

// Icon is one icon: its name, as stored on a status or label, its emoji, its group and its search words.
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

// Names are the names of every icon, in the table's order.
func Names() []string {
	names := make([]string, len(All))
	for i, one := range All {
		names[i] = one.Name
	}
	return names
}

// Emoji is the emoji of an icon, or "" for a name that is not in the table.
func Emoji(name string) string {
	return byName[name].Emoji
}

// Prefixed is text with its icon's emoji in front, as Slack shows a status or label: "👀 In Review".
func Prefixed(name, text string) string {
	if e := Emoji(name); e != "" {
		return e + " " + text
	}
	return text
}
