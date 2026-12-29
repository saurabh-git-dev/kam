package engine

import (
	"kam/internal/contracts/points/inference"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestASummaryStandsForWhatCameBefore(t *testing.T) {
	question := Message{Role: "user", Content: pack(inference.TextBlock("<context>today</context>"), inference.TextBlock("How is TST-1?"))}
	answer := Message{Role: "assistant", Content: pack(inference.Block{Kind: inference.KindThought}, inference.TextBlock("It is started."))}
	got := Transcript([]Message{question, answer})
	if got != "Person: How is TST-1?\n\nPilot: It is started." || strings.Contains(got, "today") {
		t.Fatalf("%q", got)
	}

	replayed := FromSummary(Summary("TST-1 is started."))
	if len(replayed) != 2 || replayed[0].Role != "user" || replayed[1].Role != "assistant" || AsksToGoOn(replayed[0]) {
		t.Fatalf("%+v", replayed)
	}
	// A summary of a chat that was summarised before carries the earlier summary on.
	if got := Transcript(append(replayed, question)); got != "Summary of what came before:\nTST-1 is started.\n\nPerson: How is TST-1?" {
		t.Fatalf("%q", got)
	}

	now := time.Now()
	shown, err := Show([]Message{question, answer, {Role: "summary", Content: Summary("TST-1 is started.")}}, []string{"", "", ""}, []time.Time{now, now, now})
	if err != nil || len(shown) != 3 || shown[2].Role != "summary" || shown[2].Parts[0].Text != "TST-1 is started." {
		t.Fatalf("%+v %v", shown, err)
	}
}

func TestALongTranscriptIsCutBetweenMessages(t *testing.T) {
	transcript := "Person: one\n\nPilot: two\n\nPerson: three"
	if got := Chunks(transcript, 0); len(got) != 1 || got[0] != transcript {
		t.Fatalf("no size keeps it whole: %q", got)
	}
	if got := Chunks(transcript, 25); len(got) != 2 || got[0] != "Person: one\n\nPilot: two" || got[1] != "Person: three" {
		t.Fatalf("cut between messages: %q", got)
	}
	long := "Person: " + strings.Repeat("é", 20)
	got := Chunks(long, 15)
	if strings.Join(got, "") != long {
		t.Fatalf("a long message loses nothing: %q", got)
	}
	for _, part := range got {
		if len(part) > 15 || !utf8.ValidString(part) {
			t.Fatalf("each part fits and keeps whole characters: %q", part)
		}
	}
}
