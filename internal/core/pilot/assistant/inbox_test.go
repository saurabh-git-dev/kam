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
	got := inboxPage(rows, nil, who, 2, inboxCursor{}, kolkata)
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
	if got := inboxPage(rows, nil, who, 20, inboxCursor{}, time.UTC); strings.Contains(got, "More:") || !strings.Contains(got, "Kai set assignee to you") {
		t.Fatal(got)
	}
	if got := inboxPage(nil, nil, who, 20, inboxCursor{}, time.UTC); got != "Nothing here.\n" {
		t.Fatal(got)
	}
}

func TestInboxPageWithReminders(t *testing.T) {
	at := func(hour int) pgtype.Timestamptz {
		return pgtype.Timestamptz{Time: time.Date(2026, 12, 26, hour, 0, 0, 0, time.UTC), Valid: true}
	}
	rows := []inbox.Entry{
		{ActivityID: 9, ProjectKey: "ATL", Number: 1, Title: "Login", ActorName: "Robin", Field: "state", NewValue: "Done", At: at(11)},
		{ActivityID: 8, ProjectKey: "ATL", Number: 2, Title: "Deploy", ActorName: "Sam", Field: "state", NewValue: "Done", At: at(8)},
	}
	runs := []inbox.ReminderEntry{
		{ID: 4, Title: "Stretch", Status: "sent", Body: "Stand up", ShownAt: at(12)},
		{ID: 3, Title: "Plan", Status: "failed", Reason: "No model", Body: "Pilot did not run", ShownAt: at(10), Seen: true},
	}
	who := Caller{Projects: []string{"ATL"}}
	got := inboxPage(rows, runs, who, 3, inboxCursor{}, time.UTC)
	want := "2026-12-26 12:00 · unread · reminder Stretch · sent: Stand up\n" +
		"2026-12-26 11:00 · unread · ATL-1 Login · Robin set state to Done\n" +
		"2026-12-26 10:00 · read · reminder Plan · failed: No model\n" +
		"More: call again with before=9 and reminders_before=3.\n"
	if got != want {
		t.Fatalf("got %q", got)
	}
	// The next page goes on from both cursors; the runs, all looked at, add nothing more.
	if got := inboxPage(rows[1:], nil, who, 3, inboxCursor{9, 3}, time.UTC); strings.Contains(got, "More:") || !strings.Contains(got, "ATL-2") {
		t.Fatal(got)
	}
	// A list not looked at keeps the cursor it came with.
	if got := inboxPage(rows, runs, who, 1, inboxCursor{entries: 20}, time.UTC); !strings.Contains(got, "before=20 and reminders_before=4.") {
		t.Fatal(got)
	}
}
