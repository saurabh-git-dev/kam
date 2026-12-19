package slack

import (
	"context"
	"fmt"
	"strings"
	"time"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/icon"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// The blocks in this file are shared by Pilot's cards and dialogs so they look the same everywhere.

type slackItemSummary struct {
	Key, Title, State, StateGroup, StateIcon, Priority, Module, Cycle, Assignee, Due string
	Labels                                                                           []string // Each is the label's icon, a colon and the name.
	Archived                                                                         bool
}

func slackContextSummary(key string, number int64, item chat.Item) slackItemSummary {
	return slackItemSummary{Key: fmt.Sprintf("%s-%d", key, number), Title: item.Title, State: item.State, StateGroup: item.StateGroup, StateIcon: item.StateIcon,
		Priority: item.Priority, Labels: item.Labels, Module: item.Module, Cycle: item.Cycle, Assignee: item.Assignee, Due: item.DueDate, Archived: item.Archived}
}

// blocks shows the key and title, then the fields that are set, then the assignee.
func (item slackItemSummary) blocks() []support.H {
	blocks := []support.H{kit.Heading(item.Key, item.Title)}
	if fields := item.fields(); fields != "" {
		blocks = append(blocks, slackFieldsLine(fields))
	}
	if item.Assignee != "" {
		blocks = append(blocks, slackTextSection("*Assignee*  "+slackEscape(support.Cut(item.Assignee, 110))))
	}
	return blocks
}

func slackTextSection(text string) support.H {
	return support.H{"type": "section", "text": support.H{"type": "mrkdwn", "text": text, "verbatim": true}}
}

// slackFieldsLine is a context block: Slack draws emojis in a section larger than its text, and in a context block
// the same size (ATL-240).
func slackFieldsLine(fields string) support.H {
	return support.H{"type": "context", "elements": []support.H{{"type": "mrkdwn", "text": fields, "verbatim": true}}}
}

// fields is plain text with emojis. Slack's phone apps leave out a row that only has colored tags.
func (item slackItemSummary) fields() string {
	due := ""
	if item.Due != "" {
		due = "Due " + Day(item.Due)
		// A day late everywhere, so nobody is told too early.
		if item.Due < time.Now().UTC().Add(-12*time.Hour).Format(time.DateOnly) && item.StateGroup != "completed" && item.StateGroup != "cancelled" {
			due = "⏰ " + due + " (overdue)"
		}
	}
	archived := ""
	if item.Archived {
		archived = "Archived"
	}
	var fields, labels []string
	for _, label := range item.Labels[:min(len(item.Labels), slackLabelLimit)] {
		iconName, name, _ := strings.Cut(label, ":")
		labels = append(labels, icon.Prefixed(iconName, slackEscape(support.Cut(name, 75))))
	}
	if more := len(item.Labels) - slackLabelLimit; more > 0 {
		labels = append(labels, fmt.Sprintf("+%d more", more))
	}
	for _, field := range []struct{ prefix, value string }{
		{icon.Emoji(item.StateIcon) + " ", item.State}, {slackPriorityEmojis[item.Priority] + " ", slackPriorityLabels[item.Priority]},
	} {
		if field.value != "" {
			fields = append(fields, strings.TrimSpace(field.prefix+slackEscape(support.Cut(field.value, 75))))
		}
	}
	fields = append(fields, labels...)
	for _, field := range []struct{ prefix, value string }{{"Module: ", item.Module}, {"Cycle: ", item.Cycle}, {"", due}, {"", archived}} {
		if field.value != "" {
			fields = append(fields, field.prefix+slackEscape(support.Cut(field.value, 75)))
		}
	}
	return strings.Join(fields, "  ·  ")
}

const slackLabelLimit = 8

var slackPriorityEmojis = map[string]string{"urgent": "🔥", "high": "🔺", "medium": "🔸", "low": "🔹"}

// Slack's gray tag blends into its dark theme, so every known field has its own color.
const (
	slackModuleColor = "purple"
	slackCycleColor  = "blue"
)

var slackStateColors = map[string]string{"backlog": "brown", "unstarted": "yellow", "started": "blue", "completed": "green", "cancelled": "red"}

var slackPriorityLabels = map[string]string{"low": "Low priority", "medium": "Medium priority", "high": "High priority", "urgent": "Urgent"}

var slackTypeLabels = map[string]string{"task": "Task", "bug": "Bug", "story": "Feature", "epic": "Feature", "improvement": "Improvement"}

// slackStateChip is a status as a coloured tag, with its icon's emoji in front.
func slackStateChip(state, group, iconName string) []support.H {
	if state == "" {
		return nil
	}
	return []support.H{kit.Tag(icon.Prefixed(iconName, state), slackStateColors[group])}
}

func (h Hub) slackOpenLink(key string, id [16]byte) support.H {
	text := "<" + h.slackWorkItemURL(key, id) + "|Open in " + product.Name + ">"
	return support.H{"type": "context", "elements": []support.H{{"type": "mrkdwn", "text": text, "verbatim": true}}}
}

// slackActivityBlocks shows who did what and when, with a comment quoted below it.
func slackActivityBlocks(heading, actor, activity string, at pgtype.Timestamptz, comment string, table *bool) []support.H {
	var elements []support.H
	if heading != "" {
		elements = append(elements, support.H{"type": "mrkdwn", "text": "*" + heading + "*"})
	}
	elements = append(elements, support.H{"type": "mrkdwn", "verbatim": true, "text": slackBoldActor(actor, activity)})
	if at.Valid {
		elements = append(elements, support.H{"type": "mrkdwn", "text": slackDate(at.Time)})
	}
	return append([]support.H{{"type": "context", "elements": elements}}, kit.CommentBlocks(comment, 320, table)...)
}

func slackBoldActor(actor, activity string) string {
	name := support.Cut(strings.TrimSpace(actor), 100)
	rest, found := strings.CutPrefix(activity, name+" ")
	if name == "" || !found {
		return slackEscape(activity)
	}
	return "*" + slackEscape(name) + "* " + slackEscape(rest)
}

func slackDate(at time.Time) string {
	return fmt.Sprintf("<!date^%d^{date_short_pretty} at {time}|%s>", at.Unix(), at.UTC().Format("2 Jan 2006, 15:04 UTC"))
}

// Day shows a stored day such as 2026-12-31 the way people write it.
func Day(day string) string {
	date, err := time.Parse(time.DateOnly, day)
	switch {
	case day == "":
		return "None"
	case err != nil:
		return day
	case date.Year() != time.Now().Year():
		return date.Format("Mon 2 Jan 2006")
	}
	return date.Format("Mon 2 Jan")
}

func slackDateInput(placeholder string) support.H {
	return support.H{"type": "input", "block_id": "due", "label": kit.Plain("Due date"), "optional": true,
		"element": support.H{"type": "datepicker", "action_id": "due", "placeholder": kit.Plain(placeholder)}}
}

// SavedView confirms a saved form with the item as it is now.
func (h Hub) SavedView(ctx context.Context, actor uuid.UUID, key string, number int64, id [16]byte, title, message string) support.H {
	blocks := []support.H{{"type": "section", "text": kit.Plain(message)}}
	item, err := h.core.Item(ctx, nil, actor, key, number)
	if err == nil {
		// The change is already committed, so a failed read only drops the summary.
		blocks = append(append(blocks, support.H{"type": "divider"}), slackContextSummary(key, number, item).blocks()...)
	}
	blocks = append(blocks, h.slackOpenLink(key, id))
	return support.H{"type": "modal", "title": kit.Plain(title), "close": kit.Plain("Close"), "blocks": blocks}
}
