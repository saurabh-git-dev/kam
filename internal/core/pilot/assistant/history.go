package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"kam/internal/core/items"

	"github.com/google/uuid"
)

// How many threads list_comments reads at a time, and how many entries list_activities.
const (
	commentThreads = 20
	activityTools  = 50
)

var before = map[string]any{"type": "integer", "description": "Read what came before this ID, from the last line of the previous call. Leave out for the newest"}

var listComments = Tool{Name: "list_comments", Description: "Read the comments of a work item, newest threads first, each thread with its replies. Long discussions come in pages.",
	Properties: map[string]any{"key": text("Work item key, such as ATL-42"), "before": before}, Required: []string{"key"}, run: readComments}

var listActivities = Tool{Name: "list_activities", Description: "Read the history of a work item, newest first: who changed what and when, and who commented. Long histories come in pages.",
	Properties: map[string]any{"key": text("Work item key, such as ATL-42"), "before": before}, Required: []string{"key"}, run: readActivities}

type pageInput struct {
	Key    string
	Before int64
}

// historyItem finds the item of a key that this chat may read in full, as get_item does.
func historyItem(ctx context.Context, t Tools, who Caller, key string) (string, uuid.UUID, error) {
	project, item, err := commentItem(ctx, t, who, key)
	if err == nil && slices.Contains(who.Hidden, project) {
		return "", uuid.Nil, onlyNamed(project)
	}
	if err == nil {
		who.saw(project)
	}
	return project, item, err
}

func readComments(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input pageInput
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	project, item, err := historyItem(ctx, t, who, input.Key)
	if err != nil {
		return "", err
	}
	rows, next, err := items.CommentPage(ctx, t.DB, project, item, who.Person, input.Before, commentThreads)
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "No comments.", nil
	}
	var out strings.Builder
	for _, one := range rows {
		indent := ""
		if one.ReplyTo != nil {
			indent = "  "
		}
		fmt.Fprintf(&out, "%sComment %d, %s by %s: %s\n", indent, one.ID, one.At.Time.UTC().Format("2006-01-02 15:04"), line(one.Name), clean(one.NewValue, 2000))
	}
	if next != 0 {
		fmt.Fprintf(&out, "[Earlier threads: call again with before %d]\n", next)
	}
	return out.String(), nil
}

func readActivities(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input pageInput
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	project, item, err := historyItem(ctx, t, who, input.Key)
	if err != nil {
		return "", err
	}
	rows, next, err := items.ActivitiesPage(ctx, t.DB, project, item, who.Person, input.Before, activityTools)
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "No history.", nil
	}
	var out strings.Builder
	for _, one := range rows {
		fmt.Fprintf(&out, "%d %s %s ", one.ID, one.At.Time.UTC().Format("2006-01-02 15:04"), line(one.Name))
		switch one.Field {
		case "comment":
			fmt.Fprintf(&out, "wrote comment %d\n", one.ID)
		case "comment deleted":
			fmt.Fprintf(&out, "deleted comment %s\n", one.NewValue)
		case "description":
			fmt.Fprintf(&out, "%s the description\n", one.TextChange)
		case "created":
			fmt.Fprintf(&out, "created it as %q\n", line(one.NewValue))
		default:
			fmt.Fprintf(&out, "changed %s from %q to %q\n", one.Field, line(one.OldValue), line(one.NewValue))
		}
	}
	if next != 0 {
		fmt.Fprintf(&out, "[Earlier history: call again with before %d]\n", next)
	}
	return out.String(), nil
}
