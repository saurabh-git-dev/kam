package csv

import (
	"context"
	"fmt"
	"strings"
	"time"

	"kam/internal/contracts/points/importer"
)

type csvSource struct {
	name     string
	data     []byte
	options  importer.Options
	matching importer.Matching
	table    *table
	shown    importer.Table
}

// NewCSV reads a CSV file with a header row, as people write one and as Asana and Jira export it. Columns are matched by
// their names (see columnNames) until Match says otherwise; without a title column there are no items. Without a key
// column, the title is the key, so a later run finds the item again only by its title.
func NewCSV(fileName string, data []byte, o importer.Options) importer.Source {
	return &csvSource{name: fileName, data: data, options: o}
}

func (s *csvSource) Name() string { return Kind }

func (s *csvSource) Table() importer.Table { return s.shown }

func (s *csvSource) Match(m importer.Matching) { s.matching = m }

func (s *csvSource) Fetch(ctx context.Context, found func(int)) (importer.Batch, error) {
	if s.table == nil {
		read, err := readTable(s.data)
		if err != nil {
			return importer.Batch{}, err
		}
		s.table, s.data = read, nil
	}
	columns := s.matching.Columns
	if columns == nil {
		columns = s.table.byRules()
	}
	r := newReader(s.table, columns, s.matching.DayFirst)
	s.shown = importer.Table{Columns: s.table.describe(columns), Rows: len(s.table.rows), DatesOpen: r.datesOpen}
	// Every CSV file of a project shares one site: a later export has another name, and its keys still name the same items.
	batch := importer.Batch{Site: "csv", Label: strings.TrimSpace("CSV " + s.name), Skipped: append([]importer.Skip(nil), s.table.skipped...)}
	if _, ok := r.at["title"]; !ok {
		return batch, nil
	}
	lines := map[string]int{}
	for _, row := range s.table.rows {
		if err := ctx.Err(); err != nil {
			return importer.Batch{}, err
		}
		item, skipped := r.item(row)
		if item.Key != "" && lines[item.Key] > 0 {
			skipped = []importer.Skip{{Key: fmt.Sprintf("row %d", row.line), Reason: "has the same key as an earlier row: " + importer.ShownKey(item.Key)}}
			item.Key = ""
		}
		if item.Key == "" {
			batch.Skipped = append(batch.Skipped, skipped...)
			continue
		}
		lines[item.Key] = row.line
		if s.options.OnlyOpen && !item.Open() {
			continue
		}
		batch.Skipped = append(batch.Skipped, skipped...)
		batch.Items = append(batch.Items, item)
		if len(batch.Items)%200 == 0 {
			found(len(batch.Items))
		}
	}
	linkParents(batch.Items, r.otherKeys)
	found(len(batch.Items))
	return batch, nil
}

// reader makes items of a table's rows.
type reader struct {
	at        map[string]int
	orders    map[string]dayOrder
	datesOpen bool
	// ids are the columns that could be a key, such as Jira's issue id beside its issue key.
	ids []int
	// otherKeys are the keys of items by their other ids and titles, as parents are written in some exports: Jira's by
	// the issue id, Asana's by the title. An empty key means that several items have it.
	otherKeys map[string]string
}

var dateFields = []string{"due", "start", "created", "completed"}

func newReader(t *table, columns map[string]string, chosen *bool) *reader {
	r := &reader{at: map[string]int{}, orders: map[string]dayOrder{}, otherKeys: map[string]string{}}
	for i, name := range t.names {
		for field, column := range columns {
			if column == name {
				r.at[field] = i
			}
		}
		for _, known := range columnNames["key"] {
			if simpleName(name) == known {
				r.ids = append(r.ids, i)
			}
		}
	}
	// A column whose own dates fit both orders is read as the other columns of the file are.
	said := map[dayOrder]bool{}
	for _, field := range dateFields {
		i, ok := r.at[field]
		if !ok {
			continue
		}
		var values []string
		for _, row := range t.rows {
			values = append(values, row.cells[i]...)
		}
		r.orders[field] = orderOf(values)
		said[r.orders[field]] = true
	}
	order := openOrder
	switch {
	case said[dayFirst] != said[monthFirst] && said[dayFirst]:
		order = dayFirst
	case said[dayFirst] != said[monthFirst]:
		order = monthFirst
	case said[openOrder]:
		r.datesOpen = true
		if chosen != nil && *chosen {
			order = dayFirst
		} else if chosen != nil {
			order = monthFirst
		}
	}
	for field, one := range r.orders {
		if one == openOrder {
			r.orders[field] = order
		}
	}
	return r
}

