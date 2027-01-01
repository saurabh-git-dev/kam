package csv

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/points/importer"
)

func fetch(t *testing.T, src importer.Source) (importer.Batch, importer.Table) {
	t.Helper()
	batch, err := src.Fetch(context.Background(), func(int) {})
	if err != nil {
		t.Fatal(err)
	}
	return batch, src.(importer.Tabular).Table()
}

func readFile(t *testing.T, name string, o importer.Options) (importer.Batch, importer.Table) {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return fetch(t, NewCSV(name, data, o))
}

func text(content string) importer.Tabular {
	return NewCSV("x.csv", []byte(content), importer.Options{}).(importer.Tabular)
}

func fields(table importer.Table) map[string]string {
	read := map[string]string{}
	for _, one := range table.Columns {
		if one.Field != "" {
			read[one.Field] = one.Name
		}
	}
	return read
}

func reasons(batch importer.Batch) (all string) {
	for _, s := range batch.Skipped {
		all += s.Key + ": " + s.Reason + "\n"
	}
	return all
}

func TestCSV(t *testing.T) {
	batch, table := readFile(t, "work.csv", importer.Options{})
	if len(batch.Items) != 3 {
		t.Fatalf("%d items: %+v", len(batch.Items), batch.Items)
	}
	first := batch.Items[0]
	if first.Key != "WEB-1" || first.Title != "Set up the build" || first.Status.Kind != "started" || first.Priority != "high" ||
		strings.Join(first.Labels, "|") != "build|ci" || first.Assignees[0].Email != "sam@example.com" || first.DueDate != "2027-02-01" ||
		first.Cycle == nil || first.Cycle.Name != "Sprint 3" || first.Module != "Launch" || first.URL != "https://tracker.example.com/WEB-1" {
		t.Fatalf("%+v", first)
	}
	second := batch.Items[1]
	if second.Status.Kind != "completed" || second.DueDate != "2027-03-02" || second.ParentKey != "WEB-1" || second.Assignees[0].Email != "" {
		t.Fatalf("%+v", second)
	}
	if batch.Items[2].Status.Kind != "cancelled" || batch.Items[2].Priority != "urgent" {
		t.Fatalf("%+v", batch.Items[2])
	}
	for _, want := range []string{"row 4: has no title", "row 5: has the same key", `WEB-4: the date "not a date"`} {
		if !strings.Contains(reasons(batch), want) {
			t.Errorf("missing %q in\n%s", want, reasons(batch))
		}
	}
	if read := fields(table); read["cycle"] != "Sprint" || read["description"] != "Description" || table.Rows != 5 {
		t.Fatalf("%+v", table)
	}
	open, _ := readFile(t, "work.csv", importer.Options{OnlyOpen: true})
	if len(open.Items) != 1 || open.Items[0].Key != "WEB-1" {
		t.Fatalf("%+v", open.Items)
	}
}

func TestAsanaExport(t *testing.T) {
	batch, table := readFile(t, "asana.csv", importer.Options{})
	if len(batch.Items) != 3 || len(batch.Skipped) != 0 || table.DatesOpen {
		t.Fatalf("%+v %+v", batch, table)
	}
	plan, copywriting, name := batch.Items[0], batch.Items[1], batch.Items[2]
	if plan.Key != "1201" || plan.Status.Name != "To do" || plan.Assignees[0].Email != "ada@example.com" || plan.Description != "Ask *everyone*" ||
		strings.Join(plan.Labels, "|") != "launch|web" || plan.StartDate != "2026-02-01" || plan.DueDate != "2026-02-20" || plan.CreatedAt.IsZero() {
		t.Fatalf("%+v", plan)
	}
	if copywriting.ParentKey != "1201" || copywriting.Status != (importer.Status{Name: "To do (completed)", Kind: "completed"}) {
		t.Fatalf("%+v", copywriting)
	}
	if name.Status.Name != "Done" {
		t.Fatalf("%+v", name)
	}
}

