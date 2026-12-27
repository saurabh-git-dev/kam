package email

import (
	"strings"
	"testing"
	"time"

	"kam/internal/contracts/notify"
)

func notice(number int64, field string) notify.Notice {
	return notify.Notice{ProjectKey: "KAM", Number: number, Title: "Fix login", Field: field, ActorName: "Dana", ChangedState: "Done", State: "Review", Priority: "high",
		DueDate: "2026-12-29", Comment: "can you confirm " + strings.Repeat("this ", 100)}
}

func TestOneChange(t *testing.T) {
	s := sender{origin: "https://kam.test"}
	subject, letter := s.letter(notify.Batch{Notices: []notify.Notice{notice(12, "comment")}}, "Acme")
	_, text, err := letter.Render()
	if err != nil {
		t.Fatal(err)
	}
	if subject != "Dana commented on KAM-12 · Fix login" || letter.Kind != "Comment" || letter.Meta != "by Dana" {
		t.Errorf("subject %q, kind %q, meta %q", subject, letter.Kind, letter.Meta)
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
	subject, letter = s.letter(notify.Batch{Notices: []notify.Notice{notice(7, "overdue")}}, "Acme")
	if subject != "KAM-7 was due 2026-12-29 and is not done yet · Fix login" || letter.Kind != "Overdue" || letter.Meta != "" || len(letter.Parts) != 1 {
		t.Errorf("overdue: %q %+v", subject, letter)
	}
}

func TestSeveralChanges(t *testing.T) {
	s := sender{origin: "https://kam.test"}
	var many []notify.Notice
	for i := range 8 {
		many = append(many, notice(int64(i%3+1), "comment"))
	}
	many[0].Mentioned = true
	subject, letter := s.letter(notify.Batch{Notices: many, Bundled: true}, "Acme")
	_, text, _ := letter.Render()
	if subject != "8 updates in Acme" || letter.Title != "8 updates on 3 items" {
		t.Errorf("subject %q, title %q", subject, letter.Title)
	}
	if strings.Count(text, "\n- ") != shown || !strings.Contains(text, "KAM-1 · Fix login · Review\n- Dana mentioned you\n- Dana commented\n") || !strings.Contains(text, "3 more updates in your inbox.") ||
		strings.Contains(text, "can you confirm") {
		t.Errorf("several: %s", text)
	}

	subject, letter = s.letter(notify.Batch{Notices: many, Bundled: true, Digest: notify.EveryWeek}, "Acme")
	_, text, _ = letter.Render()
	if subject != "Your week in Acme: 8 updates on 3 items" || letter.Kind != "Weekly digest" || !strings.Contains(text, "8 updates · 3 items · 1 mentions") || strings.Count(text, "\n- ") != 8 {
		t.Errorf("digest: %q %s", subject, text)
	}
}

func TestReminder(t *testing.T) {
	s := sender{origin: "https://kam.test"}
	zone := time.FixedZone("Berlin", 3600)
	now := time.Date(2026, 12, 26, 13, 0, 0, 0, zone)
	note := notify.Note{Title: "Check the release", Path: "/reminders", Markdown: "Confirm **the build**.", SetAt: now.Add(-9 * time.Minute), Repeat: "one-time",
		Item: &notify.NoteItem{Key: "KAM-52", Title: "Release", State: "Review", Path: "/projects/KAM?item=KAM-52"}}
	subject, letter := s.noteLetter(note, now.UTC())
	_, text, _ := letter.Render()
	if subject != "Reminder: Check the release" {
		t.Errorf("subject %q", subject)
	}
	for _, want := range []string{"Reminder · set today at 12:51 · one-time\nCheck the release", "Confirm **the build**.", "KAM-52\nRelease\nReview\nhttps://kam.test/projects/KAM?item=KAM-52",
		"Open reminders: https://kam.test/reminders", "You get this because you set this reminder."} {
		if !strings.Contains(text, want) {
			t.Errorf("the reminder misses %q: %s", want, text)
		}
	}
	note.Path, note.SetAt, note.Repeat = "/pilot?chat=1", now.AddDate(0, 0, -3), "every weekday"
	subject, letter = s.noteLetter(note, now)
	if subject != "Pilot: Check the release" || letter.Kind != "Pilot reminder" || letter.Meta != "set 23 Dec at 13:00 · every weekday" || letter.Button.Label != "Open the chat" {
		t.Errorf("Pilot: %q %+v", subject, letter)
	}
}