// cell is the first value of the field's column.
func (r *reader) cell(one row, field string) string {
	if values := r.cells(one, field); len(values) > 0 {
		return values[0]
	}
	return ""
}

func (r *reader) cells(one row, field string) []string {
	if i, ok := r.at[field]; ok {
		return one.cells[i]
	}
	return nil
}

// item reads one row. Its key is empty when the row makes no item, which skipped then explains.
func (r *reader) item(one row) (item importer.Item, skipped []importer.Skip) {
	title := r.cell(one, "title")
	if title == "" {
		return item, []importer.Skip{{Key: fmt.Sprintf("row %d", one.line), Reason: "has no title"}}
	}
	if len([]rune(title)) > 250 {
		title = string([]rune(title)[:249]) + "…"
	}
	key := r.cell(one, "key")
	if key == "" {
		key = importer.TitleKey + strings.ToLower(title)
	}
	r.remember(one, key, title)
	status := r.cell(one, "status")
	item = importer.Item{
		Key: key, URL: r.cell(one, "url"), Title: title, Description: r.cell(one, "description"),
		Status:    importer.Status{Name: status, Kind: importer.GuessKind(status)},
		Priority:  priority(r.cell(one, "priority")),
		ParentKey: r.cell(one, "parent"), Module: r.cell(one, "module"),
	}
	if status == "" {
		item.Status.Name = "(no status)"
	}
	// Asana keeps a finished task in its section, so the section alone would make it open work.
	if r.cell(one, "completed") != "" && item.Open() {
		item.Status = importer.Status{Name: item.Status.Name + " (completed)", Kind: "completed"}
	}
	for _, cell := range r.cells(one, "labels") {
		item.Labels = append(item.Labels, splitList(cell)...)
	}
	for _, cell := range r.cells(one, "assignees") {
		for _, name := range splitList(cell) {
			person := importer.Person{Name: name}
			if strings.Contains(name, "@") {
				person.Email = name
			}
			item.Assignees = append(item.Assignees, person)
		}
	}
	date := func(field string) (time.Time, bool) {
		value := r.cell(one, field)
		if value == "" {
			return time.Time{}, false
		}
		at, understood, open := readDate(value, r.orders[field])
		if open {
			skipped = append(skipped, importer.Skip{Key: importer.ShownKey(key), Reason: fmt.Sprintf("the date %q can be read day first or month first, so it was left out", value)})
		} else if !understood {
			skipped = append(skipped, importer.Skip{Key: importer.ShownKey(key), Reason: fmt.Sprintf("the date %q is not understood, so it was left out", value)})
		}
		return at, understood
	}
	if at, ok := date("due"); ok {
		item.DueDate = at.Format(time.DateOnly)
	}
	if at, ok := date("start"); ok {
		item.StartDate = at.Format(time.DateOnly)
	}
	item.CreatedAt, _ = date("created")
	// Jira repeats the column for each sprint the issue was in, the newest last.
	if sprints := r.cells(one, "cycle"); len(sprints) > 0 {
		item.Cycle = &importer.Plan{Name: sprints[len(sprints)-1]}
	}
	return item, skipped
}

func (r *reader) remember(one row, key, title string) {
	names := []string{title}
	for _, i := range r.ids {
		names = append(names, one.cells[i]...)
	}
	for _, name := range names {
		if had, ok := r.otherKeys[name]; ok && had != key {
			r.otherKeys[name] = ""
		} else {
			r.otherKeys[name] = key
		}
	}
}

// linkParents gives parents that are named by another id or by their title the key of that item.
func linkParents(items []importer.Item, otherKeys map[string]string) {
	keys := map[string]bool{}
	for _, item := range items {
		keys[item.Key] = true
	}
	for i, item := range items {
		if key := otherKeys[item.ParentKey]; item.ParentKey != "" && !keys[item.ParentKey] && key != "" {
			items[i].ParentKey = key
		}
	}
}

func splitList(v string) []string {
	var out []string
	for _, part := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ';' || r == '|' || r == '\n' }) {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func priority(word string) string {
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
