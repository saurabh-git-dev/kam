package assistant

import (
	"strings"
	"testing"
)

func TestNotes(t *testing.T) {
	if got := NoteList([]string{"TST-1 is late", "main.go:12 reads it\nin two places"}); got != "- TST-1 is late\n- main.go:12 reads it\n  in two places" {
		t.Fatalf("notes: %q", got)
	}
	history := FromSummary([]byte(`"Earlier: they asked about TST."`))
	kept := WithNotes(history, []string{"TST-1 is late"})
	if !strings.Contains(string(kept[0].Content), "Your working notes in this session:\\n- TST-1 is late") || string(history[0].Content) == string(kept[0].Content) {
		t.Fatalf("the notes should follow the summary, in a copy: %s", kept[0].Content)
	}
	if got := WithNotes(history, nil); string(got[0].Content) != string(history[0].Content) {
		t.Fatal("no notes, no change")
	}
}
