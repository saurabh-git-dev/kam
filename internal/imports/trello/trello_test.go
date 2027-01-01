package trello

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/points/importer"
)

func exported(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/board.json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func readBoard(t *testing.T, o importer.Options) []importer.Item {
	t.Helper()
	batch, err := NewTrello(exported(t), o).Fetch(context.Background(), func(int) {})
	if err != nil || batch.Label != "Trello Website" || batch.Site != "trello.com" || len(batch.Skipped) != 0 {
		t.Fatal(batch, err)
	}
	return batch.Items
}

func TestTrello(t *testing.T) {
	items := readBoard(t, importer.Options{})
	if len(items) != 2 {
		t.Fatalf("%+v", items)
	}
	home := items[0]
	if home.Key != "aB3dE5fG" || home.URL != "https://trello.com/c/aB3dE5fG" || home.Status != (importer.Status{Name: "Doing", Kind: "started"}) ||
		strings.Join(home.Labels, "|") != "Design|Light green" || len(home.Assignees) != 1 || home.Assignees[0].Name != "Ada Byron" ||
		home.StartDate != "2026-02-01" || home.DueDate != "2026-02-20" || !home.CreatedAt.Equal(time.Unix(0x65a5e080, 0)) {
		t.Fatalf("%+v", home)
	}
	if want := "With the **new** logo\n\n### Parts\n\n- [x] Header\n- [ ] Footer\n\n### Later\n\n- [ ] Dark mode"; home.Description != want {
		t.Fatalf("%q", home.Description)
	}
	if len(home.Comments) != 2 || home.Comments[0].Body != "First" || home.Comments[0].Author.Name != "Ada Byron" || home.Comments[1].Author.Name != "gone" {
		t.Fatalf("%+v", home.Comments)
	}
	if items[1].Status != (importer.Status{Name: "Doing (completed)", Kind: "completed"}) {
		t.Fatalf("%+v", items[1])
	}
}

func TestTrelloOptions(t *testing.T) {
	if items := readBoard(t, importer.Options{OnlyOpen: true, NoComments: true}); len(items) != 1 || len(items[0].Comments) != 0 {
		t.Fatalf("%+v", items)
	}
	if items := readBoard(t, importer.Options{Archived: true}); len(items) != 4 || items[3].Status.Name != "Old ideas" {
		t.Fatalf("%+v", items)
	}
}

func TestReads(t *testing.T) {
	if !reads("board.json", exported(t)) {
		t.Error("a board is not read")
	}
	for _, other := range []string{"", "Title,Status\nOne,Done\n", `{"cards":[]}`, `[{"cards":[],"lists":[]}]`} {
		if reads("x", []byte(other)) {
			t.Errorf("%q is read", other)
		}
	}
}
