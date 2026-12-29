package assistant

import (
	"strings"
	"testing"
	"time"
)

func TestNearbySubs(t *testing.T) {
	now := time.Now()
	got := Nearby([]Exchange{{At: now, Asked: "go through TST", Said: "Started.", Subs: []string{"0b1c · working · Go through TST"}}}, now)
	if !strings.Contains(got, "Sub sessions it started (ID · state · task): 0b1c · working · Go through TST.") {
		t.Fatal(got)
	}
	if strings.Contains(Nearby([]Exchange{{At: now, Asked: "hi"}}, now), "Sub sessions") {
		t.Fatal("an exchange without sub sessions names none")
	}
}
