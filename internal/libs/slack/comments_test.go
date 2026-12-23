package slack

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCutMarkdown(t *testing.T) {
	for _, test := range []struct {
		text  string
		limit int
		want  string
		cut   bool
	}{
		{" short ", 10, "short", false},
		{"first line\nsecond line", 14, "first line", true},
		{"one two three", 9, "one two…", true},
		{"see **these words** now", 12, "see **these**…", true},
		{"please ask [@Nora Diaz](person:00000000-0000-0000-0000-000000000000) now", 30, "please ask…", true},
		{"**one two\nthree four** five", 16, "**one two**", true},
		{"**one two\nthree four** five", 24, "**one two**\n**three**…", true},
		{"ééééé ééééé", 8, "ééééé…", true},
	} {
		if got, cut := CutMarkdown(test.text, test.limit); got != test.want || cut != test.cut {
			t.Errorf("%q: got %q %v, want %q", test.text, got, cut, test.want)
		}
	}
}

func TestWholeComment(t *testing.T) {
	const comment = "Look:\n\n- **one**\n- two\n\n| A | B |\n|--|--|\n| c | d |\n| e | f |"
	table := true
	real, _ := json.Marshal(WholeComment(comment, &table))
	for _, want := range []string{`"rich_text_list"`, `"bold":true`, `"data_table"`, `"text":"f"`} {
		if !strings.Contains(string(real), want) {
			t.Errorf("no %s in %s", want, real)
		}
	}
	if table {
		t.Error("a message holds one table")
	}
	list, _ := json.Marshal(WholeComment(comment, &table))
	if strings.Contains(string(list), "data_table") || !strings.Contains(string(list), `"text":"e"`) {
		t.Errorf("the table is no list: %s", list)
	}
}
