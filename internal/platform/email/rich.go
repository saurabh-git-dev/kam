package email

import (
	"html/template"
	"regexp"
	"strings"
)

var (
	bullet   = regexp.MustCompile(`^\s*[-*] +`)
	numbered = regexp.MustCompile(`^\s*\d+[.)] +`)
	heading  = regexp.MustCompile(`^#{1,6} +`)
	bold     = regexp.MustCompile(`\*\*(.+?)\*\*`)
	code     = regexp.MustCompile("`([^`]+)`")
	// The text is escaped before this runs, so the address holds no quote or bracket.
	link = regexp.MustCompile(`\[([^\]]+)\]\((https?://[^\s)]+)\)`)
)

const paragraph = `<p style="margin:0 0 10px">`

// rich shows the Markdown that messages commonly have: paragraphs, lists, headings as bold lines, bold, code and
// links to web addresses. Everything else stays as written, escaped.
func rich(text string) template.HTML {
	var out strings.Builder
	for _, block := range strings.Split(strings.ReplaceAll(strings.TrimSpace(text), "\r\n", "\n"), "\n\n") {
		lines := strings.Split(strings.Trim(block, "\n"), "\n")
		if len(lines) == 1 && lines[0] == "" {
			continue
		}
		switch {
		case all(lines, bullet):
			list(&out, "ul", lines, bullet)
		case all(lines, numbered):
			list(&out, "ol", lines, numbered)
		default:
			for i, one := range lines {
				if heading.MatchString(one) {
					lines[i] = "<b>" + inline(heading.ReplaceAllString(one, "")) + "</b>"
				} else {
					lines[i] = inline(one)
				}
			}
			out.WriteString(paragraph + strings.Join(lines, "<br>") + "</p>")
		}
	}
	return template.HTML(out.String())
}

func all(lines []string, mark *regexp.Regexp) bool {
	for _, one := range lines {
		if !mark.MatchString(one) {
			return false
		}
	}
	return true
}

func list(out *strings.Builder, tag string, lines []string, mark *regexp.Regexp) {
	out.WriteString("<" + tag + ` style="margin:0 0 10px;padding-left:22px">`)
	for _, one := range lines {
		out.WriteString("<li>" + inline(mark.ReplaceAllString(one, "")) + "</li>")
	}
	out.WriteString("</" + tag + ">")
}

func inline(text string) string {
	text = template.HTMLEscapeString(text)
	text = link.ReplaceAllString(text, `<a href="$2" style="color:#1d4f91">$1</a>`)
	text = bold.ReplaceAllString(text, "<b>$1</b>")
	return code.ReplaceAllString(text, `<code style="font-family:ui-monospace,Menlo,Consolas,monospace;font-size:13px;background:#f0f3f6;border-radius:4px;padding:1px 4px">$1</code>`)
}
