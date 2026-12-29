package imports

import (
	"strings"
	"testing"

	"kam/internal/contracts/points/importer"
	"kam/internal/core/imports/queries"

	"github.com/google/uuid"
)

func TestCleanText(t *testing.T) {
	got := cleanText("Run it on *every* push.\nUse token: abcdefgh12345678", "")
	if strings.Contains(got, "abcdefgh12345678") {
		t.Fatalf("a secret was kept: %q", got)
	}
	title := cleanTitle("Fix the [@Root](person:00000000-0000-0000-0000-000000000001) link")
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
