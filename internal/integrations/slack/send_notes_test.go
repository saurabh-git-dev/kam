package slack

import (
	"reflect"
	"strings"
	"testing"

	"kam/internal/contracts/notify"
)

func TestNoteBlocks(t *testing.T) {
	for markdown, want := range map[string][]string{
		"":                        {"section"},
		"Call **Ana**":            {"section", "rich_text"},
		"First\n\n- one\n- two\n": {"section", "rich_text"},
		// A full report of about 5,000 characters goes whole, over two blocks.
		strings.Repeat("- ATL-1 a line of work that goes on for a while\n", 100): {"section", "rich_text", "rich_text"},
	} {
		var got []string
		for _, block := range noteBlocks("https://kam.example", notify.Note{Title: "Call", Path: "/inbox", Markdown: markdown}) {
			got = append(got, block["type"].(string))
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q: top-level blocks %v, want %v", markdown, got, want)
		}
	}
}
