package slack

import (
	"maps"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

// Descriptions and comments are Markdown. Slack gets its own rich text, where every piece is literal, so nothing in
// the text can mention people or inject other blocks. ui/src/Markdown.tsx follows the same rules.

var (
	markdownHeading = regexp.MustCompile(`^#{1,6}\s+(.+)$`)
	markdownRule    = regexp.MustCompile(`^\s{0,3}(?:-{3,}|\*{3,}|_{3,})\s*$`)
	markdownQuote   = regexp.MustCompile(`^\s{0,3}>\s?`)
	markdownBullet  = regexp.MustCompile(`^(\s*)([-*+]|\d{1,9}[.)])\s+(.*)$`)
	markdownTask    = regexp.MustCompile(`^\[([ xX])\]\s+`)
	markdownLink    = regexp.MustCompile(`^\[([^\]\n]{1,500})\]\(((?:https?://|mailto:)[^\s()]*(?:\([^\s()]*\)[^\s()]*)*)\)`)
	markdownMention = regexp.MustCompile(`^\[([@#][^\]\n]+)\]\((?:person|item):[0-9a-f-]{36}\)`)
	markdownFile    = regexp.MustCompile(`^!\[([^\]\n]*)\]\(file:[0-9a-f-]{36}\)`)
	markdownWiki    = regexp.MustCompile(`^\[([^\]\n]{1,500})\]\(wiki:[0-9a-f-]{36}\)`)
	markdownImage   = regexp.MustCompile(`^!\[([^\]\n]*)\]\((https?://[^\s()]+)\)`)
	markdownAddress = regexp.MustCompile(`^https?://[^\s<>]+`)
	pageHeaderField = regexp.MustCompile(`^[A-Za-z_][\w -]*:`)
)

func markdownFence(line string) bool { return strings.HasPrefix(strings.TrimSpace(line), "```") }

// cutPageHeader separates the "---" block of fields that documentation pages start with from the text itself.
func cutPageHeader(text string) (header, body string) {
	text = strings.TrimSpace(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(text))
	lines := strings.Split(text, "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "---" || !pageHeaderField.MatchString(lines[1]) {
		return "", text
	}
	for i, line := range lines[1:] {
		if strings.TrimSpace(line) == "---" {
			return strings.Join(lines[1:i+1], "\n"), strings.TrimSpace(strings.Join(lines[i+2:], "\n"))
		}
	}
	return "", text
}

// slackInline turns bold, italic, struck out, code and links into rich text elements.
func slackInline(text string, style support.H) []support.H {
	var out []support.H
	var plain strings.Builder
	add := func(element support.H, extra string) {
		styles := maps.Clone(style)
		if styles == nil {
			styles = support.H{}
		}
		if extra != "" {
			styles[extra] = true
		}
		if len(styles) > 0 {
			element["style"] = styles
		}
		out = append(out, element)
	}
	flush := func() {
		if plain.Len() > 0 {
			add(CardText(plain.String()), "")
			plain.Reset()
		}
	}
	word := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	for at := 0; at < len(text); {
		rest := text[at:]
		if rest[0] == '`' {
			mark := rest[:len(rest)-len(strings.TrimLeft(rest, "`"))]
			if end := strings.Index(rest[len(mark):], mark); end > 0 {
				flush()
				add(CardText(rest[len(mark):len(mark)+end]), "code")
				at += end + 2*len(mark)
				continue
			}
			plain.WriteString(mark)
			at += len(mark)
			continue
		}
		if match := markdownFile.FindStringSubmatch(rest); match != nil {
			plain.WriteString("📎 " + match[1])
			at += len(match[0])
			continue
		}
		// A backslash takes away the meaning of the mark after it.
		if rest[0] == '\\' && len(rest) > 1 && strings.IndexByte("\\`*_{}[]()#+-.!|~>", rest[1]) >= 0 {
			plain.WriteByte(rest[1])
			at += 2
			continue
		}
		if match := markdownImage.FindStringSubmatch(rest); match != nil {
			name := match[1]
			if strings.TrimSpace(name) == "" {
				name = match[2]
			}
			flush()
			add(Link(match[2], name), "")
			at += len(match[0])
			continue
		}
		if rest[0] == '[' {
			if match := markdownWiki.FindStringSubmatch(rest); match != nil {
				flush()
				add(CardText(match[1]), "bold")
				at += len(match[0])
				continue
			}
			if match := markdownMention.FindStringSubmatch(rest); match != nil {
				flush()
				add(CardText(match[1]), "bold")
				at += len(match[0])
				continue
			}
			if match := markdownLink.FindStringSubmatch(rest); match != nil {
				flush()
				add(Link(match[2], match[1]), "")
				at += len(match[0])
				continue
			}
		}
		if address := markdownAddress.FindString(rest); address != "" {
			// Punctuation after an address belongs to the sentence.
			address = strings.TrimRight(address, ".,;:!?'\"*_~")
			for strings.HasSuffix(address, ")") && strings.Count(address, ")") > strings.Count(address, "(") {
				address = address[:len(address)-1]
			}
			flush()
			link := Link(address, address)
			add(link, "")
			at += len(address)
			continue
		}
		mark, name := "", ""
		switch {
		case strings.HasPrefix(rest, "**"):
			mark, name = "**", "bold"
		case strings.HasPrefix(rest, "~~"):
			mark, name = "~~", "strike"
		case rest[0] == '*':
			mark, name = "*", "italic"
		case rest[0] == '_':
			// snake_case_names are not italic.
			if before, _ := utf8.DecodeLastRuneInString(text[:at]); at == 0 || !word(before) {
				mark, name = "_", "italic"
			}
		}
		if mark != "" {
			inner := rest[len(mark):]
			end := strings.Index(inner, mark)
			after, _ := utf8.DecodeRuneInString(inner[max(end, 0)+min(len(mark), len(inner)-max(end, 0)):])
			first, _ := utf8.DecodeRuneInString(inner)
			if end > 0 && !unicode.IsSpace(first) && strings.TrimRightFunc(inner[:end], unicode.IsSpace) == inner[:end] && (mark != "_" || !word(after)) {
				flush()
				styles := maps.Clone(style)
				if styles == nil {
					styles = support.H{}
				}
				styles[name] = true
				out = append(out, slackInline(inner[:end], styles)...)
				at += end + 2*len(mark)
				continue
			}
		}
		size := max(len(mark), 1)
		if mark == "" {
			_, size = utf8.DecodeRuneInString(rest)
		}
		plain.WriteString(rest[:size])
		at += size
	}
	flush()
	return out
}

func slackTask(text string) string {
	match := markdownTask.FindStringSubmatch(text)
	if match == nil {
		return text
	}
	if match[1] == " " {
		return "☐ " + text[len(match[0]):]
	}
	return "☑ " + text[len(match[0]):]
}

// Markdown gives the elements of one rich text block.
func Markdown(text string) []support.H {
	var out, open []support.H // open is the section being written.
	closeSection := func() {
		if len(open) > 0 {
			out, open = append(out, Row(open...)), nil
		}
	}
	gap := false
	paragraph := func(elements []support.H) {
		if len(open) > 0 || len(out) > 0 {
			breaks := "\n"
			if gap && len(open) > 0 {
				breaks = "\n\n"
			}
			open = append(open, CardText(breaks))
		}
		open, gap = append(open, elements...), false
	}
	lines := strings.Split(slackTables(text), "\n")
	var list support.H // The list being written, and how far its levels are indented.
	var indents []int
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			gap = true
			continue
		}
		if match := markdownBullet.FindStringSubmatch(line); match != nil && !markdownRule.MatchString(line) {
			closeSection()
			indent := len(match[1])
			for len(indents) > 0 && indents[len(indents)-1] > indent {
				indents = indents[:len(indents)-1]
			}
			if len(indents) == 0 || indents[len(indents)-1]+1 < indent {
				indents = append(indents, indent)
			}
			level, kind := min(len(indents)-1, 8), "bullet"
			number, err := strconv.Atoi(strings.TrimRight(match[2], ".)"))
			if err == nil {
				kind = "ordered"
			}
			if list == nil || list["style"] != kind || list["indent"] != level {
				list = support.H{"type": "rich_text_list", "style": kind, "indent": level, "elements": []support.H{}}
				if kind == "ordered" && number > 1 {
					list["offset"] = number - 1
				}
				out = append(out, list)
			}
			elements := slackInline(slackTask(match[3]), nil)
			if len(elements) == 0 {
				elements = []support.H{CardText(" ")}
			}
			list["elements"], gap = append(list["elements"].([]support.H), Row(elements...)), false
			continue
		}
		if list != nil && strings.TrimLeft(line, " \t") != line && !markdownFence(line) {
			// An indented line continues the item above it.
			items := list["elements"].([]support.H)
			last := items[len(items)-1]
			last["elements"] = append(append(last["elements"].([]support.H), CardText("\n")), slackInline(trimmed, nil)...)
			continue
		}
		list, indents = nil, nil
		switch heading := markdownHeading.FindStringSubmatch(line); {
		case markdownFence(line):
			var code []string
			for i++; i < len(lines) && !markdownFence(lines[i]); i++ {
				code = append(code, lines[i])
			}
			if body := strings.Join(code, "\n"); strings.TrimSpace(body) != "" {
				closeSection()
				out = append(out, support.H{"type": "rich_text_preformatted", "elements": []support.H{CardText(body)}})
			}
		case heading != nil:
			gap = true
			paragraph(slackInline(heading[1], support.H{"bold": true}))
		case markdownRule.MatchString(line):
			gap = true
		case markdownQuote.MatchString(line):
			var quoted []string
			for ; i < len(lines) && markdownQuote.MatchString(lines[i]); i++ {
				quoted = append(quoted, markdownQuote.ReplaceAllString(lines[i], ""))
			}
			i--
			if elements := Quoted(strings.Join(quoted, "\n"), DescriptionLimit); len(elements) > 0 {
				closeSection()
				out = append(out, support.H{"type": "rich_text_quote", "elements": elements})
			}
		default:
			paragraph(slackInline(line, nil))
		}
	}
	closeSection()
	return out
}

