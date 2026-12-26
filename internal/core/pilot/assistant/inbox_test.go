package assistant

import (
	"strings"
	"testing"
	"time"

	"kam/internal/core/inbox"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestInboxPage(t *testing.T) {
	at := pgtype.Timestamptz{Time: time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC), Valid: true}
	rows := []inbox.Entry{
		{ActivityID: 7, ProjectKey: "ATL", Number: 1, Title: "Login", ActorName: "Robin", Field: "comment", NewValue: "see @you", Mentioned: true, At: at},
		{ActivityID: 9, ProjectKey: "OPS", Number: 2, Title: "Hidden", ActorName: "Sam", Field: "state", At: at},
		{ActivityID: 8, ProjectKey: "ATL", Number: 3, Title: "Deploy", ActorName: "Sam", Field: "state", OldValue: "Todo", NewValue: "Done", Seen: true, At: at},
		{ActivityID: 5, ProjectKey: "ATL", Number: 4, Title: "Docs", ActorName: "Kai", Field: "assignee", NewValue: "you", At: at},
	}
	who := Caller{Projects: []string{"ATL"}}
	kolkata, _ := time.LoadLocation("Asia/Kolkata")
	got := inboxPage(rows, who, 2, kolkata)
	for _, want := range []string{
		"2026-12-26 15:30 · read · ATL-3 Deploy · Sam changed state from Todo to Done\n",
		"unread · ATL-1 Login · Robin commented: see @you (mentions them)\n",
		"1 entries of projects this chat does not use were left out.",
		"More: call again with before=7.",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("%q lacks %q", got, want)
		}
	}
	if strings.Contains(got, "OPS") || strings.Contains(got, "Docs") {
		t.Fatal(got)
	}
	if got := inboxPage(rows, who, 20, time.UTC); strings.Contains(got, "More:") || !strings.Contains(got, "Kai set assignee to you") {
		t.Fatal(got)
	}
	if got := inboxPage(nil, who, 20, time.UTC); got != "Nothing here.\n" {
		t.Fatal(got)
	}
}
