package assistant

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"kam/internal/core/inbox"
)

// inboxShown is how many entries one answer shows when the model does not say.
const inboxShown = 20

var listInbox = Tool{Name: "list_inbox", Description: "List the person's own inbox, newest first: mentions, assignments, comments and changes on work they follow, and the runs of their own reminders, with whether each is read. It never marks anything read. Answers come in pages; an answer that has more ends with the before and reminders_before values for the next page.",
	Properties: map[string]any{
		"unread":           flag("Only entries not read yet"),
		"limit":            map[string]any{"type": "integer", "description": fmt.Sprintf("How many entries to show, 1 to %d. Defaults to %d", inbox.PageSize, inboxShown)},
		"before":           map[string]any{"type": "integer", "description": "For the next page: the before value the previous answer ended with"},
		"reminders_before": map[string]any{"type": "integer", "description": "For the next page: the reminders_before value the previous answer ended with"},
	}, run: readInbox}

// inboxCursor is where the next page of each list starts; 0 is its top.
type inboxCursor struct{ entries, runs int64 }

func readInbox(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		Unread          bool  `json:"unread"`
		Limit           int   `json:"limit"`
		Before          int64 `json:"before"`
		RemindersBefore int64 `json:"reminders_before"`
	}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if who.Shared {
		return "", inputError("The inbox is the person's own, and others read this answer. Ask them to look in their inbox.")
	}
	if input.Limit == 0 {
		input.Limit = inboxShown
	}
	if input.Limit < 1 || input.Limit > inbox.PageSize {
		return "", inputError(fmt.Sprintf("limit is 1 to %d.", inbox.PageSize))
	}
	params := inbox.ListParams{Actor: who.Person, Unread: input.Unread}
	if input.Before > 0 {
		params.Before = &input.Before
	}
	rows, err := inbox.ListInbox(ctx, t.DB, params)
	if err != nil {
		return "", err
	}
	runParams := inbox.ReminderParams{Actor: who.Person, Unread: input.Unread}
	if input.RemindersBefore > 0 {
		runParams.Before = &input.RemindersBefore
	}
	runs, err := inbox.ListReminders(ctx, t.DB, runParams)
	if err != nil {
		return "", err
	}
	now, err := t.today(ctx, who)
	if err != nil {
		return "", err
	}
	return inboxPage(rows, runs, who, input.Limit, inboxCursor{input.Before, input.RemindersBefore}, now.Location()), nil
}

// inboxPage shows up to limit entries of the projects this chat may use and of the person's reminder runs, the newest
// of either first. Each list pages by its own ids, so the next page starts below the last entry looked at in each,
// whether it was shown or left out; a list not looked at keeps the cursor it came with.
func inboxPage(rows []inbox.Entry, runs []inbox.ReminderEntry, who Caller, limit int, next inboxCursor, zone *time.Location) string {
	rows = slices.Clone(rows)
	slices.SortFunc(rows, func(a, b inbox.Entry) int { return cmp.Compare(b.ActivityID, a.ActivityID) })
	var out strings.Builder
	shown, i, j, left := 0, 0, 0, 0
	for shown < limit && (i < len(rows) || j < len(runs)) {
		if j < len(runs) && (i == len(rows) || runs[j].ShownAt.Time.After(rows[i].At.Time)) {
			out.WriteString(runLine(runs[j], zone))
			next.runs = runs[j].ID
			j++
			shown++
			continue
		}
		row := rows[i]
		next.entries = row.ActivityID
		i++
		if !who.allows(row.ProjectKey) {
			left++
			continue
		}
		who.saw(row.ProjectKey)
		out.WriteString(inboxLine(row, zone))
		shown++
	}
	if shown == 0 {
		out.WriteString("Nothing here.\n")
	}
	if left > 0 {
		fmt.Fprintf(&out, "%d entries of projects this chat does not use were left out.\n", left)
	}
	if i < len(rows) || j < len(runs) || len(rows) == inbox.PageSize || len(runs) == inbox.PageSize {
		out.WriteString("More: call again with " + cursorText(next) + ".\n")
	}
	return out.String()
}

func cursorText(next inboxCursor) string {
	var parts []string
	if next.entries > 0 {
		parts = append(parts, fmt.Sprintf("before=%d", next.entries))
	}
	if next.runs > 0 {
		parts = append(parts, fmt.Sprintf("reminders_before=%d", next.runs))
	}
	return strings.Join(parts, " and ")
}

// runLine is a run of one of the person's reminders: what it sent, or why it did not.
func runLine(run inbox.ReminderEntry, zone *time.Location) string {
	state := "read"
	if !run.Seen {
		state = "unread"
	}
	what := run.Body
	if run.Status != "sent" && run.Reason != "" {
		what = run.Reason
	}
	return fmt.Sprintf("%s · %s · reminder %s · %s: %s\n", run.ShownAt.Time.In(zone).Format("2006-01-02 15:04"), state, line(run.Title), run.Status, line(what))
}

func inboxLine(row inbox.Entry, zone *time.Location) string {
	var b strings.Builder
	state := "read"
	if !row.Seen {
		state = "unread"
	}
	fmt.Fprintf(&b, "%s · %s · %s-%d %s · %s ", row.At.Time.In(zone).Format("2006-01-02 15:04"), state, row.ProjectKey, row.Number, line(row.Title), line(row.ActorName))
	switch {
	case row.Reaction != "":
		fmt.Fprintf(&b, "reacted %s to your comment", row.Reaction)
	case row.Field == "comment":
		kind := "commented"
		if row.Reply {
			kind = "replied"
		}
		fmt.Fprintf(&b, "%s: %s", kind, line(row.NewValue))
	case row.OldValue != "":
		fmt.Fprintf(&b, "changed %s from %s to %s", row.Field, line(row.OldValue), line(row.NewValue))
	default:
		fmt.Fprintf(&b, "set %s to %s", row.Field, line(row.NewValue))
	}
	if row.Mentioned {
		b.WriteString(" (mentions them)")
	}
	b.WriteString("\n")
	return b.String()
}
