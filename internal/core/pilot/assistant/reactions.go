package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"kam/internal/core/items"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Reactions to comments, for agents that people connect. Pilot has neither tool.

var listReactions = Tool{Name: "list_comment_reactions", Description: "List the comments of a work item with their IDs and the emoji reactions to each, with who reacted.",
	Properties: map[string]any{"key": text("Work item key, such as ATL-42")}, Required: []string{"key"}, run: commentReactions}

var reactToComment = Change{Right: "comments.write", Tool: Tool{Name: "react_to_comment",
	Description: "Add an emoji reaction to a comment of a work item, or remove your own. It is saved at once, in the name of the connected person, and the comment's author is told. list_comment_reactions gives the comment IDs.",
	Properties: map[string]any{"key": text("Work item key, such as ATL-42"), "comment": map[string]any{"type": "integer", "description": "The comment ID from list_comment_reactions"},
		"emoji": text("One emoji, such as 👍"), "remove": flag("Remove the person's own reaction with this emoji instead")},
	Required: []string{"key", "comment", "emoji"}, run: reactTo}}

// commentItem finds the item of a key that the agent may read.
func commentItem(ctx context.Context, t Tools, who Caller, key string) (string, uuid.UUID, error) {
	project, digits, ok := strings.Cut(strings.ToUpper(strings.TrimSpace(key)), "-")
	var number int64
	if _, err := fmt.Sscanf(digits, "%d", &number); err != nil || !ok || number < 1 {
		return "", uuid.Nil, inputError("Use a work item key such as ATL-42.")
	}
	if !who.allows(project) {
		return "", uuid.Nil, ErrNotFound
	}
	item, err := t.Queries.AIItem(ctx, queries.AIItemParams{Key: project, Actor: who.Person, Number: &number})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", uuid.Nil, ErrNotFound
	}
	return project, item.ID, err
}

func commentReactions(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Key string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	project, item, err := commentItem(ctx, t, who, input.Key)
	if err != nil {
		return "", err
	}
	history, err := items.ItemHistory(ctx, t.DB, items.ItemHistoryParams{Key: project, ItemID: item, Actor: who.Person})
	if err != nil {
		return "", err
	}
	reactions, err := items.CommentReactions(ctx, t.DB, who.Person, project, item, 0)
	if err != nil {
		return "", err
	}
	who.saw(project)
	type group struct{ emoji, names string }
	byComment := map[int64][]group{}
	for _, r := range reactions {
		groups := byComment[r.CommentID]
		i := len(groups) - 1
		for i >= 0 && groups[i].emoji != r.Emoji {
			i--
		}
		if i < 0 {
			byComment[r.CommentID] = append(groups, group{r.Emoji, line(r.Name)})
		} else {
			groups[i].names += ", " + line(r.Name)
		}
	}
	var out strings.Builder
	for _, entry := range history {
		if entry.Field != "comment" {
			continue
		}
		fmt.Fprintf(&out, "Comment %d, %s by %s: %s\n", entry.ID, entry.At.Time.UTC().Format("2006-01-02 15:04"), line(entry.Name), clean(entry.NewValue, 200))
		for _, g := range byComment[entry.ID] {
			fmt.Fprintf(&out, "  %s %s\n", g.emoji, g.names)
		}
	}
	if out.Len() == 0 {
		return "This work item has no comments.", nil
	}
	return out.String(), nil
}

func reactTo(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		Key     string
		Comment int64
		Emoji   string
		Remove  bool
	}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	input.Emoji = strings.TrimSpace(input.Emoji)
	if !items.ValidEmoji(input.Emoji) {
		return "", inputError("Give one emoji, such as 👍.")
	}
	if who.React == nil {
		return "", inputError("This connection may not react.")
	}
	project, item, err := commentItem(ctx, t, who, input.Key)
	if err != nil {
		return "", err
	}
	err = who.React(ctx, items.Reaction{Actor: who.Person, Key: project, Item: item, Comment: input.Comment, Emoji: input.Emoji, Added: !input.Remove})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", inputError("There is no comment with that ID on this work item.")
	}
	if err != nil {
		return "", err
	}
	if input.Remove {
		return "Removed.", nil
	}
	return "Saved.", nil
}
