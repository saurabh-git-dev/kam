package assistant

import (
	"strings"
	"testing"
)

func TestOnlyLooked(t *testing.T) {
	for _, c := range []struct {
		calls []string
		want  bool
	}{{nil, false}, {[]string{"get_item", "read_code"}, true}, {[]string{"get_item", "suggest_changes"}, false}, {[]string{"save_memory"}, false}} {
		var calls []Call
		for _, name := range c.calls {
			calls = append(calls, Call{Name: name})
		}
		if OnlyLooked(calls) != c.want {
			t.Errorf("%v: want %v", c.calls, c.want)
		}
	}
}

func TestUsedUp(t *testing.T) {
	results, _ := Results([]Result{{Call: Call{ID: "1", Name: "get_item"}, Text: "TST-1"}})
	told := string(UsedUp(results, false).Content)
	if !strings.Contains(told, `"TST-1"`) || !strings.Contains(told, "used up, so no tool runs") {
		t.Fatalf("the results should come with the note: %s", told)
	}
	if card := string(UsedUp(results, true).Content); !strings.Contains(card, "prepare the card") {
		t.Fatalf("an answer in research mode may still prepare its card: %s", card)
	}
	if asked := string(AskFindings(results).Content); !strings.Contains(asked, "had no words") {
		t.Fatalf("no request for the findings: %s", asked)
	}
	answer := PartialAnswer("x")
	if said := Said("hi"); string(withText(answer, "no").Content) != string(answer.Content) || string(withText(said, "more").Content) == string(said.Content) {
		t.Fatal("only a message of the person takes a note")
	}
}
