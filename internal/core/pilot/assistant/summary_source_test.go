package assistant

import (
	"strings"
	"testing"
	"time"

	"kam/internal/core/items"

	"github.com/jackc/pgx/v5/pgtype"
)

func said(id, replyTo int64, day int, text string) items.ItemHistoryRow {
	row := items.ItemHistoryRow{ID: id, Field: "comment", Name: "Jordan", NewValue: text,
		At: pgtype.Timestamptz{Time: time.Date(2026, 1, day, 9, 0, 0, 0, time.UTC), Valid: true}}
	if replyTo != 0 {
		row.ReplyTo = &replyTo
	}
	return row
}

func TestThreadsOf(t *testing.T) {
	threads := threadsOf([]items.ItemHistoryRow{said(1, 0, 1, "first"), {ID: 2, Field: "state"}, said(3, 0, 2, "second"), said(4, 1, 3, "late reply"), said(6, 5, 4, "reply to a deleted one")})
	if len(threads) != 3 || !strings.Contains(threads[0].text, "first\n  Reply, 2026-01-03 09:00 Jordan: late reply") || !strings.Contains(threads[1].text, "second") || !strings.Contains(threads[2].text, "deleted one") {
		t.Fatalf("%+v", threads)
	}
	long := strings.Repeat("word ", 1500) + "end"
	if got := threadsOf([]items.ItemHistoryRow{said(1, 0, 1, long)}); !strings.Contains(got[0].text, "end") {
		t.Error("a comment was cut")
	}
}

// source has one thread a day, each of this many characters.
func source(sizes ...int) ItemSource {
	s := ItemSource{about: "TST-1: Long\n"}
	for i, size := range sizes {
		text := "start " + strings.Repeat("ü", size-11) + " end\n"
		s.threads = append(s.threads, thread{started: time.Date(2026, 1, 1+i, 9, 0, 0, 0, time.UTC), text: text, size: size})
	}
	return s
}

func same(count, size int) []int {
	sizes := make([]int, count)
	for i := range sizes {
		sizes[i] = size
	}
	return sizes
}

func TestSplit(t *testing.T) {
	for name, test := range map[string]struct {
		sizes   []int
		threads []int
		since   string
	}{
		"nothing":                       {nil, nil, ""},
		"one part":                      {[]int{20_000, 40_000}, []int{2}, ""},
		"the newest part is full":       {same(7, 20_000), []int{1, 3, 3}, ""},
		"a long thread stays whole":     {[]int{1000, 90_000, 1000}, []int{1, 1, 1}, ""},
		"the oldest are left out":       {same(23, 30_000), []int{2, 2, 2, 2, 2, 2, 2, 2, 2, 2}, "2026-01-04"},
		"as many as fit are not a loss": {same(20, 30_000), []int{2, 2, 2, 2, 2, 2, 2, 2, 2, 2}, ""},
	} {
		s := source(test.sizes...)
		split := s.Split(60_000)
		if len(split.parts) != len(test.threads) || split.Since() != test.since {
			t.Errorf("%s: %d parts since %q", name, len(split.parts), split.Since())
			continue
		}
		left := 0
		for i, want := range test.threads {
			if starts, ends := strings.Count(split.parts[i], "start "), strings.Count(split.parts[i], " end\n"); starts != want || ends != want {
				t.Errorf("%s: part %d has %d starts and %d ends, want %d", name, i, starts, ends, want)
			}
			left += want
		}
		if got := strings.Join(split.parts, ""); got != join(s.threads[len(s.threads)-left:]) {
			t.Errorf("%s: the parts are not the newest threads in order", name)
		}
	}
}

func TestShort(t *testing.T) {
	// Characters count, not bytes.
	if !source(same(8, 22_000)...).Short(180_000) {
		t.Error("176,000 characters do not go in one call")
	}
	if source(same(9, 20_001)...).Short(180_000) {
		t.Error("more than the limit goes in one call")
	}
}

func TestPartsPrompts(t *testing.T) {
	split := source(same(25, 30_000)...).Split(60_000)
	today := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	if len(split.Older()) != maxParts-1 {
		t.Fatal(len(split.Older()))
	}
	first := split.NotesOn(0, "Name customers.", today)
	if !strings.Contains(first.Prompt, "TST-1: Long\nPart 1 of 10") || !strings.Contains(first.System, "Name customers.") {
		t.Error(first.Prompt[:200])
	}
	last := split.Summary([]Notes{{Decided: []datedPoint{{"Use\nGo", "Jordan", "2026-01-03"}}}, {Open: []datedPoint{{"Who tests?", "", "2026-01-09"}}}}, "Name customers.", today)
	for _, want := range []string{"started before 2026-01-06", "part 1 of 10 of the comments:\nDecided, 2026-01-03, Jordan: Use Go\n", "part 2 of 10 of the comments:\nOpen, 2026-01-09: Who tests?\n", split.parts[9]} {
		if !strings.Contains(last.Prompt, want) {
			t.Errorf("missing %.80q", want)
		}
	}
	if !strings.Contains(last.System, "the later one replaces the earlier one") {
		t.Error("the model is not told which note holds")
	}
}

func TestCutClosesCodeBlock(t *testing.T) {
	got := cleanCut("Before\n```\n"+strings.Repeat("row ok\n", 50), 60, "[Shortened]")
	if !strings.HasSuffix(got, "\n```\n[Shortened]") {
		t.Errorf("an open code block must be closed before the marker: %q", got)
	}
	got = cleanCut("```\ncode\n```\n"+strings.Repeat("plain ", 50), 60, "[Shortened]")
	if strings.Count(got, "```") != 2 {
		t.Errorf("a closed code block must stay as it is: %q", got)
	}
}
