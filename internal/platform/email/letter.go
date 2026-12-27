package email

import (
	"bytes"
	_ "embed"
	"html/template"
	"strings"
)

// Letter is one email in the layout every message shares: who it is from, what kind it is, a title, its parts, at
// most one button, and a footer that says why it came.
type Letter struct {
	// Brand, Logo and Site are of the sender: its name, the address of its square picture and the host people know it
	// by. Whoever sends the letter fills them.
	Brand, Logo, Site string
	// Subject is the subject line, which leads with the kind where that helps in a list of mail.
	Subject string
	// Kind says what the email is, such as Reminder, and Meta what goes beside it, such as when it was set.
	Kind, Meta string
	Tone       Tone
	Title      string
	Parts      []Part
	Button     Link
	// After is the small print under the button.
	After string
	// Why says why the person got it, and Links are what they can do about it.
	Why   string
	Links []Link
}

type Link struct{ Label, URL string }

// Tone colors the kind line.
type Tone string

const (
	Neutral Tone = "#4a5560"
	Good    Tone = "#1f6b3a"
	Info    Tone = "#1d4f91"
	Warn    Tone = "#8a5a00"
	Bad     Tone = "#9b1c1c"
	Special Tone = "#5b3ea6"
)

// Part is one block of a letter. Exactly one of its fields is set.
type Part struct {
	// Text is Markdown, of which paragraphs, lists, bold, code and links are shown; the rest stays as written.
	Text string
	// Small is a line of small print.
	Small string
	// Code is a code to type, shown large.
	Code string
	// Quote is what someone wrote, as plain text.
	Quote   string
	Item    *Item
	Steps   []string
	Group   *Group
	Numbers []Number
}

// Item is a work item or the like: a line above it, its title, and short facts such as its state.
type Item struct {
	Above, Title, URL string
	Facts             []string
}

// Group is a heading with lines under it, each with a time or the like at its end.
type Group struct {
	Title, Sub, URL string
	Lines           []Line
}

type Line struct{ Text, At string }

type Number struct{ Value, Label string }

//go:embed letter.html
var letterHTML string

var letterTemplate = template.Must(template.New("letter").Funcs(template.FuncMap{
	"rich": rich,
	// A picture is a web address, or a PNG written out in the page for a preview without a server.
	"picture": func(address string) template.URL {
		if strings.HasPrefix(address, "data:image/png;base64,") {
			return template.URL(address)
		}
		return template.URL(safeAddress(address))
	},
	"color": func(t Tone) template.CSS { return template.CSS(t.orNeutral()) },
}).Parse(letterHTML))

func safeAddress(address string) string {
	if strings.HasPrefix(address, "https://") || strings.HasPrefix(address, "http://") {
		return address
	}
	return ""
}

func (t Tone) orNeutral() Tone {
	switch t {
	case Good, Info, Warn, Bad, Special:
		return t
	}
	return Neutral
}

// Render writes the letter as HTML and as the plain text that goes with it.
func (l Letter) Render() (html, text string, err error) {
	var out bytes.Buffer
	if err := letterTemplate.Execute(&out, l); err != nil {
		return "", "", err
	}
	return out.String(), l.text(), nil
}

func (l Letter) text() string {
	var b strings.Builder
	line := func(parts ...string) { b.WriteString(strings.Join(parts, "") + "\n") }
	head := l.Kind
	if l.Meta != "" {
		head += " · " + l.Meta
	}
	line(head)
	line(l.Title)
	for _, p := range l.Parts {
		line()
		switch {
		case p.Text != "":
			line(strings.TrimSpace(p.Text))
		case p.Small != "":
			line(p.Small)
		case p.Code != "":
			line(p.Code)
		case p.Quote != "":
			line("> ", strings.ReplaceAll(strings.TrimSpace(p.Quote), "\n", "\n> "))
		case p.Item != nil:
			if p.Item.Above != "" {
				line(p.Item.Above)
			}
			line(p.Item.Title)
			if len(p.Item.Facts) > 0 {
				line(strings.Join(p.Item.Facts, " · "))
			}
			if p.Item.URL != "" {
				line(p.Item.URL)
			}
		case len(p.Steps) > 0:
			for _, step := range p.Steps {
				line("- ", step)
			}
		case p.Group != nil:
			title := p.Group.Title
			if p.Group.Sub != "" {
				title += " · " + p.Group.Sub
			}
			line(title)
			for _, one := range p.Group.Lines {
				if one.At != "" {
					line("- ", one.Text, " (", one.At, ")")
				} else {
					line("- ", one.Text)
				}
			}
		case len(p.Numbers) > 0:
			facts := make([]string, len(p.Numbers))
			for i, n := range p.Numbers {
				facts[i] = n.Value + " " + n.Label
			}
			line(strings.Join(facts, " · "))
		}
	}
	if l.Button.URL != "" {
		line()
		line(l.Button.Label, ": ", l.Button.URL)
	}
	if l.After != "" {
		line()
		line(l.After)
	}
	line()
	line("--")
	if l.Why != "" {
		line(l.Why)
	}
	for _, link := range l.Links {
		line(link.Label, ": ", link.URL)
	}
	foot := l.Brand
	if l.Site != "" {
		foot += " · " + l.Site
	}
	line(foot)
	return b.String()
}
