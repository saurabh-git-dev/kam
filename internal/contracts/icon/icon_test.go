package icon

import (
	"strings"
	"testing"
	"unicode"
)

// isEmoji says whether a rune is in the blocks where standard emoji live, which every Slack workspace has.
func isEmoji(r rune) bool {
	for _, block := range [][2]rune{{0x1F000, 0x1FAFF}, {0x2600, 0x27BF}, {0x2300, 0x23FF}, {0x2190, 0x21FF}, {0x2B00, 0x2BFF}, {0x25A0, 0x25FF}} {
		if r >= block[0] && r <= block[1] {
			return true
		}
	}
	return false
}

func TestEachIconHasOneEmojiAndItsOwnName(t *testing.T) {
	names := map[string]bool{}
	for _, one := range All {
		if one.Name == "" || strings.TrimSpace(one.Name) != one.Name || strings.ToLower(one.Name) != one.Name {
			t.Errorf("%q: a name is lowercase, without spaces around it", one.Name)
		}
		if names[one.Name] {
			t.Errorf("%q is in the table twice", one.Name)
		}
		names[one.Name] = true
		// One emoji: one character, with the variation selector that asks for its emoji look at most.
		runes := []rune(strings.TrimSuffix(one.Emoji, "️"))
		if len(runes) != 1 || !isEmoji(runes[0]) || unicode.IsLetter(runes[0]) {
			t.Errorf("%s: %q is not one standard emoji", one.Name, one.Emoji)
		}
		if one.Group == "" || strings.TrimSpace(one.Words) == "" {
			t.Errorf("%s: give its group and search words", one.Name)
		}
	}
	for _, kept := range []string{"circle", "backlog", "progress", "review", "done", "cancel", "copy", "inbox", "ban", "pause", "question", "tag", "flag", "bug", "star", "clock"} {
		if !names[kept] {
			t.Errorf("%s is stored on statuses and labels already: keep its name", kept)
		}
	}
	if Prefixed("review", "In Review") != "👀 In Review" || Prefixed("gone", "Done") != "Done" {
		t.Error("Prefixed puts an icon's emoji before the text, and nothing for an unknown icon")
	}
}
