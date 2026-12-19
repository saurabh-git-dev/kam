package imports

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// adfNode is one node of the Atlassian Document Format, the JSON Jira Cloud keeps descriptions and comments in.
type adfNode struct {
	Type    string         `json:"type"`
	Text    string         `json:"text"`
	Attrs   map[string]any `json:"attrs"`
	Marks   []adfMark      `json:"marks"`
	Content []adfNode      `json:"content"`
}

type adfMark struct {
	Type  string         `json:"type"`
	Attrs map[string]any `json:"attrs"`
}

// adfToMarkdown turns an ADF document into Markdown. A missing document gives "", and a plain string is kept as it is.
func adfToMarkdown(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return ""
	}
	if strings.HasPrefix(s, `"`) {
		var text string
		if json.Unmarshal(raw, &text) == nil {
			return strings.TrimSpace(text)
		}
		return ""
	}
	var doc adfNode
	if err := json.Unmarshal(raw, &doc); err != nil {
		return ""
	}
	return strings.TrimSpace(adfBlock(doc))
}

// adfInlineTypes are the nodes that sit inside a paragraph rather than stand on their own.
var adfInlineTypes = map[string]bool{
	"text": true, "hardBreak": true, "mention": true, "emoji": true, "inlineCard": true, "status": true,
	"date": true, "mediaInline": true, "placeholder": true, "inlineExtension": true,
}

// adfBlocks renders a list of nodes as blocks separated by blank lines. Runs of inline nodes become one paragraph.
func adfBlocks(nodes []adfNode) string {
	var out []string
	var run []adfNode
	flush := func() {
		if len(run) > 0 {
			if s := adfInline(run); strings.TrimSpace(s) != "" {
				out = append(out, s)
			}
			run = nil
		}
	}
	for _, n := range nodes {
		if adfInlineTypes[n.Type] {
			run = append(run, n)
			continue
		}
		flush()
		if s := adfBlock(n); strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	flush()
	return strings.Join(out, "\n\n")
}

// adfBlock renders one block node.
func adfBlock(n adfNode) string {
	switch n.Type {
	case "doc":
		return adfBlocks(n.Content)
	case "paragraph":
		return adfInline(n.Content)
	case "heading":
		level := int(adfNumber(n.Attrs, "level"))
		level = min(max(level, 1), 6)
		return strings.Repeat("#", level) + " " + adfInline(n.Content)
	case "bulletList", "orderedList":
		return adfList(n)
	case "codeBlock":
		code := adfText(n)
		fence := "```"
		for strings.Contains(code, fence) {
			fence += "`"
		}
		return fence + adfString(n.Attrs, "language") + "\n" + code + "\n" + fence
	case "blockquote", "panel":
		return adfQuote(adfBlocks(n.Content))
	case "rule":
		return "---"
	case "table":
		return adfTable(n)
	case "mediaSingle", "mediaGroup", "media":
		count := 0
		adfWalk(n, func(c adfNode) {
			if c.Type == "media" {
				count++
			}
		})
		return strings.TrimSpace(strings.Repeat("[attachment] ", max(count, 1)))
	case "blockCard", "embedCard":
		return adfLink(adfString(n.Attrs, "url"))
	case "expand", "nestedExpand":
		body := adfBlocks(n.Content)
		if title := adfString(n.Attrs, "title"); title != "" {
			return "**" + adfEscape(title, true) + "**\n\n" + body
		}
		return body
	}
	if adfInlineTypes[n.Type] {
		return adfInline([]adfNode{n})
	}
	return adfBlocks(n.Content)
}

// adfList renders a bullet or numbered list. Lines after the first of an item are indented under its text, so nested
// lists stay nested.
func adfList(n adfNode) string {
	number := 1
	if n.Type == "orderedList" {
		if o := int(adfNumber(n.Attrs, "order")); o > 0 {
			number = o
		}
	}
	var lines []string
	for _, li := range n.Content {
		marker := "- "
		if n.Type == "orderedList" {
			marker = strconv.Itoa(number) + ". "
			number++
		}
		children := li.Content
		if li.Type != "listItem" {
			children = []adfNode{li}
		}
		var body strings.Builder
		for i, c := range children {
			s := adfBlock(c)
			if i > 0 {
				if c.Type == "bulletList" || c.Type == "orderedList" {
					body.WriteString("\n")
				} else {
					body.WriteString("\n\n")
				}
			}
			body.WriteString(s)
		}
		indent := strings.Repeat(" ", len(marker))
		for i, line := range strings.Split(body.String(), "\n") {
			switch {
			case i == 0:
				lines = append(lines, marker+line)
			case line == "":
				lines = append(lines, "")
			default:
				lines = append(lines, indent+line)
			}
		}
	}
	return strings.Join(lines, "\n")
}

// adfQuote puts "> " before every line.
func adfQuote(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if l == "" {
			lines[i] = ">"
		} else {
			lines[i] = "> " + l
		}
	}
	return strings.Join(lines, "\n")
}

