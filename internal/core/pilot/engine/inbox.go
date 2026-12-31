package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"kam/internal/core/inbox"
)

// inboxShown is how many entries one answer shows when the model does not say.
const inboxShown = 20

var listInbox = Tool{Name: "list_inbox", Description: "List the person's own inbox, newest first: mentions, assignments, comments and changes on work they follow, and the runs of their own reminders, with whether each is read. It never marks anything read. Answers come in pages; an answer that has more ends with the cursor for the next page.",
	Properties: map[string]any{
		"unread": flag("Only entries not read yet"),
		"limit":  map[string]any{"type": "integer", "description": fmt.Sprintf("How many entries to look at, 1 to %d. Defaults to %d", inbox.PageSize, inboxShown)},
		"cursor": text("For the next page: the cursor the previous answer ended with"),
	}, run: readInbox}

func readInbox(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		Unread bool   `json:"unread"`
		Limit  int    `json:"limit"`
		Cursor string `json:"cursor"`
	}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if who.Shared {
		return "", inputError("The inbox is the person's own, and others read this answer. Ask them to look in their inbox.")
	}
	if t.Inbox == nil {
		return "", inputError("The inbox can't be read here.")
	}
	if input.Limit == 0 {
		input.Limit = inboxShown
	}
	if input.Limit < 1 || input.Limit > inbox.PageSize {
		return "", inputError(fmt.Sprintf("limit is 1 to %d.", inbox.PageSize))
	}
	kinds := who.InboxKinds
	if kinds == nil {
		kinds = t.Inbox.Kinds(false, nil)
	}
	entries, next, err := t.Inbox.List(ctx, who.Person, inbox.Page{Kinds: kinds, Cursor: strings.TrimSpace(input.Cursor), Unread: input.Unread, Limit: input.Limit})
	if errors.Is(err, inbox.ErrBadCursor) {
		return "", inputError("That cursor is not one an earlier answer gave. Leave it out to start from the newest.")
	}
	if err != nil {
		return "", err
	}
	now, err := t.today(ctx, who)
	if err != nil {
		return "", err
	}
	return inboxPage(entries, next, who, now.Location()), nil
}

// inboxPage shows the entries of the projects this chat may use, and of no project, one a line; it counts the others.
func inboxPage(entries []inbox.Entry, next string, who Caller, zone *time.Location) string {
	var out strings.Builder
	shown, left := 0, 0
	for _, one := range entries {
		if one.Project != "" && !who.allows(one.Project) {
			left++
			continue
		}
		if one.Project != "" {
			who.saw(one.Project)
		}
		out.WriteString(inboxLine(one, zone))
		shown++
	}
	if shown == 0 {
		out.WriteString("Nothing here.\n")
	}
	if left > 0 {
		fmt.Fprintf(&out, "%d entries of projects this chat does not use were left out.\n", left)
	}
	if next != "" {
		out.WriteString("More: call again with cursor=" + next + ".\n")
	}
	return out.String()
}

func inboxLine(one inbox.Entry, zone *time.Location) string {
	state := "read"
	if !one.Seen {
		state = "unread"
	}
	return fmt.Sprintf("%s · %s · %s: %s · %s\n", one.At.In(zone).Format("2006-01-02 15:04"), state, one.Kind, line(one.Title), line(one.Text))
}
