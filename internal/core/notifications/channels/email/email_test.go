package email

import (
	"strings"
	"testing"

	"kam/internal/contracts/notify"
)

func TestBody(t *testing.T) {
	n := func(number int64, field string) notify.Notice {
		return notify.Notice{ProjectKey: "KAM", Number: number, Title: "Fix login", Field: field, ActorName: "Dana", ChangedState: "Done", Comment: "secret words"}
	}
	one := body([]notify.Notice{n(12, "comment")}, "https://kam.test")
	if one != "- Dana commented on KAM-12 · Fix login\n\nOpen your kam inbox:\nhttps://kam.test/inbox" || strings.Contains(one, "secret") {
		t.Errorf("one: %q", one)
	}
	if got := subject([]notify.Notice{n(7, "state")}); got != "KAM-7 was marked Done" {
		t.Errorf("subject: %q", got)
	}
	var many []notify.Notice
	for i := range 8 {
		many = append(many, n(int64(i+1), "comment"))
	}
	got := body(many, "https://kam.test")
	if strings.Count(got, "\n- ")+1 != shown || !strings.Contains(got, "To see the other 3 updates, open your inbox:\nhttps://kam.test/inbox") {
		t.Errorf("many: %q", got)
	}
	if subject(many) != "8 updates in kam" {
		t.Errorf("subject of many: %q", subject(many))
	}
}
