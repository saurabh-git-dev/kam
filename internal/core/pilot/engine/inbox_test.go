package engine

import (
	"strings"
	"testing"
	"time"

	"kam/internal/core/inbox"
)

func TestInboxPage(t *testing.T) {
	at := func(hour int) time.Time { return time.Date(2026, 12, 26, hour, 0, 0, 0, time.UTC) }
	entries := []inbox.Entry{
		{Kind: "reminder", Title: "Stretch", Text: "Stand up", At: at(12)},
		{Kind: "item", Project: "ATL", Title: "ATL-1 Login", Text: "Robin commented: see @you (mentions them)", At: at(11)},
		{Kind: "item", Project: "OPS", Title: "OPS-2 Hidden", Text: "Sam set state to Done", At: at(10)},
		{Kind: "item", Project: "ATL", Title: "ATL-3 Deploy", Text: "Sam changed state from Todo to Done", Seen: true, At: at(10)},
	}
	who := Caller{Projects: []string{"ATL"}}
	kolkata, _ := time.LoadLocation("Asia/Kolkata")
	got := inboxPage(entries, "abc", who, kolkata)
	want := "2026-12-26 17:30 · unread · reminder: Stretch · Stand up\n" +
		"2026-12-26 16:30 · unread · item: ATL-1 Login · Robin commented: see @you (mentions them)\n" +
		"2026-12-26 15:30 · read · item: ATL-3 Deploy · Sam changed state from Todo to Done\n" +
		"1 entries of projects this chat does not use were left out.\n" +
		"More: call again with cursor=abc.\n"
	if got != want {
		t.Fatalf("got %q", got)
	}
	if got := inboxPage(entries[2:3], "", who, time.UTC); got != "Nothing here.\n1 entries of projects this chat does not use were left out.\n" {
		t.Fatal(got)
	}
	if got := inboxPage(nil, "", who, time.UTC); got != "Nothing here.\n" {
		t.Fatal(got)
	}
	if strings.Contains(inboxPage(entries[:1], "", who, time.UTC), "More:") {
		t.Fatal("the last page has no cursor")
	}
}
