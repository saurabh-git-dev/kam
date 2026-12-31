package engine

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"kam/internal/core/items"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	commentThreads = 10
	activityTools  = 50
	maxComment     = 2000
	itemComments   = 10
)

var before = map[string]any{"type": "integer", "description": "Read what came before this ID, from the last line of the previous call. Leave out for the newest"}

var listComments = Tool{Name: "list_comments", Description: "Read the comments of a work item, newest threads first, each thread with its replies. Long discussions come in pages. Use oldest_first for how a discussion started.",
	Properties: map[string]any{"key": text("Work item key, such as ATL-42"), "before": before, "oldest_first": flag("Read from the start of the discussion on, oldest threads first"),
		"after": map[string]any{"type": "integer", "description": "With oldest_first: read what came after this ID, from the last line of the previous call. Leave out for the start"}}, Required: []string{"key"}, run: readComments}

var getComment = Tool{Name: "get_comment", Description: "Read one comment of a work item in full, with the rest of its thread. Use it when another tool shortened a comment.",
	Properties: map[string]any{"key": text("Work item key, such as ATL-42"), "comment": map[string]any{"type": "integer", "description": "The comment ID, from list_comments or from where the comment was shortened"}},
	Required:   []string{"key", "comment"}, run: readComment}

var listActivities = Tool{Name: "list_activities", Description: "Read the history of a work item, newest first: who changed what and when, and who commented. Long histories come in pages.",
	Properties: map[string]any{"key": text("Work item key, such as ATL-42"), "before": before,
		"reactions": flag("Also list the emoji reactions to comments, and those taken back")}, Required: []string{"key"}, run: readActivities}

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
	var input struct {
		Key           string
		Before, After int64
		OldestFirst   bool `json:"oldest_first"`
	}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if input.OldestFirst && input.Before != 0 || !input.OldestFirst && input.After != 0 {
		return "", inputError("Use after with oldest_first, and before without it.")
	}
	project, item, err := historyItem(ctx, t, who, input.Key)
	if err != nil {
		return "", err
	}
	read, from, more := items.CommentPage, input.Before, "[Earlier threads: call again with before %d]\n"
	if input.OldestFirst {
		read, from, more = items.OldestComments, input.After, "[Later threads: call again with oldest_first and after %d]\n"
	}
	rows, next, err := read(ctx, t.DB, project, item, who.Person, from, commentThreads)
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "No comments.", nil
	}
	files, err := t.itemFiles(ctx, who, project, item)
	if err != nil {
		return "", err
	}
	on := commentFiles{who, project, files}
	var out strings.Builder
	for _, one := range rows {
		indent := ""
		if one.ReplyTo != nil {
			indent = "  "
		}
		fmt.Fprintf(&out, "%sComment %d, %s by %s: %s\n", indent, one.ID, one.At.Time.UTC().Format("2006-01-02 15:04"), line(one.Name), commentText(one.ID, one.NewValue))
		on.write(&out, indent, one.ID)
	}
	if next != 0 {
		fmt.Fprintf(&out, more, next)
	}
	return out.String(), nil
}

// commentFiles are the files attached to the comments of one item, written under the comment they are on.
type commentFiles struct {
	who       Caller
	project   string
	byComment map[int64][]items.ListAttachmentsRow
}

func (c commentFiles) write(out *strings.Builder, indent string, comment int64) {
	fileLines(out, c.who, c.project, indent+"  ", c.byComment[comment])
}

func commentText(id int64, body string) string {
	return cleanCut(body, maxComment, fmt.Sprintf("[Shortened: get_comment %d reads it all]", id))
}

// commentLine gives a comment with its ID and, for a reply, the ID of the comment that it answers.
func commentLine(one items.ItemHistoryRow) string {
	reply := ""
	if to := cmp.Or(one.Answers, one.ReplyTo); to != nil {
		reply = fmt.Sprintf(", reply to comment %d", *to)
	}
	return fmt.Sprintf("Comment %d%s, %s by %s: %s\n", one.ID, reply, one.At.Time.UTC().Format("2006-01-02 15:04"), line(one.Name), commentText(one.ID, one.NewValue))
}