// Quoted formats text for places that hold no lists, such as a quoted comment.
func Quoted(text string, limit int) []support.H {
	var out []support.H
	fenced := false
	for line := range strings.SplitSeq(support.Cut(strings.TrimSpace(slackTables(text)), limit), "\n") {
		if markdownFence(line) {
			fenced = !fenced
			continue
		}
		if len(out) > 0 {
			out = append(out, CardText("\n"))
		}
		var style support.H
		if fenced {
			if line != "" {
				out = append(out, support.H{"type": "text", "text": line, "style": support.H{"code": true}})
			}
			continue
		}
		line = markdownQuote.ReplaceAllString(line, "")
		if heading := markdownHeading.FindStringSubmatch(line); heading != nil {
			line, style = heading[1], support.H{"bold": true}
		} else if match := markdownBullet.FindStringSubmatch(line); match != nil {
			marker := "• "
			if strings.ContainsAny(match[2], ".)") {
				marker = match[2] + " "
			}
			if markdownTask.MatchString(match[3]) {
				marker = ""
			}
			line = match[1] + marker + slackTask(match[3])
		}
		out = append(out, slackInline(line, style)...)
	}
	return out
}

// Preview is the start of a text in one line, without headings, formatting marks or a page header.
func Preview(text string, limit int) string {
	_, body := cutPageHeader(text)
	var headings, words strings.Builder
	for line := range strings.SplitSeq(slackTables(body), "\n") {
		if markdownRule.MatchString(line) || markdownFence(line) {
			continue
		}
		line = markdownQuote.ReplaceAllString(line, "")
		into := &words
		if heading := markdownHeading.FindStringSubmatch(line); heading != nil {
			line, into = heading[1], &headings
		} else if match := markdownBullet.FindStringSubmatch(line); match != nil {
			line = slackTask(match[3])
		}
		for _, element := range slackInline(line, nil) {
			into.WriteString(element["text"].(string))
		}
		into.WriteByte(' ')
		if words.Len() > limit*utf8.UTFMax {
			break
		}
	}
	preview := OneLine(words.String())
	if preview == "" {
		preview = OneLine(headings.String())
	}
	return support.Cut(preview, limit)
}

