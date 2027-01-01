package slack

import (
	"html"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	kit "kam/internal/libs/slack"
)

// A message that comes without rich text, such as one of another app or an old one, is Slack's markup. It is kept as
// Markdown: what Slack formats stays formatted, and what it shows as typed stays as typed.

var (
	markupCode  = regexp.MustCompile("`[^`\n]+`")
	markupStyle = regexp.MustCompile(`(^|[\s(])(?:\*([^*\n]+)\*|_([^_\n]+)_|~([^~\n]+)~)($|[\s).,:;!?])`)
	typedLink   = regexp.MustCompile(`^\[[^\]\n]*\]\(`)
	lineMarker  = regexp.MustCompile(`^(\s*)(#{1,6}|[-+*]|-{2,}|=+|\d{1,9}[.)])(\s|$)`)
	// held stands for a part of a line that is written already, while the rest of the line is read.
	held = regexp.MustCompile(`\x{E000}(\d+)\x{E001}`)
)

// markdownOfMarkup writes a text in Slack's markup as Markdown, with what mention answers in place of each member.
func markdownOfMarkup(text string, mention func(member string) string) string {
	var out []string
	for i, part := range strings.Split(text, "```") {
		if i%2 == 1 {
			if code := strings.Trim(markupLiteral(part), "\n"); strings.TrimSpace(code) != "" {
				fence := "```"
				for strings.Contains(code, fence) {
					fence += "`"
				}
				out = append(out, fence+"\n"+code+"\n"+fence)
			}
			continue
		}
		if lines := markdownLines(strings.Trim(part, "\n"), mention); lines != "" {
			out = append(out, lines)
		}
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// markdownLines writes the lines outside code blocks. A quote ends with an empty line, which Markdown needs to end it.
func markdownLines(text string, mention func(string) string) string {
	var out []string
	quoted, rest := false, false
	for _, line := range strings.Split(text, "\n") {
		quote := rest
		if after, ok := strings.CutPrefix(line, "&gt;&gt;&gt;"); ok {
			line, quote, rest = after, true, true
		} else if after, ok := strings.CutPrefix(line, "&gt;"); ok && !rest {
			line, quote = after, true
		}
		line = markdownLine(strings.TrimRight(line, " \t"), mention)
		switch {
		case quote:
			line = strings.TrimRight("> "+strings.TrimLeft(line, " "), " ")
		case quoted && line != "":
			out = append(out, "")
		}
		quoted = quote
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

// markdownLine writes one line. Code, links, mentions and emoji are written first and held aside, so that the marks
// around them are read as Slack reads them.
func markdownLine(line string, mention func(string) string) string {
	var parts []string
	hold := func(part string) string {
		parts = append(parts, part)
		return "\uE000" + strconv.Itoa(len(parts)-1) + "\uE001"
	}
	line = strings.NewReplacer("\uE000", "", "\uE001", "").Replace(line)
	var read strings.Builder
	at := 0
	for _, code := range markupCode.FindAllStringIndex(line, -1) {
		read.WriteString(markupTokens(line[at:code[0]], mention, hold))
		inside := markupLiteral(line[code[0]+1 : code[1]-1])
		tick := "`"
		if strings.HasPrefix(inside, "`") || strings.HasSuffix(inside, "`") {
			inside = " " + inside + " "
		}
		read.WriteString(hold(tick + inside + tick))
		at = code[1]
	}
	read.WriteString(markupTokens(line[at:], mention, hold))
	written := markdownStyled(read.String(), strings.Count(line, "$") > 1)
	if marker := lineMarker.FindStringSubmatchIndex(written); marker != nil {
		// A line that starts like a list, a heading or a rule is only text in Slack.
		sign := marker[4]
		if written[sign] >= '0' && written[sign] <= '9' {
			sign = marker[5] - 1
		}
		written = written[:sign] + `\` + written[sign:]
	}
	return held.ReplaceAllStringFunc(written, func(mark string) string {
		index, _ := strconv.Atoi(held.FindStringSubmatch(mark)[1])
		return parts[index]
	})
}

// markupTokens writes what Slack keeps in angle brackets, and the emoji it names, and holds each aside.
func markupTokens(text string, mention func(string) string, hold func(string) string) string {
	text = slackToken.ReplaceAllStringFunc(text, func(token string) string {
		target, label, _ := strings.Cut(token[1:len(token)-1], "|")
		target, label = html.UnescapeString(target), html.UnescapeString(label)
		switch {
		case strings.HasPrefix(target, "@"):
			return hold(mention(target[1:]))
		case strings.HasPrefix(target, "#"):
			if label == "" {
				return "a channel"
			}
			return hold("#" + markdownLiteral(label))
		case strings.HasPrefix(target, "!"):
			if label == "" {
				label, _, _ = strings.Cut(target[1:], "^")
			}
			return hold("@" + markdownLiteral(strings.TrimPrefix(label, "@")))
		}
		if label == "" {
			label = strings.TrimPrefix(target, "mailto:")
		}
		return hold(kit.MarkdownLink(target, label))
	})
	return slackEmoji.ReplaceAllStringFunc(text, func(name string) string {
		if emoji := emojiFromSlack(name[1 : len(name)-1]); emoji != name {
			return hold(emoji)
		}
		return name
	})
}

// markupLiteral is text inside code, where Slack formats nothing: a link is its address.
func markupLiteral(text string) string {
	return html.UnescapeString(slackToken.ReplaceAllStringFunc(text, func(token string) string {
		target, label, _ := strings.Cut(token[1:len(token)-1], "|")
		if label != "" && !strings.HasPrefix(target, "http") {
			return label
		}
		return strings.TrimPrefix(target, "mailto:")
	}))
}

// markdownStyled writes Slack's bold, italic and strike as Markdown's, also one inside another, and the text around
// them as typed.
func markdownStyled(text string, formulas bool) string {
	var out strings.Builder
	for {
		found := markupStyle.FindStringSubmatchIndex(text)
		if found == nil {
			break
		}
		mark, group := "**", 4
		switch {
		case found[6] >= 0:
			mark, group = "_", 6
		case found[8] >= 0:
			mark, group = "~~", 8
		}
		inner := text[found[group]:found[group+1]]
		if strings.TrimSpace(inner) != inner {
			// Slack formats nothing that starts or ends with a space.
			out.WriteString(markdownTyped(text[:found[group+1]], formulas))
			text = text[found[group+1]:]
			continue
		}
		out.WriteString(markdownTyped(text[:found[3]], formulas))
		out.WriteString(mark + markdownStyled(inner, formulas) + mark)
		text = text[found[10]:]
	}
	out.WriteString(markdownTyped(text, formulas))
	return out.String()
}

// markdownTyped is text that Slack shows as it was typed, with a backslash before each character that Markdown would
// read as a mark.
func markdownTyped(text string, formulas bool) string {
	text = html.UnescapeString(text)
	var out strings.Builder
	for i := 0; i < len(text); i++ {
		char := text[i]
		before, _ := utf8.DecodeLastRuneInString(text[:i])
		after, _ := utf8.DecodeRuneInString(text[i+1:])
		closes := i > 0 && !unicode.IsSpace(before)
		mark := false
		switch char {
		case '*', '~':
			mark = closes
		case '_':
			mark = closes && !unicode.IsLetter(after) && !unicode.IsDigit(after)
		case '`':
			mark = true
		case '$':
			mark = formulas
		case '[':
			mark = typedLink.MatchString(text[i:])
		case '\\':
			mark = i+1 == len(text) || unicode.IsPunct(after) || unicode.IsSymbol(after)
		}
		if mark {
			out.WriteByte('\\')
		}
		out.WriteByte(char)
	}
	return out.String()
}

// markdownLiteral is a name as Markdown shows it unchanged.
func markdownLiteral(name string) string {
	var out strings.Builder
	for _, char := range name {
		if strings.ContainsRune("\\`*_~[]$<>", char) {
			out.WriteByte('\\')
		}
		out.WriteRune(char)
	}
	return out.String()
}
