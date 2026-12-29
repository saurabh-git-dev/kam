package engine

import (
	"strings"
	"testing"

	"kam/internal/contracts/points/inference"
)

func TestShorten(t *testing.T) {
	long := strings.Repeat("found ", 200)
	results := func(texts ...string) Message {
		blocks := make([]inference.Block, len(texts))
		for i, text := range texts {
			blocks[i] = inference.Block{Kind: inference.KindResult, ID: string(rune('a' + i)), Text: text}
		}
		return Message{Role: "user", Content: pack(blocks...)}
	}
	call := Message{Role: "assistant", Content: pack(inference.Block{Kind: inference.KindCall, ID: "a", Name: "get_item"})}
	history := []Message{Said("question"), call, results(long, "short"), call, results(long)}
	out, freed := Shorten(history, 2)
	if freed < len(long)-200 {
		t.Fatalf("freed %d", freed)
	}
	first, _ := inference.Unpack(out[2].Content)
	if !strings.HasPrefix(first[0].Text, shortenedMark) || first[0].ID != "a" || first[1].Text != "short" {
		t.Fatalf("an older result was not shortened, or its call lost: %+v", first)
	}
	if Size(out[4]) != len(long) || Size(out[2]) != len("short") {
		t.Fatal("the newest results must stay whole")
	}
	if string(history[2].Content) == string(out[2].Content) {
		t.Fatal("the history given was changed in place")
	}
	if _, again := Shorten(out, 2); again != 0 {
		t.Fatal("a shortened result was shortened again")
	}
	told := Shortened(out[4], []string{"TST-1 is late"})
	if blocks, _ := inference.Unpack(told.Content); !strings.Contains(blocks[len(blocks)-1].Text, "- TST-1 is late") {
		t.Fatal("the notes did not come with the news")
	}
}