// Description formats a description for the details dialog and says what was left out.
func Description(text string) []support.H {
	const limit = 2700
	header, body := cutPageHeader(text)
	body = slackTables(body)
	note := ""
	if header != "" {
		note = "The page header is only shown in " + product.Name
	}
	if body == "" && header != "" {
		body, note = "```\n"+header+"\n```", ""
	}
	if utf8.RuneCountInString(body) > limit {
		body, note = support.Cut(body, limit), "Full description in "+product.Name
		// Stopping between lines keeps formatting marks in pairs.
		if end := strings.LastIndexByte(body, '\n'); end > len(body)/2 {
			body = body[:end] + "\n\n…"
		}
	}
	var blocks []support.H
	if elements := Markdown(body); len(elements) > 0 {
		blocks = append(blocks, RichBlock(elements...))
	}
	if note != "" {
		blocks = append(blocks, Note(note))
	}
	return blocks
}

// Title removes formatting marks for places that only take plain text, such as links and menus.
func Title(title string) string {
	var out strings.Builder
	for _, element := range slackInline(title, nil) {
		out.WriteString(element["text"].(string))
	}
	return out.String()
}

// Heading shows a key and title. Slack's own header is plain, so a formatted title uses bold rich text instead.
func Heading(key, title string) support.H {
	title = support.Cut(title, 150-len(key)-3)
	if Title(title) == title {
		return support.H{"type": "header", "text": Plain(key + " · " + title)}
	}
	return RichBlock(Row(append([]support.H{Bold(key + " · ")}, slackInline(title, support.H{"bold": true})...)...))
}
