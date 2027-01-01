package slack

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// run is a word or a gap between words, in Markdown, with the marks around it.
type run struct {
	text  string
	marks [3]bool // As in richMarks.
}

var (
	richMarks = [3]string{"**", "~~", "_"}
	wordOrGap = regexp.MustCompile(`\s+|\S+`)
)

func richRuns(elements []RichText, mention func(string) string) string {
	whole, styled := plainRuns(elements), false
	for _, element := range elements {
		styled = styled || element.Style.Bold || element.Style.Italic || element.Style.Strike
	}
	var runs []run
	at := 0 // Where the element is in the whole paragraph.
	for _, element := range elements {
		text := element.plain()
		marks := [3]bool{element.Style.Bold, element.Style.Strike, element.Style.Italic}
		switch {
		case element.Type == "user":
			runs = append(runs, run{mention(element.UserID), marks})
		case element.Type == "link":
			runs = append(runs, run{MarkdownLink(element.URL, text), marks})
		case element.Style.Code && strings.TrimSpace(text) != "":
			tick := ticks(text, 1)
			text := strings.ReplaceAll(text, "\n", " ")
			if strings.HasPrefix(text, "`") || strings.HasSuffix(text, "`") {
				text = " " + text + " "
			}
			runs = append(runs, run{tick + text + tick, marks})
		default:
			for _, piece := range wordOrGap.FindAllString(escaped(whole, at, at+len(text), styled), -1) {
				runs = append(runs, run{piece, marks})
			}
		}
		at += len(element.plain())
	}
	return marked(runs)
}

// marked writes the marks around the runs. Marks close before a gap and a line break, where Markdown would not read them.
func marked(runs []run) string {
	blank := func(i int) bool { return strings.TrimSpace(runs[i].text) == "" }
	for i := range runs {
		if !blank(i) {
			continue
		}
		for m := range runs[i].marks {
			runs[i].marks[m] = i > 0 && i+1 < len(runs) && !blank(i+1) && runs[i-1].marks[m] && runs[i+1].marks[m] && !strings.Contains(runs[i].text, "\n")
		}
	}
	type open struct {
		mark int
		text string
	}
	var out strings.Builder
	var stack []open
	closeTo := func(wanted [3]bool) {
		keep := 0
		for keep < len(stack) && wanted[stack[keep].mark] {
			keep++
		}
		for len(stack) > keep {
			out.WriteString(stack[len(stack)-1].text)
			stack = stack[:len(stack)-1]
		}
	}
	for i, one := range runs {
		closeTo(one.marks)
		for mark, wanted := range one.marks {
			isOpen := false
			for _, other := range stack {
				isOpen = isOpen || other.mark == mark
			}
			if !wanted || isOpen {
				continue
			}
			text := richMarks[mark]
			if text == "_" && (besideWord(out.String(), "") || italicEndsInWord(runs[i:])) {
				text = "*" // An underscore inside a word is only an underscore.
			}
			stack = append(stack, open{mark, text})
			out.WriteString(text)
		}
		out.WriteString(one.text)
	}
	closeTo([3]bool{})
	return out.String()
}

func italicEndsInWord(runs []run) bool {
	for i, one := range runs {
		if !one.marks[2] {
			return besideWord(runs[i-1].text, "") && besideWord("", one.text)
		}
	}
	return false
}

// besideWord says whether the text before ends with, or the text after starts with, a letter or a digit.
func besideWord(before, after string) bool {
	last, _ := utf8.DecodeLastRuneInString(before)
	first, _ := utf8.DecodeRuneInString(after)
	return inWord(last) || inWord(first)
}

func inWord(char rune) bool {
	return char != utf8.RuneError && (unicode.IsLetter(char) || unicode.IsDigit(char))
}

var typedLink = regexp.MustCompile(`^\[[^\]\n]*\]\(`)

// escaped is whole[from:to] with a backslash before each character that would format text or make a link. A character
// that comes alone in the paragraph formats nothing, unless the paragraph has marks that it could pair with.
func escaped(whole string, from, to int, styled bool) string {
	var out strings.Builder
	for i := from; i < to; i++ {
		char := whole[i]
		mark := false
		switch char {
		case '*', '_', '~':
			spaced := (i == 0 || unicode.IsSpace(rune(whole[i-1]))) && (i+1 == len(whole) || unicode.IsSpace(rune(whole[i+1])))
			inside := char == '_' && i > 0 && i+1 < len(whole) && besideWord(whole[:i], "") && besideWord("", whole[i+1:])
			mark = !spaced && !inside && (styled || strings.Count(whole, string(char)) > 1)
		case '`', '$':
			mark = strings.Count(whole, string(char)) > 1
		case '[':
			mark = typedLink.MatchString(whole[i:])
		case '\\':
			mark = i+1 == len(whole) || strings.IndexByte(escapable, whole[i+1]) >= 0
		}
		if mark {
			out.WriteByte('\\')
		}
		out.WriteByte(char)
	}
	return out.String()
}

// ticks is a row of backticks longer than any in the code, and at least as long as least.
func ticks(code string, least int) string {
	tick := strings.Repeat("`", least)
	for strings.Contains(code, tick) {
		tick += "`"
	}
	return tick
}
