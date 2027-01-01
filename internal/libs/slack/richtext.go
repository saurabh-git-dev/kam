package slack

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"kam/internal/platform/support"
)

// RichText is a part of what someone wrote in a rich text box: the whole of it, a paragraph, a list or a run of text.
type RichText struct {
	Type     string     `json:"type"`
	Elements []RichText `json:"elements"`
	Text     string     `json:"text"`
	URL      string     `json:"url"`
	UserID   string     `json:"user_id"`
	Channel  string     `json:"channel_id"`
	Name     string     `json:"name"`
	Unicode  string     `json:"unicode"`
	Range    string     `json:"range"`
	Value    string     `json:"value"`
	Fallback string     `json:"fallback"`
	Indent   int        `json:"indent"`
	Offset   int        `json:"offset"`
	Style    richStyle  `json:"style"`
}

// richStyle is the marks on a run of text, or on a list its kind.
type richStyle struct {
	List                       string
	Bold, Italic, Strike, Code bool
}

func (s *richStyle) UnmarshalJSON(raw []byte) error {
	if raw[0] == '"' {
		return json.Unmarshal(raw, &s.List)
	}
	type marks richStyle
	return json.Unmarshal(raw, (*marks)(s))
}

// Members are the people that the text mentions.
func (r RichText) Members() []string {
	var members []string
	if r.Type == "user" {
		members = append(members, r.UserID)
	}
	for _, element := range r.Elements {
		members = append(members, element.Members()...)
	}
	return members
}

// Markdown writes the text as Markdown, with what mention answers in place of each person. A pair of characters that
// would format the text between them stays as it was typed. A line typed as a heading or a list becomes one, as in the
// web app.
func (r RichText) Markdown(mention func(member string) string) string {
	var out strings.Builder
	var widths []int // How wide the marker of the last item is on each level of the list being written.
	for _, block := range r.Elements {
		text, inList := "", len(widths) > 0
		if block.Type == "rich_text_list" {
			text, widths = richList(block, widths, mention)
		} else {
			text, widths, inList = richBlock(block, mention), nil, false
		}
		if text == "" {
			continue
		}
		if out.Len() > 0 && inList {
			out.WriteString("\n")
		} else if out.Len() > 0 {
			out.WriteString("\n\n")
		}
		out.WriteString(text)
	}
	return out.String()
}

func richBlock(block RichText, mention func(string) string) string {
	if block.Type == "rich_text_preformatted" {
		code := strings.Trim(plainRuns(block.Elements), "\n")
		if strings.TrimSpace(code) == "" {
			return ""
		}
		fence := ticks(code, 3)
		return fence + "\n" + code + "\n" + fence
	}
	text := strings.TrimSpace(richRuns(block.Elements, mention))
	if block.Type == "rich_text_quote" && text != "" {
		return "> " + strings.ReplaceAll(text, "\n", "\n> ")
	}
	return text
}

func richList(list RichText, widths []int, mention func(string) string) (string, []int) {
	level, indent := min(max(list.Indent, 0), len(widths)), 0
	for _, width := range widths[:level] {
		indent += width
	}
	var lines []string
	width := 0
	for i, item := range list.Elements {
		marker := "- "
		if list.Style.List == "ordered" {
			marker = strconv.Itoa(max(list.Offset, 0)+i+1) + ". "
		}
		text := strings.TrimSpace(richRuns(item.Elements, mention))
		if task, ok := strings.CutPrefix(text, "☐ "); ok {
			text = "[ ] " + task
		} else if task, ok := strings.CutPrefix(text, "☑ "); ok {
			text = "[x] " + task
		}
		width = len(marker)
		lines = append(lines, strings.Repeat(" ", indent)+marker+strings.ReplaceAll(text, "\n", "\n"+strings.Repeat(" ", indent+width)))
	}
	return strings.Join(lines, "\n"), append(widths[:level:level], width)
}

// plain is one run without its formatting. Slack sends no name for a channel or a group.
func (r RichText) plain() string {
	switch r.Type {
	case "emoji":
		var emoji strings.Builder
		for code := range strings.SplitSeq(r.Unicode, "-") {
			char, err := strconv.ParseInt(code, 16, 32)
			if err != nil {
				return ":" + r.Name + ":"
			}
			emoji.WriteRune(rune(char))
		}
		return emoji.String()
	case "link":
		if r.Text == "" {
			return r.URL
		}
	case "channel":
		return "a channel"
	case "usergroup":
		return "a group"
	case "broadcast":
		return "@" + r.Range
	case "color":
		return r.Value
	case "date":
		return r.Fallback
	}
	return r.Text
}

func plainRuns(elements []RichText) string {
	var out strings.Builder
	for _, element := range elements {
		out.WriteString(element.plain())
	}
	return out.String()
}

var linkLabel = strings.NewReplacer("[", "(", "]", ")", "\n", " ")

// MarkdownLink is a link as Markdown: the address alone when it reads as a link by itself, and only the label when
// the address is not one that opens a page or writes a mail.
func MarkdownLink(address, label string) string {
	if !strings.HasPrefix(address, "https://") && !strings.HasPrefix(address, "http://") && !strings.HasPrefix(address, "mailto:") {
		return escaped(label, 0, len(label), false)
	}
	if label == address && markdownAddress.FindString(address) == address && !strings.ContainsAny(address[len(address)-1:], ".,;:!?'\"*_~)") {
		return address
	}
	label = linkLabel.Replace(label)
	return "[" + escaped(label, 0, len(label), false) + "](" + strings.NewReplacer("(", "%28", ")", "%29", " ", "%20", "\n", "").Replace(address) + ")"
}

var memberMark = regexp.MustCompile(`@([UW][A-Z0-9]{3,31})\b`)

// RichValue is Markdown as the starting text of a rich text box, where @U123 is that member of the workspace. It is nil
// without any text.
func RichValue(text string) support.H {
	elements := Markdown(text)
	if len(elements) == 0 {
		return nil
	}
	mentionMembers(elements)
	return RichBlock(elements...)
}

func mentionMembers(elements []support.H) {
	for _, element := range elements {
		inner, ok := element["elements"].([]support.H)
		if !ok || element["type"] == "rich_text_preformatted" {
			continue
		}
		mentionMembers(inner)
		var runs []support.H
		for _, one := range inner {
			style, _ := one["style"].(support.H)
			text, _ := one["text"].(string)
			if one["type"] != "text" || style["code"] == true {
				runs = append(runs, one)
				continue
			}
			piece := func(kind, field, value string) {
				if value == "" {
					return
				}
				part := support.H{"type": kind, field: value}
				if len(style) > 0 {
					part["style"] = style
				}
				runs = append(runs, part)
			}
			at := 0
			for _, match := range memberMark.FindAllStringSubmatchIndex(text, -1) {
				piece("text", "text", text[at:match[0]])
				piece("user", "user_id", text[match[2]:match[3]])
				at = match[1]
			}
			piece("text", "text", text[at:])
		}
		element["elements"] = runs
	}
}
