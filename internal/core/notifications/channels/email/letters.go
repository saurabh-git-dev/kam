package email

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"kam/internal/contracts/points/notification"
	"kam/internal/core/notifications/channels/say"
	"kam/internal/platform/email"
)

const (
	// shown is how many updates an email lists; the inbox has the rest.
	shown = 5
	// shownInDigest is the same for a digest, which covers more time.
	shownInDigest = 12
	// excerpt is how much of a comment an email quotes.
	excerpt = 280
)

// letter is the email of a batch: one change with its item, or several under their items.
func (s sender) letter(batch notification.Batch, brand string) email.Letter {
	rules := []email.Link{{Label: "Change what you are emailed about", URL: s.origin + "/settings/notifications"}}
	if len(batch.Notices) == 1 {
		n := batch.Notices[0]
		kind, tone := kindOf(n)
		letter := email.Letter{Subject: say.Cut(say.Line(n), 120), Kind: kind, Tone: tone, Title: say.What(n), Parts: []email.Part{{Item: s.item(n)}},
			Button: email.Link{Label: "Open " + say.Key(n), URL: s.itemURL(n)}, Why: "You get this by your notification rules for email.", Links: rules}
		if n.ActorName != "" && n.Field != "due soon" && n.Field != "overdue" {
			letter.Meta = "by " + say.Cut(n.ActorName, 60)
		}
		if quote := say.Cut(n.Comment, excerpt); quote != "" && (n.Mentioned || n.Field == "comment") {
			letter.Parts = append(letter.Parts, email.Part{Quote: quote})
		}
		return letter
	}
	count, items := len(batch.Notices), groups(batch.Notices)
	letter := email.Letter{Subject: fmt.Sprintf("%d updates in %s", count, brand), Kind: fmt.Sprintf("%d updates", count), Tone: email.Info, Title: fmt.Sprintf("%d updates on %s", count, plural(len(items), "item")),
		Button: email.Link{Label: "Open your inbox", URL: s.origin + "/inbox"}, Why: "You get this by your notification rules for email, which gather updates before they send.", Links: rules}
	limit := shown
	if period, ok := digests[batch.Digest]; ok {
		limit = shownInDigest
		letter.Kind, letter.Title = period.kind, "Your "+period.span+" in "+brand
		letter.Why = "You get this " + period.every + " by your notification rules for email."
		letter.Subject = fmt.Sprintf("%s: %s on %s", letter.Title, plural(count, "update"), plural(len(items), "item"))
		letter.Parts = append(letter.Parts, email.Part{Numbers: []email.Number{{Value: fmt.Sprint(count), Label: "updates"}, {Value: fmt.Sprint(len(items)), Label: "items"}, {Value: fmt.Sprint(mentions(batch.Notices)), Label: "mentions"}}})
	}
	left := limit
	for _, group := range items {
		if left == 0 {
			break
		}
		first := group[0]
		part := email.Group{Title: say.Key(first) + " · " + say.Cut(first.Title, 80), Sub: first.State, URL: s.itemURL(first)}
		for _, n := range group[:min(left, len(group))] {
			part.Lines = append(part.Lines, email.Line{Text: say.Cut(say.Did(n), 120)})
		}
		left -= len(part.Lines)
		letter.Parts = append(letter.Parts, email.Part{Group: &part})
	}
	if more := count - limit; more > 0 {
		letter.Parts = append(letter.Parts, email.Part{Small: plural(more, "more update") + " in your inbox."})
	}
	return letter
}

var digests = map[string]struct{ kind, span, every string }{
	notification.EveryDay:   {"Daily digest", "day", "every day"},
	notification.EveryWeek:  {"Weekly digest", "week", "every week"},
	notification.EveryMonth: {"Monthly digest", "month", "every month"},
}

// kindOf is the word an email leads with for a change, and its tone.
func kindOf(n notification.Notice) (string, email.Tone) {
	if n.Mentioned {
		return "Mention", email.Info
	}
	switch n.Field {
	case "comment":
		return "Comment", email.Info
	case "reaction":
		return "Reaction", email.Info
	case "state":
		return "State changed", email.Info
	case "assignee", "also assigned", "created":
		return "Assigned to you", email.Info
	case "due soon":
		return "Due soon", email.Warn
	case "overdue":
		return "Overdue", email.Bad
	case "unblocked":
		return "Unblocked", email.Good
	case "priority":
		return "Priority changed", email.Info
	case "due date":
		return "Due date changed", email.Info
	}
	return "Update", email.Info
}

