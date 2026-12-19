package slack

import (
	"net/url"
	"strings"

	"kam/internal/platform/support"
)

// Pieces of Block Kit, the blocks Slack's messages, cards and dialogs are made of.

func Plain(text string) support.H { return support.H{"type": "plain_text", "text": text} }

func CardText(text string) support.H { return support.H{"type": "text", "text": text} }

func RichBlock(elements ...support.H) support.H {
	return support.H{"type": "rich_text", "elements": elements}
}

func Tag(text, color string) support.H {
	if color == "" {
		color = "gray"
	}
	return support.H{"type": "tag", "text": support.Cut(text, 75), "color": color}
}

const DescriptionLimit = 3000

func Bold(text string) support.H {
	return support.H{"type": "text", "text": text, "style": support.H{"bold": true}}
}

func Link(raw, label string) support.H {
	label = support.Cut(label, 160)
	destination, err := url.Parse(raw)
	if err != nil || (destination.Scheme != "https" && destination.Scheme != "http") || destination.Hostname() == "" || destination.User != nil {
		return CardText(label)
	}
	return support.H{"type": "link", "url": raw, "text": label}
}

func Note(text string) support.H {
	return support.H{"type": "context", "elements": []support.H{Plain(text)}}
}

func Row(elements ...support.H) support.H {
	return support.H{"type": "rich_text_section", "elements": elements}
}

func TableText(text string) support.H {
	if text == "" {
		text = "—"
	}
	return support.H{"type": "raw_text", "text": support.Cut(text, 60)}
}

func OneLine(text string) string { return strings.Join(strings.Fields(text), " ") }
