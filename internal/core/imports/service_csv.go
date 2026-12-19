package imports

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"
)

// csvColumns are the names a column may have, written without spaces, dashes or underscores, in lower case.
var csvColumns = map[string][]string{
	"key":         {"key", "id", "issuekey", "issueid", "identifier", "number", "ticket"},
	"title":       {"title", "summary", "name", "subject"},
	"description": {"description", "body", "details", "text"},
	"status":      {"status", "state"},
	"priority":    {"priority"},
	"labels":      {"labels", "label", "tags", "tag"},
	"assignees":   {"assignee", "assignees", "assigneeemail", "assignedto", "owner"},
	"due":         {"duedate", "due", "dueon", "deadline"},
	"start":       {"startdate", "start", "starton"},
	"parent":      {"parent", "parentkey", "parentid", "parentissue"},
	"cycle":       {"cycle", "sprint", "iteration"},
	"module":      {"module", "milestone", "epic", "fixversion", "release"},
	"url":         {"url", "link", "sourceurl"},
	"created":     {"created", "createdat", "createddate", "createdon"},
}

// CSVColumns says which columns of a file were understood and which were left out, for the page.
type CSVColumns struct {
	Used   map[string]string `json:"used"` // kam field → the file's column name
	Unused []string          `json:"unused"`
}

type csvSource struct {
	name    string
	data    []byte
	options Options
	columns CSVColumns
}

// NewCSV reads a CSV file with a header row. Columns are matched by their names (see csvColumns); a title column is
// needed. Without a key column, the title is the key, so a later run finds the item again only by its title.
func NewCSV(fileName string, data []byte, o Options) Source {
	return &csvSource{name: fileName, data: data, options: o}
}

func (s *csvSource) Name() string { return "csv" }

// Columns is known once Fetch has run.
func (s *csvSource) Columns() CSVColumns { return s.columns }

func csvName(header string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, header)
}

