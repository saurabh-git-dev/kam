package email

import (
	"time"

	"kam/internal/contracts/points/notification"
	"kam/internal/platform/email"
)

// Samples are this channel's emails with made-up content, for `kam email-previews`.
func Samples(brand, origin string) []email.Sample {
	s := sender{origin: origin}
	item := func(number int64, title, state, field string) notification.Notice {
		return notification.Notice{ProjectKey: "WEB", Number: number, Title: title, State: state, Priority: "high", Assignee: "Sam Rivera", DueDate: "2026-12-29", Field: field, ActorName: "Dana Ortiz"}
	}
	one := func(n notification.Notice) email.Letter {
		return s.letter(notification.Batch{Notices: []notification.Notice{n}}, brand)
	}
	mention := item(52, "Release 2.4", "Review", "comment")
	mention.Mentioned, mention.Comment = true, "@Sam can you confirm the notes are published before the call?"
	comment := item(52, "Release 2.4", "Review", "comment")
	comment.Comment = "The build passed on the second run. I will publish the notes after lunch."
	state := item(52, "Release 2.4", "Done", "state")
	state.ChangedState = "Done"
	priority := item(52, "Release 2.4", "Review", "priority")
	priority.NextPriority = "urgent"
	several := []notification.Notice{mention, comment, priority, item(61, "Fix the sign-in spinner", "Todo", "assignee"), item(40, "Renew the certificate", "In progress", "unblocked"),
		item(61, "Fix the sign-in spinner", "Todo", "due date"), state}
	now := time.Date(2026, 12, 27, 13, 0, 0, 0, time.UTC)
	about := &notification.NoteItem{Key: "WEB-52", Title: "Release 2.4", State: "Review", Path: "/projects/WEB?item=WEB-52"}
	return []email.Sample{
		{Name: "Mention", When: "One change: someone mentioned the person.", Letter: one(mention)},
		{Name: "Comment", When: "One change: a comment.", Letter: one(comment)},
		{Name: "Assignment", When: "One change: the item was assigned to the person.", Letter: one(item(61, "Fix the sign-in spinner", "Todo", "assignee"))},
		{Name: "State changed", When: "One change: the state, and likewise the priority or the due date.", Letter: one(state)},
		{Name: "Due soon", When: "One change: the reminder of a due date.", Letter: one(item(52, "Release 2.4", "Review", "due soon"))},
		{Name: "Overdue", When: "One change: the reminder of a date that passed.", Letter: one(item(40, "Renew the certificate", "In progress", "overdue"))},
		{Name: "Several updates", When: "A rule gathered more than one change in its minutes.", Letter: s.letter(notification.Batch{Notices: several, Bundled: true}, brand)},
		{Name: "Digest", When: "A rule set to every day, week or month.", Letter: s.letter(notification.Batch{Notices: several, Bundled: true, Digest: notification.EveryWeek}, brand)},
		{Name: "Reminder", When: "A reminder the person wrote, with the item it is about.", Letter: s.noteLetter(notification.Note{Title: "Check the release", Path: "/reminders",
			Markdown: "Confirm that **the build passed** and the notes are published before the call.", SetAt: now.Add(-9 * time.Minute), Repeat: "one-time", Item: about}, now)},
		{Name: "Pilot reminder", When: "A reminder that Pilot answers at the set time.", Letter: s.noteLetter(notification.Note{Title: "What is due this week", Path: "/pilot/chats/sample",
			Markdown: "Two items are due before Friday:\n\n- **WEB-52 Release 2.4**, in Review, due 29 Dec\n- **WEB-40 Renew the certificate**, already overdue\n\nNothing else assigned to you has a date this week.",
			SetAt:    now.AddDate(0, 0, -20), Repeat: "every weekday"}, now)},
	}
}
