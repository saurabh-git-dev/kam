// Package say words a notice in one short line for core's channels, never with the text of a comment.
package say

import (
	"fmt"
	"strings"

	"kam/internal/contracts/notify"
)

// Key is an item's key, such as KAM-12.
func Key(n notify.Notice) string { return fmt.Sprintf("%s-%d", n.ProjectKey, n.Number) }

// What says what happened to the item, such as "Dana commented on KAM-12".
func What(n notify.Notice) string {
	who, key := name(n.ActorName), Key(n)
	if n.Mentioned {
		return who + " mentioned you on " + key
	}
	switch n.Field {
	case "comment":
		return who + " commented on " + key
	case "reaction":
		return who + " reacted " + n.Reaction + " to your comment on " + key
	case "state":
		return key + " was marked " + n.ChangedState
	case "assignee", "also assigned":
		return who + " assigned " + key + " to you"
	case "created":
		return who + " created " + key + " and assigned it to you"
	case "assignees":
		return who + " changed the assignees of " + key
	case "due soon":
		return key + " is due " + n.DueDate
	case "overdue":
		return key + " was due " + n.DueDate + " and is not done yet"
	case "unblocked":
		return key + " is no longer blocked"
	case "merge":
		return key + " was merged, but other work still blocks it"
	case "priority":
		if n.NextPriority != "" {
			return who + " changed the priority of " + key + " to " + n.NextPriority
		}
	case "due date":
		return who + " changed the due date of " + key
	case "archive":
		return who + " archived or restored " + key
	}
	return who + " changed the " + strings.ReplaceAll(n.Field, "_", " ") + " of " + key
}

// Line is what happened with the item's title, cut to a line.
func Line(n notify.Notice) string { return Cut(What(n)+" · "+n.Title, 160) }

func name(actor string) string {
	if actor == "" {
		return "Someone"
	}
	return Cut(actor, 60)
}

// Cut keeps text on one line, up to limit letters.
func Cut(text string, limit int) string {
	r := []rune(strings.Join(strings.Fields(text), " "))
	if len(r) > limit {
		return string(r[:limit-1]) + "…"
	}
	return string(r)
}
