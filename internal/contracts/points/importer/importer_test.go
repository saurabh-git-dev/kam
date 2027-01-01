package importer

import "testing"

func TestGuessKind(t *testing.T) {
	for status, want := range map[string]string{"": "", "Won't do": "cancelled", "Shipped": "completed", "In review": "started", "Icebox": "backlog", "Next up": "unstarted"} {
		if got := GuessKind(status); got != want {
			t.Errorf("%q is %q, want %q", status, got, want)
		}
	}
}
