package projects

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// A long change in a script with multi-byte letters is cut between letters, not inside one.
func TestExportHistoryCutsWholeLetters(t *testing.T) {
	old, now := strings.Repeat("नमस्ते ", 40), strings.Repeat("🙂", 150)
	item := exportedItem{Key: "EXP-1", Title: "Long", State: "Todo", Priority: "none"}
	item.Activity = append(item.Activity, struct {
		At, By, Field string
		Old, New      *string
		ReplyTo       *int64
	}{At: "2026-12-15T10:00:00Z", By: "Robin", Field: "title", Old: &old, New: &now})
	page := itemPage(item, false)
	if !utf8.ValidString(page) {
		t.Fatal("the export page is not valid UTF-8")
	}
	line := page[strings.Index(page, "- 2026"):]
	if !strings.Contains(line, "…") || utf8.RuneCountInString(line[strings.Index(line, "title: ")+len("title: "):]) > 201 {
		t.Fatalf("the change was not cut to 200 letters: %q", line)
	}
}
