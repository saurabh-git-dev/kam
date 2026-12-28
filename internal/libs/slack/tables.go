package slack

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"kam/internal/platform/support"
)

const (
	slackTableColumns = 10
	slackTableRows    = 50
	// CommentRead is how much of a comment is read for a message. The queries read one more, to see that it was cut.
	CommentRead = 2000
)

// Slack shows a table in a message, but only one, and none in a dialog. Everywhere else a Markdown table becomes a list with
// one entry for each row: the first cell in bold, and the others with the name of their column.

var tableLine = regexp.MustCompile(`^\s*\|?(\s*:?-{1,}:?\s*\|)+\s*(:?-{1,}:?\s*)?$`)

// tableCells splits a row at its bars. A bar in code or after a backslash is part of the text.
func tableCells(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	var cells []string
	var cell strings.Builder
	code := false
	for i := 0; i < len(line); i++ {
		switch {
		case line[i] == '\\' && i+1 < len(line) && line[i+1] == '|':
			cell.WriteByte('|')
			i++
			continue
		case line[i] == '`':
			code = !code
		case line[i] == '|' && !(code && strings.Contains(line[i:], "`")):
			cells = append(cells, strings.TrimSpace(cell.String()))
			cell.Reset()
			continue
		}
		cell.WriteByte(line[i])
	}
	if last := strings.TrimSpace(cell.String()); last != "" {
		cells = append(cells, last)
	}
	return cells
}

// NextTable finds the first table from a line on, outside code. It ends before the line `after`.
func NextTable(lines []string, from int) (start, after int, rows [][]string) {
	fenced := false
	for i := from; i < len(lines); i++ {
		if markdownFence(lines[i]) {
			fenced = !fenced
		}
		if fenced || !strings.Contains(lines[i], "|") || i+1 >= len(lines) || !tableLine.MatchString(lines[i+1]) {
			continue
		}
		rows = [][]string{tableCells(lines[i])}
		for after = i + 2; after < len(lines) && strings.Contains(lines[after], "|") && strings.TrimSpace(lines[after]) != ""; after++ {
			if cells := tableCells(lines[after]); strings.Join(cells, "") != "" {
				rows = append(rows, cells)
			}
		}
		return i, after, rows
	}
	return len(lines), len(lines), nil
}

func slackTables(text string) string {
	if !strings.Contains(text, "|") {
		return text
	}
	lines := strings.Split(text, "\n")
	out := make([]string, 0, len(lines))
	for at := 0; at < len(lines); {
		start, after, rows := NextTable(lines, at)
		out = append(out, lines[at:start]...)
		at = after
		if rows == nil {
			break
		}
		names := rows[0]
		for _, cells := range rows[1:] {
			var parts []string
			for at, cell := range cells {
				switch {
				case cell == "":
				case at == 0 && !strings.ContainsAny(cell, "*`["):
					parts = append(parts, "**"+cell+"**")
				case at == 0 || at >= len(names) || names[at] == "" || len(names) == 2:
					parts = append(parts, cell)
				default:
					parts = append(parts, names[at]+": "+cell)
				}
			}
			out = append(out, "- "+strings.Join(parts, " · "))
		}
		if len(rows) == 1 {
			out = append(out, strings.Join(names, " · "))
		}
	}
	return strings.Join(out, "\n")
}

// CommentBlocks quotes a comment in a message. While `table` is true, the first table becomes a real one.
func CommentBlocks(comment string, limit int, table *bool) []support.H {
	return commentBlocks(comment, "Table in the comment", utf8.RuneCountInString(comment) > CommentRead, table, func(text string) []support.H {
		if elements := Quoted(text, limit); len(elements) > 0 {
			return []support.H{{"type": "rich_text_quote", "elements": elements}}
		}
		return nil
	})
}

// AnswerBlocks is an answer in Markdown as the blocks of a message. Its first table becomes a real one when Slack can
// show all of it; a wider or longer one is a list, as is every table after the first.
func AnswerBlocks(text string) []support.H {
	_, _, rows := NextTable(strings.Split(text, "\n"), 0)
	fits := len(rows) <= slackTableRows+1
	for _, cells := range rows {
		fits = fits && len(cells) <= slackTableColumns
	}
	return commentBlocks(text, "Table in the answer", false, &fits, func(text string) []support.H { return Markdown(strings.TrimSpace(text)) })
}

// commentBlocks is a comment whose text, but for a real table, write formats. A comment that is cut may end within a row.
func commentBlocks(comment, caption string, cut bool, table *bool, write func(text string) []support.H) []support.H {
	var blocks []support.H
	add := func(text string) {
		if elements := write(text); len(elements) > 0 {
			blocks = append(blocks, RichBlock(elements...))
		}
	}
	lines := strings.Split(comment, "\n")
	start, after, rows := NextTable(lines, 0)
	if !*table || len(rows) < 2 || len(rows[0]) == 0 {
		add(comment)
		return blocks
	}
	*table = false
	if after == len(lines) && cut && len(rows) > 2 {
		rows = rows[:len(rows)-1]
	}
	width := min(len(rows[0]), slackTableColumns)
	made := make([][]support.H, 0, len(rows))
	for i, cells := range rows[:min(len(rows), slackTableRows+1)] {
		row := make([]support.H, width)
		for at := range row {
			row[at] = TableText("")
			if at >= len(cells) || cells[at] == "" {
				continue
			}
			if elements := slackInline(support.Cut(cells[at], 300), nil); i > 0 && len(elements) > 0 {
				row[at] = RichBlock(Row(elements...))
			} else if name := Title(cells[at]); name != "" {
				row[at] = TableText(name)
			}
		}
		made = append(made, row)
	}
	add(strings.Join(lines[:start], "\n"))
	blocks = append(blocks, support.H{"type": "data_table", "caption": caption, "page_size": 10, "row_header_column_index": 0, "rows": made})
	add(strings.Join(lines[after:], "\n"))
	return blocks
}
