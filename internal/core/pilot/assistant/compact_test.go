package assistant

import (
	"strings"
	"testing"
	"time"
)

func TestASummaryStandsForWhatCameBefore(t *testing.T) {
	question := Message{Role: "user", Content: pack(part{Type: "text", Text: "<context>today</context>"}, part{Type: "text", Text: "How is TST-1?"})}
	answer := Message{Role: "assistant", Content: pack(part{Type: "thinking", Text: ""}, part{Type: "text", Text: "It is started."})}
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