func (s *csvSource) Fetch(ctx context.Context, found func(int)) (Batch, error) {
	data := bytes.TrimPrefix(s.data, []byte("\xef\xbb\xbf"))
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	if bytes.Count(data[:min(len(data), 4096)], []byte(";")) > bytes.Count(data[:min(len(data), 4096)], []byte(",")) {
		r.Comma = ';'
	}
	header, err := r.Read()
	if errors.Is(err, io.EOF) {
		return Batch{}, errors.New("The file is empty. It needs a header row and one row for each item.")
	}
	if err != nil {
		return Batch{}, fmt.Errorf("The file could not be read as CSV: %v", err)
	}
	at := map[string]int{}
	s.columns = CSVColumns{Used: map[string]string{}}
	for i, h := range header {
		name := csvName(h)
		matched := ""
		for field, names := range csvColumns {
			for _, n := range names {
				if n == name {
					matched = field
				}
			}
		}
		if _, taken := at[matched]; matched == "" || taken {
			if strings.TrimSpace(h) != "" {
				s.columns.Unused = append(s.columns.Unused, strings.TrimSpace(h))
			}
			continue
		}
		at[matched] = i
		s.columns.Used[matched] = strings.TrimSpace(h)
	}
	if _, ok := at["title"]; !ok {
		return Batch{}, errors.New("The file has no title column. Name one of its columns Title or Summary.")
	}
	label := "CSV " + s.name
	// Every CSV file of a project shares one site: a later export has another name, and its keys still name the same items.
	batch := Batch{Site: "csv", Label: strings.TrimSpace(label)}
	seen := map[string]bool{}
	row := 1
	for {
		if err := ctx.Err(); err != nil {
			return Batch{}, err
		}
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		row++
		if err != nil {
			batch.Skipped = append(batch.Skipped, Skip{Key: fmt.Sprintf("row %d", row), Reason: "could not be read: " + err.Error()})
			continue
		}
		cell := func(field string) string {
			i, ok := at[field]
			if !ok || i >= len(record) {
				return ""
			}
			return strings.TrimSpace(record[i])
		}
		title := cell("title")
		if title == "" {
			if strings.TrimSpace(strings.Join(record, "")) != "" {
				batch.Skipped = append(batch.Skipped, Skip{Key: fmt.Sprintf("row %d", row), Reason: "has no title"})
			}
			continue
		}
		if len([]rune(title)) > 250 {
			title = string([]rune(title)[:249]) + "…"
		}
		key := cell("key")
		if key == "" {
			key = "title:" + strings.ToLower(title)
		}
		if seen[key] {
			batch.Skipped = append(batch.Skipped, Skip{Key: fmt.Sprintf("row %d", row), Reason: "has the same key as an earlier row: " + strings.TrimPrefix(key, "title:")})
			continue
		}
		seen[key] = true
		status := cell("status")
		item := Item{
			Key: key, URL: cell("url"), Title: title, Description: cell("description"),
			Status:    Status{Name: status, Kind: csvKind(status)},
			Priority:  csvPriority(cell("priority")),
			ParentKey: cell("parent"), Module: cell("module"),
		}
		if item.Status.Name == "" {
			item.Status.Name = "(no status)"
		}
		if s.options.OnlyOpen && !item.Open() {
			continue
		}
		for _, l := range splitList(cell("labels")) {
			item.Labels = append(item.Labels, l)
		}
		for _, a := range splitList(cell("assignees")) {
			if strings.Contains(a, "@") {
				item.Assignees = append(item.Assignees, Person{Name: a, Email: a})
			} else {
				item.Assignees = append(item.Assignees, Person{Name: a})
			}
		}
		for field, into := range map[string]*string{"due": &item.DueDate, "start": &item.StartDate} {
			if v := cell(field); v != "" {
				if day, ok := csvDay(v); ok {
					*into = day
				} else {
					batch.Skipped = append(batch.Skipped, Skip{Key: displayKey(key), Reason: fmt.Sprintf("the date %q is not understood, so it was left out", v)})
				}
			}
		}
		if c := cell("cycle"); c != "" {
			item.Cycle = &Plan{Name: c}
		}
		if v := cell("created"); v != "" {
			if t, ok := csvTime(v); ok {
				item.CreatedAt = t
			}
		}
		batch.Items = append(batch.Items, item)
		if len(batch.Items)%200 == 0 {
			found(len(batch.Items))
		}
	}
	found(len(batch.Items))
	return batch, nil
}

// displayKey is the key as people know it.
func displayKey(key string) string { return strings.TrimPrefix(key, "title:") }

func splitList(v string) []string {
	var out []string
	for _, part := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ';' || r == '|' || r == '\n' }) {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

var csvLayouts = []string{"2006-01-02", time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006/01/02", "Jan 2, 2006", "2 Jan 2006", "02/Jan/06", "02/Jan/06 3:04 PM", "January 2, 2006"}

func csvTime(v string) (time.Time, bool) {
	for _, layout := range csvLayouts {
		if t, err := time.Parse(layout, v); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func csvDay(v string) (string, bool) {
	t, ok := csvTime(v)
	if !ok {
		return "", false
	}
	return t.Format("2006-01-02"), true
}

// csvKind guesses the state group of a status from its name.
func csvKind(status string) string {
	s := strings.ToLower(status)
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(s, w) {
				return true
			}
		}
		return false
	}
	switch {
	case s == "":
		return ""
	case has("cancel", "won't", "wont", "declin", "duplicate", "not planned", "rejected"):
		return "cancelled"
	case has("done", "closed", "complete", "resolved", "shipped", "released", "fixed"):
		return "completed"
	case has("progress", "doing", "review", "started", "testing", "qa", "active"):
		return "started"
	case has("backlog", "icebox", "triage", "later"):
		return "backlog"
	default:
		return "unstarted"
	}
}

// csvPriority turns a priority word into an kam priority.
func csvPriority(word string) string {
	switch strings.ToLower(strings.TrimSpace(word)) {
	case "urgent", "highest", "critical", "blocker", "p0", "1":
		return "urgent"
	case "high", "p1", "2":
		return "high"
	case "medium", "normal", "p2", "3":
		return "medium"
	case "low", "lowest", "minor", "trivial", "p3", "p4", "4":
		return "low"
	default:
		return "none"
	}
}
