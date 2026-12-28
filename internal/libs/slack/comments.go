package slack

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"kam/internal/platform/support"
)

// halfLink is a link or mention that a cut left without its end.
var halfLink = regexp.MustCompile(`!?\[[^\]\n]*(?:\]?|\]\([^)\n]*)$`)

// CutMarkdown is the start of a text in at most about limit characters, and whether that leaves something out. It ends
// after a line, or in a long last line after a word, without half a link.
func CutMarkdown(text string, limit int) (string, bool) {
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) <= limit {
		return text, false
	}
	start := string([]rune(boldLines(text))[:limit])
	if line := strings.LastIndexByte(start, '\n'); line > len(start)/2 {
		return strings.TrimSpace(start[:line]), true
	}
	if space := strings.LastIndexAny(start, " \n"); space > len(start)/2 {
		start = start[:space]
	}
	start = strings.TrimSpace(halfLink.ReplaceAllString(start, ""))
	if last := start[strings.LastIndexByte(start, '\n')+1:]; strings.Count(last, "**")%2 == 1 {
		start += "**"
	}
	return start + "…", true
}

// WholeComment shows a comment with all its formatting. While `table` is true, the first table becomes a real one.
func WholeComment(comment string, table *bool) []support.H {
	return commentBlocks(comment, "Table in the comment", false, table, func(text string) []support.H { return Markdown(strings.TrimSpace(text)) })
}