// newestComments is what get_item says of an item's log. The other tools read the rest.
func newestComments(history []items.ItemHistoryRow, who Caller, project string, files map[int64][]items.ListAttachmentsRow) string {
	on := commentFiles{who, project, files}
	var comments []items.ItemHistoryRow
	for _, entry := range history {
		if items.LiveComment(entry) {
			comments = append(comments, entry)
		}
	}
	changes := len(history) - len(comments)
	var out strings.Builder
	switch total := len(comments); {
	case total == 0:
		out.WriteString("\nNo comments.\n")
	case total > itemComments:
		fmt.Fprintf(&out, "\nComments. Newest %d of %d, oldest first: list_comments reads the rest, and with oldest_first how it started\n", itemComments, total)
		comments = comments[total-itemComments:]
	case total > 0:
		out.WriteString("\nComments, oldest first:\n")
	}
	for _, one := range comments {
		out.WriteString(commentLine(one))
		on.write(&out, "", one.ID)
	}
	switch changes {
	case 0:
	case 1:
		out.WriteString("\n1 change: list_activities reads it\n")
	default:
		fmt.Fprintf(&out, "\n%d changes: list_activities reads them\n", changes)
	}
	return out.String()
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
	files, err := t.itemFiles(ctx, who, project, item)
	if err != nil {
		return "", err
	}
	on := commentFiles{who, project, files}
	if whole := threadText(rows, on, input.Comment, false); len(whole) <= maxResult {
		return whole, nil
	}
	return threadText(rows, on, input.Comment, true), nil
}

// threadText writes a thread. When it is too long as a whole, only the comment that was asked for is given in full.
func threadText(rows []items.ThreadCommentsRow, on commentFiles, asked int64, long bool) string {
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
			body = whole(one.Body)
		}
		fmt.Fprintf(&out, "%sComment %d, %s by %s: %s\n", indent, one.ID, one.CreatedAt.Time.UTC().Format("2006-01-02 15:04"), line(one.Author), body)
		if !one.DeletedAt.Valid {
			on.write(&out, indent, one.ID)
		}
	}
	return out.String()
}

func readActivities(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		Key       string
		Before    int64
		Reactions bool
	}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	project, item, err := historyItem(ctx, t, who, input.Key)
	if err != nil {
		return "", err
	}
	rows, next, err := items.ActivitiesPage(ctx, t.DB, project, item, who.Person, input.Before, activityTools, input.Reactions)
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
		case "comment edited":
			if one.CommentID != nil {
				fmt.Fprintf(&out, "edited comment %d\n", *one.CommentID)
			} else {
				fmt.Fprintf(&out, "edited a comment\n")
			}
		case "comment deleted":
			fmt.Fprintf(&out, "deleted comment %s\n", one.NewValue)
		case "comment restored":
			fmt.Fprintf(&out, "restored comment %s\n", one.NewValue)
		case "description":
			fmt.Fprintf(&out, "%s the description\n", one.TextChange)
		case "created":
			fmt.Fprintf(&out, "created it as %q\n", line(one.NewValue))
		case "reaction":
			reactionLine(&out, one)
		default:
			fmt.Fprintf(&out, "changed %s from %q to %q\n", one.Field, line(one.OldValue), line(one.NewValue))
		}
	}
	if next != 0 {
		fmt.Fprintf(&out, "[Earlier history: call again with before %d]\n", next)
	}
	return out.String(), nil
}

// reactionLine writes a reaction to a comment, or one taken back, with the comment's ID.
func reactionLine(out *strings.Builder, one items.ItemHistoryRow) {
	var comment int64
	if one.CommentID != nil {
		comment = *one.CommentID
	}
	if one.NewValue != "" {
		fmt.Fprintf(out, "reacted %s to %s's comment %d\n", one.NewValue, line(one.CommentAuthor), comment)
		return
	}
	fmt.Fprintf(out, "removed reaction %s from %s's comment %d\n", one.OldValue, line(one.CommentAuthor), comment)
}