// item is the work item of a change as it is now.
func (s sender) item(n notification.Notice) *email.Item {
	item := email.Item{Above: say.Key(n), Title: n.Title, URL: s.itemURL(n)}
	if n.State != "" {
		item.Facts = append(item.Facts, n.State)
	}
	if n.Priority != "" && n.Priority != "none" {
		item.Facts = append(item.Facts, strings.ToUpper(n.Priority[:1])+n.Priority[1:]+" priority")
	}
	if n.Assignee != "" {
		item.Facts = append(item.Facts, say.Cut(n.Assignee, 40))
	}
	if n.DueDate != "" {
		item.Facts = append(item.Facts, "Due "+day(n.DueDate))
	}
	return &item
}

func (s sender) itemURL(n notification.Notice) string {
	return s.origin + "/projects/" + url.PathEscape(n.ProjectKey) + "?item=" + url.QueryEscape(say.Key(n))
}

// groups are the changes by item, in the order each item first came up.
func groups(notices []notification.Notice) [][]notification.Notice {
	var out [][]notification.Notice
	at := map[string]int{}
	for _, n := range notices {
		key := say.Key(n)
		i, ok := at[key]
		if !ok {
			i, at[key] = len(out), len(out)
			out = append(out, nil)
		}
		out[i] = append(out[i], n)
	}
	return out
}

func mentions(notices []notification.Notice) int {
	count := 0
	for _, n := range notices {
		if n.Mentioned {
			count++
		}
	}
	return count
}

func plural(count int, word string) string {
	if count == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", count, word)
}

// day is a date as people read it, such as 29 Dec.
func day(date string) string {
	parsed, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return date
	}
	if parsed.Year() != time.Now().Year() {
		return parsed.Format("2 Jan 2006")
	}
	return parsed.Format("2 Jan")
}

// noteLetter is the email of a reminder. It says that it is one, when it was set and how often it runs, and shows
// the item it is about as it is now.
func (s sender) noteLetter(note notification.Note, now time.Time) email.Letter {
	pilot := strings.HasPrefix(note.Path, "/pilot")
	letter := email.Letter{Subject: "Reminder: " + say.Cut(note.Title, 110), Kind: "Reminder", Tone: email.Warn, Title: say.Cut(note.Title, 150), Button: email.Link{Label: "Open reminders", URL: s.origin + note.Path},
		Why: "You get this because you set this reminder.", Links: []email.Link{{Label: "Pause or change your reminders", URL: s.origin + "/reminders"}}}
	if pilot {
		letter.Kind, letter.Tone, letter.Button.Label = "Pilot reminder", email.Special, "Open the chat"
		letter.Why = "You get this because you asked Pilot for it in a reminder."
		letter.Subject = "Pilot: " + say.Cut(note.Title, 110)
	}
	var about []string
	if !note.SetAt.IsZero() {
		about = append(about, "set "+when(note.SetAt, now))
	}
	if note.Repeat != "" {
		about = append(about, note.Repeat)
	}
	letter.Meta = strings.Join(about, " · ")
	if strings.TrimSpace(note.Markdown) != "" {
		letter.Parts = append(letter.Parts, email.Part{Text: note.Markdown})
	}
	if note.Item != nil {
		item := email.Item{Above: note.Item.Key, Title: note.Item.Title, URL: s.origin + note.Item.Path}
		if note.Item.State != "" {
			item.Facts = []string{note.Item.State}
		}
		letter.Parts = append(letter.Parts, email.Part{Item: &item})
	}
	return letter
}

// when is a time in its own zone as people say it, such as "today at 12:51" or "26 Dec at 12:51".
func when(at, now time.Time) string {
	now = now.In(at.Location())
	clock := at.Format("15:04")
	switch {
	case at.Year() == now.Year() && at.YearDay() == now.YearDay():
		return "today at " + clock
	case at.Year() == now.Year():
		return at.Format("2 Jan") + " at " + clock
	}
	return at.Format("2 Jan 2006") + " at " + clock
}
