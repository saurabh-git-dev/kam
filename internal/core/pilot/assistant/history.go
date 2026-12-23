package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"kam/internal/core/items"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	commentThreads = 20
	activityTools  = 50
	maxComment     = 2000
)

var before = map[string]any{"type": "integer", "description": "Read what came before this ID, from the last line of the previous call. Leave out for the newest"}

var listComments = Tool{Name: "list_comments", Description: "Read the comments of a work item, newest threads first, each thread with its replies. Long discussions come in pages.",
	Properties: map[string]any{"key": text("Work item key, such as ATL-42"), "before": before}, Required: []string{"key"}, run: readComments}

var getComment = Tool{Name: "get_comment", Description: "Read one comment of a work item in full, with the rest of its thread. Use it when another tool shortened a comment.",
	Properties: map[string]any{"key": text("Work item key, such as ATL-42"), "comment": map[string]any{"type": "integer", "description": "The comment ID, from list_comments or from where the comment was shortened"}},
	Required:   []string{"key", "comment"}, run: readComment}

var listActivities = Tool{Name: "list_activities", Description: "Read the history of a work item, newest first: who changed what and when, and who commented. Long histories come in pages.",
	Properties: map[string]any{"key": text("Work item key, such as ATL-42"), "before": before}, Required: []string{"key"}, run: readActivities}

type pageInput struct {
	Key    string
	Before int64
}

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
		fmt.Fprintf(&out, "%sComment %d, %s by %s: %s\n", indent, one.ID, one.At.Time.UTC().Format("2006-01-02 15:04"), line(one.Name), commentText(one.ID, one.NewValue))
	}
	if next != 0 {
		fmt.Fprintf(&out, "[Earlier threads: call again with before %d]\n", next)
	}
	return out.String(), nil
}

func commentText(id int64, body string) string {
	return cleanCut(body, maxComment, fmt.Sprintf("[Shortened: get_comment %d reads it all]", id))
}

func readComment(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		Key     string
		Comment int64
	}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	project, item, err := historyItem(ctx, t, who, input.Key)
	if err != nil {
		return "", err
	}
	rows, err := items.CommentThread(ctx, t.DB, project, item, who.Person, input.Comment)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", inputError("There is no comment with that ID on this work item. list_comments gives the IDs.")
	}
	if err != nil {
		return "", err
	}
	if whole := threadText(rows, input.Comment, false); len(whole) <= maxResult {
		return whole, nil
	}
	return threadText(rows, input.Comment, true), nil
}

// threadText writes a thread. When it is too long as a whole, only the comment that was asked for is given in full.
func threadText(rows []items.ThreadCommentsRow, asked int64, long bool) string {
	var out strings.Builder
	for _, one := range rows {
		indent := ""
		if one.ReplyTo != nil {
			indent = "  "
		}
		body := "[This comment was deleted]"
		switch {
		case one.DeletedAt.Valid:
		case long && one.ID != asked:
			body = commentText(one.ID, one.Body)
		default:
			body = clean(one.Body, utf8.RuneCountInString(one.Body)+1000)
		}
		fmt.Fprintf(&out, "%sComment %d, %s by %s: %s\n", indent, one.ID, one.CreatedAt.Time.UTC().Format("2006-01-02 15:04"), line(one.Author), body)
	}
	return out.String()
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
