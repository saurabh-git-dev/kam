package csv

import (
	"bytes"
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"

	"kam/internal/contracts/points/importer"
)

// columnNames are the names a column may have for each field, without spaces and signs, in lower case. The earlier name
// wins when a file has several: Jira writes both an issue key and an issue id, Asana the assignee's name and email.
var columnNames = map[string][]string{
	"key":         {"key", "issuekey", "taskid", "identifier", "ticket", "number", "id", "issueid"},
	"title":       {"title", "summary", "name", "subject", "taskname"},
	"description": {"description", "body", "details", "text", "notes"},
	"status":      {"status", "state", "sectioncolumn", "section"},
	"priority":    {"priority"},
	"labels":      {"labels", "label", "tags", "tag"},
	"assignees":   {"assigneeemail", "assignee", "assignees", "assignedto", "owner"},
	"due":         {"duedate", "due", "dueon", "deadline"},
	"start":       {"startdate", "start", "starton", "customfieldstartdate"},
	"parent":      {"parentkey", "parent", "parentid", "parentissue", "parenttask", "customfieldepiclink"},
	"cycle":       {"cycle", "sprint", "iteration"},
	"module":      {"module", "milestone", "epic", "fixversion", "fixversions", "release"},
	"url":         {"url", "link", "sourceurl"},
	"created":     {"created", "createdat", "createddate", "createdon"},
	"completed":   {"completedat", "completedon"},
}

func simpleName(header string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, header)
}

// row holds the cells of one row, by the index of its column in the table.
type row struct {
	line int
	// cells has the values that are not empty; a column that the file repeats gives one for each.
	cells [][]string
}

type table struct {
	names   []string
	rows    []row
	skipped []importer.Skip
}

// readTable reads the whole file once. Columns of the same name become one, and a column without a name that has values
// gets its number for a name.
func readTable(data []byte) (*table, error) {
	data = bytes.ReplaceAll(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")), []byte{0}, nil)
	data = bytes.ToValidUTF8(data, []byte("\uFFFD"))
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	r.Comma = separator(data)
	header, err := r.Read()
	if errors.Is(err, io.EOF) {
		return nil, errors.New("The file is empty. It needs a header row and one row for each item.")
	}
	if err != nil {
		return nil, fmt.Errorf("The file could not be read as CSV: %v", err)
	}
	t := &table{}
	at := make([]int, len(header))
	for i, name := range header {
		name = strings.Join(strings.Fields(name), " ")
		if name == "" {
			name = fmt.Sprintf("Column %d", i+1)
		}
		if at[i] = slices.Index(t.names, name); at[i] < 0 {
			at[i] = len(t.names)
			t.names = append(t.names, name)
		}
	}
	for line := 2; ; line++ {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			return t, nil
		}
		if err != nil {
			t.skipped = append(t.skipped, importer.Skip{Key: fmt.Sprintf("row %d", line), Reason: "could not be read: " + err.Error()})
			continue
		}
		one := row{line: line, cells: make([][]string, len(t.names))}
		filled := false
		for i, cell := range record {
			if cell = strings.TrimSpace(cell); cell != "" && i < len(at) {
				one.cells[at[i]] = append(one.cells[at[i]], cell)
				filled = true
			}
		}
		if filled {
			t.rows = append(t.rows, one)
		}
	}
}

func separator(data []byte) rune {
	first, _, _ := bytes.Cut(data, []byte("\n"))
	best := ','
	for _, one := range ";\t" {
		if bytes.Count(first, []byte(string(one))) > bytes.Count(first, []byte(string(best))) {
			best = one
		}
	}
	return best
}

// byRules gives the column of each field whose name the rules know.
func (t *table) byRules() map[string]string {
	columns := map[string]string{}
	for field, known := range columnNames {
		best := len(known)
		for _, name := range t.names {
			if rank := slices.Index(known, simpleName(name)); rank >= 0 && rank < best {
				best, columns[field] = rank, name
			}
		}
	}
	return columns
}

const (
	mostSamples  = 3
	mostFrequent = 30
)

// describe lists the columns that have a value, with the field each one is read as.
func (t *table) describe(columns map[string]string) []importer.Column {
	fields := map[string]string{}
	for _, field := range importer.Fields {
		if name, ok := columns[field]; ok && fields[name] == "" {
			fields[name] = field
		}
	}
	shown := []importer.Column{}
	for i, name := range t.names {
		counts, order := map[string]int{}, []string{}
		for _, r := range t.rows {
			for _, value := range r.cells[i] {
				if counts[value]++; counts[value] == 1 {
					order = append(order, value)
				}
			}
		}
		if len(order) == 0 {
			continue
		}
		one := importer.Column{Name: name, Field: fields[name], Samples: slices.Clone(order[:min(len(order), mostSamples)]), Frequent: []importer.Value{}}
		slices.SortStableFunc(order, func(a, b string) int { return cmp.Compare(counts[b], counts[a]) })
		for _, value := range order[:min(len(order), mostFrequent)] {
			if counts[value] > 1 {
				one.Frequent = append(one.Frequent, importer.Value{Text: value, Count: counts[value]})
			}
		}
		shown = append(shown, one)
	}
	return shown
}
