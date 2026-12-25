package imports

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"
	"kam/internal/contracts/importer"
	"kam/internal/core/imports/queries"
)

func readCSV(t *testing.T, o importer.Options) (importer.Batch, importer.Columns) {
	t.Helper()
	data, err := os.ReadFile("testdata/csv/work.csv")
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

func TestCleanText(t *testing.T) {
	batch, _ := readCSV(t, importer.Options{})
	got := cleanText(batch.Items[0].Description, "")
	if strings.Contains(got, "abcdefgh12345678") {
		t.Fatalf("a secret was kept: %q", got)
	}
	title := cleanTitle(batch.Items[2].Title)
	if got := cleanText(title, ""); strings.Contains(got, "](person:") {
		t.Fatalf("a mention was made: %q", got)
	}
	long := cleanText(strings.Repeat("a", 20000), "https://tracker.example.com/1")
	if len([]rune(long)) != 10000 || !strings.HasSuffix(long, "https://tracker.example.com/1.") {
		t.Fatalf("%d %q", len([]rune(long)), long[len(long)-60:])
	}
	if cleanTitle("  ") != "(no title)" || sourceLink("javascript:alert(1)") != "" {
		t.Fatal("bad title or link kept")
	}
}

func TestSuggest(t *testing.T) {
	todo, doing, done, dropped := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	states := []queries.ImportStatesRow{
		{ID: todo, Name: "Todo", StateGroup: "unstarted"},
		{ID: doing, Name: "In Progress", StateGroup: "started", Aliases: []string{"Doing", "open"}},
		{ID: done, Name: "Done", StateGroup: "completed"},
		{ID: dropped, Name: "Cancelled", StateGroup: "cancelled"},
	}
	found := []importer.Item{
		{Status: importer.Status{Name: "doing", Kind: "started"}},
		{Status: importer.Status{Name: "Shipped", Kind: "completed"}},
		{Status: importer.Status{Name: "Shipped", Kind: "completed"}},
		{Status: importer.Status{Name: "Icebox", Kind: "backlog"}},
		{Status: importer.Status{Name: "Won't do", Kind: "cancelled"}},
		{Status: importer.Status{Name: "Open", Kind: "unstarted"}},
	}
	got := Suggest(found, states)
	want := map[string]uuid.UUID{"doing": doing, "Shipped": done, "Icebox": todo, "Won't do": dropped, "Open": todo}
	for _, c := range got {
		if c.State != want[c.Name].String() {
			t.Errorf("%s → %s", c.Name, c.State)
		}
	}
	if len(got) != 5 || got[1].Count != 2 {
		t.Fatalf("%+v", got)
	}
}
