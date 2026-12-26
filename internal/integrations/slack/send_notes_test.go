package slack

import (
	"reflect"
	"testing"

	"kam/internal/contracts/notify"
)

func TestNoteBlocks(t *testing.T) {
	for markdown, want := range map[string][]string{
		"":                        {"section"},
		"Call **Ana**":            {"section", "rich_text"},
		"First\n\n- one\n- two\n": {"section", "rich_text"},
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