// adfTable renders a table the GitHub way. The first row is the header when its cells are header cells; otherwise
// the header is left empty.
func adfTable(n adfNode) string {
	var rows [][]string
	header := false
	cols := 0
	for i, row := range n.Content {
		if row.Type != "tableRow" {
			continue
		}
		var cells []string
		allHeader := len(row.Content) > 0
		for _, c := range row.Content {
			if c.Type != "tableHeader" {
				allHeader = false
			}
			cells = append(cells, adfCell(c))
		}
		if i == 0 && allHeader {
			header = true
		}
		cols = max(cols, len(cells))
		rows = append(rows, cells)
	}
	if cols == 0 {
		return ""
	}
	if !header {
		rows = append([][]string{make([]string, cols)}, rows...)
	}
	line := func(cells []string) string {
		var b strings.Builder
		b.WriteString("|")
		for i := range cols {
			c := ""
			if i < len(cells) {
				c = cells[i]
			}
			b.WriteString(" " + c + " |")
		}
		return b.String()
	}
	out := []string{line(rows[0]), "|" + strings.Repeat(" --- |", cols)}
	for _, r := range rows[1:] {
		out = append(out, line(r))
	}
	return strings.Join(out, "\n")
}

// adfCell renders a table cell on one line, with its pipes escaped.
func adfCell(n adfNode) string {
	s := adfBlocks(n.Content)
	s = strings.ReplaceAll(s, "\\\n", " ")
	s = strings.Join(strings.Fields(strings.ReplaceAll(s, "\n", " ")), " ")
	return strings.ReplaceAll(s, "|", `\|`)
}

// adfInline renders the inline nodes of a paragraph or heading.
func adfInline(nodes []adfNode) string {
	var b strings.Builder
	atLineStart := func() bool {
		s := b.String()
		return s == "" || strings.HasSuffix(s, "\n")
	}
	for i := 0; i < len(nodes); i++ {
		n := nodes[i]
		switch n.Type {
		case "text":
			// Text nodes next to each other with the same marks are one run, so "**a****b**" never happens.
			var text strings.Builder
			text.WriteString(n.Text)
			for i+1 < len(nodes) && nodes[i+1].Type == "text" && adfSameMarks(n.Marks, nodes[i+1].Marks) {
				i++
				text.WriteString(nodes[i].Text)
			}
			b.WriteString(adfMarked(text.String(), n.Marks, atLineStart()))
		case "hardBreak":
			b.WriteString("\\\n")
		case "mention":
			name := strings.TrimPrefix(adfString(n.Attrs, "text"), "@")
			if name == "" {
				name = "someone"
			}
			b.WriteString("@" + adfEscape(name, false))
		case "emoji":
			if t := adfString(n.Attrs, "text"); t != "" {
				b.WriteString(t)
			} else {
				b.WriteString(adfString(n.Attrs, "shortName"))
			}
		case "inlineCard":
			b.WriteString(adfLink(adfString(n.Attrs, "url")))
		case "status":
			b.WriteString(adfEscape(adfString(n.Attrs, "text"), atLineStart()))
		case "date":
			b.WriteString(adfDate(n.Attrs))
		case "mediaInline":
			b.WriteString("[attachment]")
		case "placeholder":
		default:
			if len(n.Content) > 0 {
				b.WriteString(adfInline(n.Content))
			} else {
				b.WriteString(adfEscape(adfString(n.Attrs, "text"), atLineStart()))
			}
		}
	}
	return b.String()
}

// adfMarked renders text with its marks: code innermost, then strike, emphasis and strong, and the link outermost.
func adfMarked(text string, marks []adfMark, lineStart bool) string {
	has := map[string]adfMark{}
	for _, m := range marks {
		has[m.Type] = m
	}
	var s string
	if _, ok := has["code"]; ok {
		s = adfCode(text)
	} else {
		s = adfEscape(text, lineStart)
	}
	if _, ok := has["strike"]; ok {
		s = adfWrap(s, "~~")
	}
	if _, ok := has["em"]; ok {
		s = adfWrap(s, "_")
	}
	if _, ok := has["strong"]; ok {
		s = adfWrap(s, "**")
	}
	if m, ok := has["link"]; ok {
		if href := adfString(m.Attrs, "href"); href != "" {
			lead, inner, trail := adfSplitSpace(s)
			if inner == "" {
				return s
			}
			s = lead + "[" + inner + "](" + adfHref(href) + ")" + trail
		}
	}
	return s
}

// adfWrap puts a marker around text, keeping spaces at either end outside it so the marker still counts.
func adfWrap(s, marker string) string {
	lead, inner, trail := adfSplitSpace(s)
	if inner == "" {
		return s
	}
	return lead + marker + inner + marker + trail
}

func adfSplitSpace(s string) (lead, inner, trail string) {
	inner = strings.TrimLeft(s, " \t")
	lead = s[:len(s)-len(inner)]
	t := strings.TrimRight(inner, " \t")
	trail = inner[len(t):]
	return lead, t, trail
}