func TestJiraExport(t *testing.T) {
	batch, table := readFile(t, "jira.csv", importer.Options{})
	if len(batch.Items) != 2 || len(batch.Skipped) != 0 {
		t.Fatalf("%+v", batch)
	}
	epic, part := batch.Items[0], batch.Items[1]
	if epic.Key != "WEB-1" || strings.Join(epic.Labels, "|") != "auth|mail" || epic.Cycle.Name != "Sprint 2" || epic.Module != "1.0" ||
		epic.DueDate != "2026-03-02" || !epic.CreatedAt.Equal(time.Date(2026, 1, 3, 15, 4, 0, 0, time.UTC)) {
		t.Fatalf("%+v", epic)
	}
	if part.ParentKey != "WEB-1" || part.Cycle != nil {
		t.Fatalf("%+v", part)
	}
	for _, one := range table.Columns {
		if one.Name == "Custom field (Empty)" {
			t.Fatal("a column without values is listed")
		}
		if one.Name == "Labels" && (one.Field != "labels" || one.Frequent[0] != importer.Value{Text: "auth", Count: 2} || !reflect.DeepEqual(one.Samples, []string{"auth", "mail"})) {
			t.Fatalf("%+v", one)
		}
	}
}

func TestMatch(t *testing.T) {
	src := text("Aufgabe,Stand,Bis\nEins,Fertig,03/04/2026\n")
	batch, table := fetch(t, src)
	if len(batch.Items) != 0 || len(table.Columns) != 3 || len(fields(table)) != 0 {
		t.Fatalf("%+v %+v", batch, table)
	}
	columns := map[string]string{"title": "Aufgabe", "status": "Stand", "due": "Bis"}
	src.Match(importer.Matching{Columns: columns})
	batch, table = fetch(t, src)
	if len(batch.Items) != 1 || batch.Items[0].DueDate != "" || !table.DatesOpen || !strings.Contains(reasons(batch), "day first or month first") ||
		!reflect.DeepEqual(fields(table), columns) {
		t.Fatalf("%+v %+v", batch, table)
	}
	for first, want := range map[bool]string{true: "2026-04-03", false: "2026-03-04"} {
		src.Match(importer.Matching{Columns: columns, DayFirst: &first})
		if batch, table = fetch(t, src); batch.Items[0].DueDate != want || !table.DatesOpen || len(batch.Skipped) != 0 {
			t.Fatalf("day first %v: %+v %+v", first, batch, table)
		}
	}
}

func TestDateOrder(t *testing.T) {
	for _, one := range []struct{ due, start, want string }{
		{"13/04/2026", "", "2026-04-13"},
		{"04/13/2026", "", "2026-04-13"},
		{"3.4.26", "25.3.2026", "2026-04-03"},
		{"03-04-2026 15:30", "03-25-2026", "2026-03-04"},
		{"31/02/2026", "", ""},
	} {
		batch, table := fetch(t, text("Title,Due,Start\nOne,"+one.due+","+one.start+"\n"))
		if batch.Items[0].DueDate != one.want || table.DatesOpen {
			t.Errorf("%s with %s is %q, want %q", one.due, one.start, batch.Items[0].DueDate, one.want)
		}
	}
	at, understood, _ := readDate("03/04/2026 3:04 pm", dayFirst)
	if !understood || !at.Equal(time.Date(2026, 4, 3, 15, 4, 0, 0, time.UTC)) {
		t.Error(at)
	}
	if orderOf([]string{"13/04/2026", "04/13/2026"}) != openOrder {
		t.Error("a column with both orders has one")
	}
}

func TestCSVShape(t *testing.T) {
	if _, err := NewCSV("x.csv", nil, importer.Options{}).Fetch(context.Background(), func(int) {}); err == nil {
		t.Fatal("an empty file was read")
	}
	batch, _ := fetch(t, text("\xef\xbb\xbfTitle;Status\nOne;Done\n"))
	if len(batch.Items) != 1 || batch.Items[0].Key != "title:one" {
		t.Fatal(batch)
	}
	batch, table := fetch(t, text("Title\t\nOne\x00\tkept\n"))
	if batch.Items[0].Title != "One" || len(table.Columns) != 2 || table.Columns[1].Name != "Column 2" {
		t.Fatalf("%+v %+v", batch, table)
	}
}
