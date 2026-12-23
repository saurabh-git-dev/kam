package slack

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// boldLines ends bold text at each line break it goes over and starts it again on the next line, because the text is
// formatted line by line. As in Markdown, bold does not go past an empty line, a list item, a heading or code.
func boldLines(text string) string {
	if !strings.Contains(text, "**") {
		return text
	}
	lines := strings.Split(text, "\n")
	fenced := false
	for i, line := range lines {
		if markdownFence(line) {
			fenced = !fenced
		}
		if fenced || markdownFence(line) || markdownHeading.MatchString(line) || markdownRule.MatchString(line) || !opensBold(line) {
			continue
		}
		end := boldEnd(lines, i)
		if end < 0 {
			continue
		}
		lines[i] = strings.TrimRightFunc(line, unicode.IsSpace) + "**"
		for at := i + 1; at <= end; at++ {
			start := lineStart(lines[at])
			lines[at] = lines[at][:start] + "**" + lines[at][start:]
			if at < end {
				lines[at] = strings.TrimRightFunc(lines[at], unicode.IsSpace) + "**"
			}
		}
	}
	return strings.Join(lines, "\n")
}

// boldEnd is the line where the bold text that is open at the end of line `from` ends, or -1.
func boldEnd(lines []string, from int) int {
	quoted := markdownQuote.MatchString(lines[from])
	for i := from + 1; i < len(lines); i++ {
		line := lines[i]
		text := line[lineStart(line):]
		if strings.TrimSpace(text) == "" || markdownQuote.MatchString(line) != quoted || markdownFence(line) ||
			markdownBullet.MatchString(text) || markdownHeading.MatchString(text) || markdownRule.MatchString(line) {
			return -1
		}
		if marks := boldMarks(text); len(marks) > 0 {
			if before, _ := utf8.DecodeLastRuneInString(text[:marks[0]]); marks[0] > 0 && !unicode.IsSpace(before) {
				return i
			}
			return -1
		}
	}
	return -1
}

// lineStart is where the text of a line starts, after its indent or quote mark.
func lineStart(line string) int {
	rest := strings.TrimLeft(line[len(markdownQuote.FindString(line)):], " \t")
	return len(line) - len(rest)
}

func opensBold(line string) bool {
	marks := boldMarks(line)
	for i := 0; i < len(marks); i++ {
		after, size := utf8.DecodeRuneInString(line[marks[i]+2:])
		if size == 0 || unicode.IsSpace(after) {
			continue
		}
		if i+1 == len(marks) {
			return true
		}
		if before, _ := utf8.DecodeLastRuneInString(line[:marks[i+1]]); !unicode.IsSpace(before) {
			i++ // The next mark ends this bold text.
		}
	}
	return false
}

// boldMarks are the places of ** in a line, outside code and not after a backslash.
func boldMarks(line string) []int {
	var marks []int
	for at := 0; at < len(line); {
		rest := line[at:]
		switch {
		case rest[0] == '\\':
			at += 2
		case rest[0] == '`':
			mark := rest[:len(rest)-len(strings.TrimLeft(rest, "`"))]
			at += len(mark)
			if end := strings.Index(rest[len(mark):], mark); end > 0 {
				at += end + len(mark)
			}
		case strings.HasPrefix(rest, "**"):
			marks = append(marks, at)
			at += 2
		default:
			at++
		}
	}
	return marks
}