// adfCode renders a code span, with a fence longer than any run of backticks in it.
func adfCode(text string) string {
	if text == "" {
		return ""
	}
	longest, run := 0, 0
	for _, r := range text {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", longest+1)
	if strings.HasPrefix(text, "`") || strings.HasSuffix(text, "`") {
		text = " " + text + " "
	}
	return fence + text + fence
}

// adfLink renders a bare address as a link.
func adfLink(href string) string {
	if href == "" {
		return ""
	}
	return "[" + adfEscape(href, false) + "](" + adfHref(href) + ")"
}

// adfHref writes a link target, in angle brackets when it has spaces or parentheses.
func adfHref(href string) string {
	if strings.ContainsAny(href, " ()<>") {
		return "<" + strings.NewReplacer("<", "%3C", ">", "%3E").Replace(href) + ">"
	}
	return href
}

var (
	adfEntity     = regexp.MustCompile(`&(#?[A-Za-z0-9]+;)`)
	adfLineList   = regexp.MustCompile(`^(\d+)([.)])(\s|$)`)
	adfWordChar   = regexp.MustCompile(`[\p{L}\p{N}]`)
	adfHTMLOpener = regexp.MustCompile(`<([A-Za-z/!?])`)
)

// adfEscape escapes what Markdown would otherwise read as formatting in plain text. Underscores inside words, as in
// snake_case, are left alone, and so is a single ~. lineStart says the text begins a line, where #, >, - and the
// like start a heading, quote or list.
func adfEscape(s string, lineStart bool) string {
	if s == "" {
		return s
	}
	rs := []rune(s)
	var b strings.Builder
	word := func(i int) bool { return i >= 0 && i < len(rs) && adfWordChar.MatchString(string(rs[i])) }
	for i, r := range rs {
		switch r {
		case '\\', '`', '*', '[', ']':
			b.WriteRune('\\')
		case '_':
			if !(word(i-1) && word(i+1)) {
				b.WriteRune('\\')
			}
		case '~':
			if (i > 0 && rs[i-1] == '~') || (i+1 < len(rs) && rs[i+1] == '~') {
				b.WriteRune('\\')
			}
		}
		b.WriteRune(r)
	}
	out := adfEntity.ReplaceAllString(b.String(), `\&$1`)
	out = adfHTMLOpener.ReplaceAllString(out, `\<$1`)
	if lineStart {
		out = adfEscapeLineStart(out)
	}
	return out
}

// adfEscapeLineStart escapes what starts a heading, quote, list or rule at the start of a line.
func adfEscapeLineStart(s string) string {
	trimmed := strings.TrimLeft(s, " ")
	lead := s[:len(s)-len(trimmed)]
	if trimmed == "" {
		return s
	}
	switch trimmed[0] {
	case '#', '>', '-', '+', '=':
		return lead + `\` + trimmed
	}
	if m := adfLineList.FindStringSubmatchIndex(trimmed); m != nil {
		return lead + trimmed[:m[3]] + `\` + trimmed[m[3]:]
	}
	return s
}

// adfSameMarks reports whether two text nodes carry the same marks.
func adfSameMarks(a, b []adfMark) bool {
	key := func(ms []adfMark) map[string]string {
		out := map[string]string{}
		for _, m := range ms {
			out[m.Type] = adfString(m.Attrs, "href")
		}
		return out
	}
	ka, kb := key(a), key(b)
	if len(ka) != len(kb) {
		return false
	}
	for k, v := range ka {
		if w, ok := kb[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// adfDate renders a date node, whose timestamp is milliseconds since 1970, as YYYY-MM-DD.
func adfDate(attrs map[string]any) string {
	var ms int64
	switch v := attrs["timestamp"].(type) {
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return adfEscape(v, false)
		}
		ms = n
	case float64:
		ms = int64(v)
	default:
		return ""
	}
	return time.UnixMilli(ms).UTC().Format("2006-01-02")
}

// adfText is all the text under a node, as it is.
func adfText(n adfNode) string {
	var b strings.Builder
	adfWalk(n, func(c adfNode) {
		switch c.Type {
		case "text":
			b.WriteString(c.Text)
		case "hardBreak":
			b.WriteString("\n")
		}
	})
	return b.String()
}

// adfWalk calls fn for n and every node under it.
func adfWalk(n adfNode, fn func(adfNode)) {
	fn(n)
	for _, c := range n.Content {
		adfWalk(c, fn)
	}
}

func adfString(attrs map[string]any, key string) string {
	if s, ok := attrs[key].(string); ok {
		return s
	}
	return ""
}

func adfNumber(attrs map[string]any, key string) float64 {
	switch v := attrs[key].(type) {
	case float64:
		return v
	case string:
		f, _ := strconv.ParseFloat(v, 64)
		return f
	}
	return 0
}
