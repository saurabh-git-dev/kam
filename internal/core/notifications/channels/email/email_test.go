package email

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/points/notification"
)

// dueDate is in this year, which the email leaves out of a date.
var dueDate = fmt.Sprintf("%d-12-29", time.Now().Year())

func notice(number int64, field string) notification.Notice {
	return notification.Notice{ProjectKey: "KAM", Number: number, Title: "Fix login", Field: field, ActorName: "Dana", ChangedState: "Done", State: "Review", Priority: "high",
		DueDate: dueDate, Comment: "can you confirm " + strings.Repeat("this ", 100)}
}

func TestOneChange(t *testing.T) {
	s := sender{origin: "https://kam.test"}
	letter := s.letter(notification.Batch{Notices: []notification.Notice{notice(12, "comment")}}, "Acme")
	_, text, err := letter.Render()
	if err != nil {
		t.Fatal(err)
	}
	if letter.Subject != "Dana commented on KAM-12 · Fix login" || letter.Kind != "Comment" || letter.Meta != "by Dana" {
		t.Errorf("subject %q, kind %q, meta %q", letter.Subject, letter.Kind, letter.Meta)
	}
	for _, want := range []string{"KAM-12\nFix login\nReview · High priority · Due 29 Dec\nhttps://kam.test/projects/KAM?item=KAM-12", "> can you confirm this", "Open KAM-12: https://kam.test/projects/KAM?item=KAM-12",
		"Change what you are emailed about: https://kam.test/settings/notifications"} {
		if !strings.Contains(text, want) {
			t.Errorf("the email misses %q: %s", want, text)
		}
	}
	if quote := letter.Parts[1].Quote; len([]rune(quote)) != excerpt || !strings.HasSuffix(quote, "…") {
		t.Errorf("the comment is quoted whole: %d letters", len([]rune(quote)))
	}

	// Only a comment or a mention is quoted, and a reminder of kam itself names nobody.
	letter = s.letter(notification.Batch{Notices: []notification.Notice{notice(7, "overdue")}}, "Acme")
	if letter.Subject != "KAM-7 was due "+dueDate+" and is not done yet · Fix login" || letter.Kind != "Overdue" || letter.Meta != "" || len(letter.Parts) != 1 {
		t.Errorf("overdue: %+v", letter)
	}
}

func TestDay(t *testing.T) {
	this := time.Now().Year()
	for date, want := range map[string]string{
		fmt.Sprintf("%d-03-04", this):   "4 Mar",
		fmt.Sprintf("%d-03-04", this-1): fmt.Sprintf("4 Mar %d", this-1),
		"not a date":                    "not a date",
	} {
		if got := day(date); got != want {
			t.Errorf("day(%q) = %q, want %q", date, got, want)
		}
	}
}

func TestSeveralChanges(t *testing.T) {
	s := sender{origin: "https://kam.test"}
	var many []notification.Notice
	for i := range 8 {
		many = append(many, notice(int64(i%3+1), "comment"))
	}
	many[0].Mentioned = true
	letter := s.letter(notification.Batch{Notices: many, Bundled: true}, "Acme")
	_, text, _ := letter.Render()
	if letter.Subject != "8 updates in Acme" || letter.Title != "8 updates on 3 items" {
		t.Errorf("subject %q, title %q", letter.Subject, letter.Title)
	}
	if strings.Count(text, "\n- ") != shown || !strings.Contains(text, "KAM-1 · Fix login · Review\n- Dana mentioned you\n- Dana commented\n") || !strings.Contains(text, "3 more updates in your inbox.") ||
		strings.Contains(text, "can you confirm") {
		t.Errorf("several: %s", text)
	}

	letter = s.letter(notification.Batch{Notices: many, Bundled: true, Digest: notification.EveryWeek}, "Acme")
	_, text, _ = letter.Render()
	if letter.Subject != "Your week in Acme: 8 updates on 3 items" || letter.Kind != "Weekly digest" || !strings.Contains(text, "8 updates · 3 items · 1 mentions") || strings.Count(text, "\n- ") != 8 {
		t.Errorf("digest: %q %s", letter.Subject, text)
	}
}

func TestReminder(t *testing.T) {
	s := sender{origin: "https://kam.test"}
	zone := time.FixedZone("Berlin", 3600)
	now := time.Date(2026, 12, 26, 13, 0, 0, 0, zone)
	note := notification.Note{Title: "Check the release", Path: "/reminders", Markdown: "Confirm **the build**.", SetAt: now.Add(-9 * time.Minute), Repeat: "one-time",
		Item: &notification.NoteItem{Key: "KAM-52", Title: "Release", State: "Review", Path: "/projects/KAM?item=KAM-52"}}
	letter := s.noteLetter(note, now.UTC())
	_, text, _ := letter.Render()
	if letter.Subject != "Reminder: Check the release" {
		t.Errorf("subject %q", letter.Subject)
	}
	for _, want := range []string{"Reminder · set today at 12:51 · one-time\nCheck the release", "Confirm **the build**.", "KAM-52\nRelease\nReview\nhttps://kam.test/projects/KAM?item=KAM-52",
		"Open reminders: https://kam.test/reminders", "You get this because you set this reminder."} {
		if !strings.Contains(text, want) {
			t.Errorf("the reminder misses %q: %s", want, text)
		}
	}
	note.Path, note.SetAt, note.Repeat = "/pilot/chats/1", now.AddDate(0, 0, -3), "every weekday"
	letter = s.noteLetter(note, now)
	if letter.Subject != "Pilot: Check the release" || letter.Kind != "Pilot reminder" || letter.Meta != "set 23 Dec at 13:00 · every weekday" || letter.Button.Label != "Open the chat" {
		t.Errorf("Pilot: %+v", letter)
	}
}
