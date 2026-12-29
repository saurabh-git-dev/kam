package slack

import (
	"html"
	"kam/internal/contracts/kit/commands"
	"regexp"
	"strings"
)

var (
	slackToken = regexp.MustCompile(`<([^<>]+)>`)
	slackStyle = regexp.MustCompile(`(^|[\s(])(?:\*([^*\n]+)\*|_([^_\n]+)_|~([^~\n]+)~)($|[\s).,:;!?])`)
	blankSpace = regexp.MustCompile(`[ \t]+`)
	slackEmoji = regexp.MustCompile(`:([a-z0-9_+'-]+(?:::skin-tone-[2-6])?):`)
)

// plainText turns Slack markup into plain text for the rules, and removes the mention of the bot itself. Other
// people become commands.Member, and the emoji that Slack names, such as :+1:, their characters.
func plainText(text, bot string) string {
	text = slackToken.ReplaceAllStringFunc(text, func(token string) string {
		target, label, _ := strings.Cut(token[1:len(token)-1], "|")
		switch {
		case strings.HasPrefix(target, "@"):
			if target[1:] == bot {
				return " "
			}
			return commands.Member(target[1:])
		case strings.HasPrefix(target, "#"):
			if label == "" {
				return "a channel"
			}
			return "#" + label
		case strings.HasPrefix(target, "!"):
			return "@" + strings.TrimPrefix(label+strings.TrimPrefix(target, "!"), "@")
		case strings.HasPrefix(target, "mailto:"):
			return strings.TrimPrefix(target, "mailto:")
		}
		return target
	})
	// kam shows plain text, so bold and italic marks would stay visible. Code may need its symbols.
	if !strings.Contains(text, "`") {
		for range 2 { // Two marked words in a row share the space between them.
			text = slackStyle.ReplaceAllString(text, "$1$2$3$4$5")
		}
		text = slackEmoji.ReplaceAllStringFunc(text, func(name string) string { return emojiFromSlack(name[1 : len(name)-1]) })
	}
	text = blankSpace.ReplaceAllString(html.UnescapeString(text), " ")
	return strings.Trim(text, " \t\r\n,:;-–—")
}
