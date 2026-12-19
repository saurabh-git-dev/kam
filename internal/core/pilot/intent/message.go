// Package intent works out what a plain message to Pilot asks for. It uses rules only: no AI, database or Slack calls.
package intent

import (
	"html"
	"regexp"
	"slices"
	"strings"
)

var (
	slackToken = regexp.MustCompile(`<([^<>]+)>`)
	itemKey    = regexp.MustCompile(`(?i)\b[A-Z]{2,6}-[0-9]{1,18}\b`)
	codeText   = regexp.MustCompile("(?s)```.*?```|`[^`]*`")
	quotedLine = regexp.MustCompile(`(?m)^\s*(?:>|&gt;).*$`)
	webAddress = regexp.MustCompile(`https?://\S+`)
	personMark = regexp.MustCompile(`@([UW][A-Z0-9]{3,31})\b`)
	slackStyle = regexp.MustCompile(`(^|[\s(])(?:\*([^*\n]+)\*|_([^_\n]+)_|~([^~\n]+)~)($|[\s).,:;!?])`)
	blankSpace = regexp.MustCompile(`[ \t]+`)

	// Anything that looks like a credential is never stored or repeated.
	credential = regexp.MustCompile(`(?i)xox[abeprs]-[\w-]{10,}|xapp-[\w-]{10,}|gh[pousr]_\w{20,}|github_pat_\w{20,}|AKIA[0-9A-Z]{16}|sk-[\w-]{20,}|-----BEGIN [A-Z ]*PRIVATE KEY|eyJ[\w-]{10,}\.[\w-]{10,}\.[\w-]{10,}|https?://[^\s/:@]+:[^\s/@]+@|\b(?:password|passwd|secret|api[ _-]?key|token)\s*(?:is|[:=])\s*\S*[0-9]\S*`)
)

// Clean turns Slack markup into plain text and removes the mention of Pilot itself. Other people stay as @U123.
func Clean(text, bot string) string {
	text = slackToken.ReplaceAllStringFunc(text, func(token string) string {
		target, label, _ := strings.Cut(token[1:len(token)-1], "|")
		switch {
		case strings.HasPrefix(target, "@"):
			if target[1:] == bot {
				return " "
			}
			return target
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
	}
	text = blankSpace.ReplaceAllString(html.UnescapeString(text), " ")
	return strings.Trim(text, " \t\r\n,:;-–—")
}

// visible hides code, quotes and web addresses, which say nothing about what the sender wants.
func visible(text string) string {
	text = codeText.ReplaceAllString(text, " ")
	text = quotedLine.ReplaceAllString(text, " ")
	return webAddress.ReplaceAllString(text, "link")
}

// Keys lists the strings that look like work item keys, such as ATL-42. "UTF-8" looks like one too, so the caller
// decides which exist.
func Keys(text string) []string {
	var keys []string
	for _, key := range itemKey.FindAllString(visible(text), -1) {
		if key = strings.ToUpper(key); !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys
}

// People lists the Slack members mentioned in a cleaned message.
func People(text string) []string {
	var people []string
	for _, match := range personMark.FindAllStringSubmatch(text, -1) {
		if !slices.Contains(people, match[1]) {
			people = append(people, match[1])
		}
	}
	return people
}

// NamePeople replaces @U123 with the person's name.
func NamePeople(text string, names map[string]string) string {
	return personMark.ReplaceAllStringFunc(text, func(mark string) string {
		if name := names[mark[1:]]; name != "" {
			return "@" + name
		}
		return "@someone"
	})
}
