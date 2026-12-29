package csv

import (
	"context"
	"os"
	"strings"
	"testing"

	"kam/internal/contracts/points/importer"
)

func readCSV(t *testing.T, o importer.Options) (importer.Batch, importer.Columns) {
	t.Helper()
	data, err := os.ReadFile("testdata/work.csv")
	if err != nil {
		t.Fatal(err)
	}
	src := NewCSV("work.csv", data, o)
	batch, err := src.Fetch(context.Background(), func(int) {})
	if err != nil {
		t.Fatal(err)
	}
	return batch, src.(*csvSource).Columns()
}

func TestCSV(t *testing.T) {
	batch, columns := readCSV(t, importer.Options{})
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
	reasons := ""
	for _, s := range batch.Skipped {
		reasons += s.Key + ": " + s.Reason + "\n"
	}
	for _, want := range []string{"row 4: has no title", "row 5: has the same key", `WEB-4: the date "not a date"`} {
		if !strings.Contains(reasons, want) {
			t.Errorf("missing %q in\n%s", want, reasons)
		}
	}
	if columns.Used["cycle"] != "Sprint" || len(columns.Unused) != 1 || columns.Unused[0] != "Notes" {
		t.Fatalf("%+v", columns)
	}
	open, _ := readCSV(t, importer.Options{OnlyOpen: true})
	if len(open.Items) != 1 || open.Items[0].Key != "WEB-1" {
		t.Fatalf("%+v", open.Items)
	}
}

func TestCSVNeedsTitle(t *testing.T) {
	_, err := NewCSV("x.csv", []byte("Key,Status\nA,Done\n"), importer.Options{}).Fetch(context.Background(), func(int) {})
	if err == nil || !strings.Contains(err.Error(), "no title column") {
		t.Fatal(err)
	}
	if _, err := NewCSV("x.csv", nil, importer.Options{}).Fetch(context.Background(), func(int) {}); err == nil {
		t.Fatal("an empty file was read")
	}
	batch, err := NewCSV("x.csv", []byte("\xef\xbb\xbfTitle;Status\nOne;Done\n"), importer.Options{}).Fetch(context.Background(), func(int) {})
	if err != nil || len(batch.Items) != 1 || batch.Items[0].Key != "title:one" {
		t.Fatal(err, batch)
	}
}
