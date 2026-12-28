package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"kam/internal/core/pilot/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Pilot remembers only what the person asks it to remember, forgets or changes a memory only when they ask, and
// finds the rest of what it remembers with a search. A short list of the most recently used comes with each answer.

// MemoryLimit is how long one memory may be, in characters.
const MemoryLimit = 500

var memoryTools = []Tool{
	{Name: "search_memories", Description: "Search what you remember for this person by words. The most recently used memories are in the context already.",
		Properties: map[string]any{"query": text("Words to look for")}, Required: []string{"query"}, run: searchMemories},
	{Name: "save_memory", Description: "Remember something for this person, only when they ask you to remember it. Keep it short and complete in itself. Then say “Remembered:” and what.",
		Properties: map[string]any{"text": text("What to remember, up to 500 characters"), "item": text("Key of the work item it is about, such as ATL-42"),
			"project": text("Key of the project it is about, when it is not about one item")},
		Required: []string{"text"}, run: saveMemory},
	{Name: "replace_memory", Description: "Change what you remember, only when the person asks you to.",
		Properties: map[string]any{"id": text("The memory ID"), "text": text("What to remember instead, up to 500 characters")}, Required: []string{"id", "text"}, run: replaceMemory},
	{Name: "forget_memory", Description: "Forget something you remember, only when the person asks you to.",
		Properties: map[string]any{"id": text("The memory ID")}, Required: []string{"id"}, run: forgetMemory},
}

// MemoryLookups and MemoryChanges are for agents that people connect: the connected person's own memories.
var (
	MemoryLookups = []Tool{{Name: "list_memories", Description: "List what Pilot, the AI of this system, remembers for the connected person, most recently used first, or what matches words.",
		Properties: map[string]any{"query": text("Words to look for. Leave out for the most recently used")}, run: listMemories}}
	MemoryChanges = []Change{
		{Right: "memories.write", Tool: Tool{Name: "save_memory", Description: "Have Pilot remember something for the connected person, only when they ask for it. It is saved at once.",
			Properties: memoryTools[1].Properties, Required: []string{"text"}, run: saveMemory}},
		{Right: "memories.write", Overwrites: true, Tool: Tool{Name: "remove_memory", Description: "Have Pilot forget something it remembers for the connected person, only when they ask for it.",
			Properties: map[string]any{"id": text("The memory ID from list_memories")}, Required: []string{"id"}, run: forgetMemory}},
	}
)

func listMemories(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Query string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := memoryClosed(who); err != nil {
		return "", err
	}
	query := strings.TrimSpace(input.Query)
	if utf8.RuneCountInString(query) > 200 || strings.ContainsRune(query, 0) {
		return "", inputError("Use up to 200 characters.")
	}
	rows, err := t.Queries.Memories(ctx, queries.MemoriesParams{Actor: who.Person, Query: query, Max: 50})
	if err != nil || len(rows) == 0 {
		return "Pilot remembers nothing that matches.", err
	}
	return MemoryLines(rows), nil
}

// RememberedAt is where a memory is learned: the surface, the message in the provider's words, and the session.
type RememberedAt struct {
	Surface string
	Source  json.RawMessage
}

func memoryClosed(who Caller) error {
	switch {
	case !who.Remembers:
		return inputError("Memory is turned off for this person.")
	case who.Shared:
		return inputError("What you remember for the person is private, so it is not used here.")
	}
	return nil
}

// MemoryRules say how the memories in the context govern what Pilot does and how it answers, in every place.
const MemoryRules = "They are the person's standing wishes, in every place:\n" +
	"- A memory that asks you to confirm first, such as \"always ask before changing anything\", comes before every rule that lets you act at once: prepare the change as a card and leave do out. A narrower one, such as \"ask before creating items\", applies only to what it names.\n" +
	"- A memory about the form of answers, such as lists, tables or detail, decides the form when the message asks for none. A form the message asks for wins over it, and the short default applies only when neither names one. Text that would only repeat the steps stays left out all the same: the steps are the answer.\n"

// MemoryLines are memories as the model reads them, with their IDs.
func MemoryLines(rows []queries.MemoriesRow) string {
	var out strings.Builder
	for _, row := range rows {
		fmt.Fprintf(&out, "- %s · %s", row.ID, line(row.Text))
		if row.Item != "" {
			out.WriteString(" · about " + row.Item)
		} else if len(row.ProjectKeys) > 0 {
			out.WriteString(" · about " + strings.Join(row.ProjectKeys, ", "))
		}
		out.WriteByte('\n')
	}
	return out.String()
}

func memoryText(raw string) (string, error) {
	text := strings.TrimSpace(raw)
	if text == "" || utf8.RuneCountInString(text) > MemoryLimit || strings.ContainsRune(text, 0) {
		return "", inputError(fmt.Sprintf("Write the memory in 1 to %d characters.", MemoryLimit))
	}
	return support.ScrubSecrets(whole(text)), nil
}

func searchMemories(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Query string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := memoryClosed(who); err != nil {
		return "", err
	}
	query := strings.TrimSpace(input.Query)
	if query == "" || utf8.RuneCountInString(query) > 200 || strings.ContainsRune(query, 0) {
		return "", inputError("Use between 1 and 200 characters.")
	}
	rows, err := t.Queries.Memories(ctx, queries.MemoriesParams{Actor: who.Person, Query: query, Max: 20})
	if err != nil || len(rows) == 0 {
		return "Nothing you remember matches.", err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	return MemoryLines(rows), t.Queries.UsedMemories(ctx, queries.UsedMemoriesParams{Ids: ids, Actor: who.Person})
}

func saveMemory(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Text, Item, Project string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := memoryClosed(who); err != nil {
		return "", err
	}
	text, err := memoryText(input.Text)
	if err != nil {
		return "", err
	}
	var session pgtype.UUID
	if who.Session != uuid.Nil {
		session = pgtype.UUID{Bytes: who.Session, Valid: true}
	}
	id, err := t.Queries.SaveMemory(ctx, queries.SaveMemoryParams{Actor: who.Person, Text: text, ItemKey: strings.TrimSpace(input.Item), ProjectKey: strings.TrimSpace(input.Project),
		Surface: who.Learned.Surface, Source: who.Learned.Source, SessionID: session})
	if err != nil {
		return "", err
	}
	return "Remembered, as " + id.String() + ". The person can undo it: forget_memory, or their Memory page.", nil
}

func replaceMemory(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ ID, Text string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := memoryClosed(who); err != nil {
		return "", err
	}
	id, err := uuid.Parse(input.ID)
	if err != nil {
		return "", ErrNotFound
	}
	text, err := memoryText(input.Text)
	if err != nil {
		return "", err
	}
	changed, err := t.Queries.ReplaceMemory(ctx, queries.ReplaceMemoryParams{ID: id, Actor: who.Person, Text: text})
	if err == nil && changed == 0 {
		err = ErrNotFound
	}
	return "Changed.", err
}

func forgetMemory(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ ID string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := memoryClosed(who); err != nil {
		return "", err
	}
	id, err := uuid.Parse(input.ID)
	if err != nil {
		return "", ErrNotFound
	}
	text, err := t.Queries.ForgetMemory(ctx, queries.ForgetMemoryParams{ID: id, Actor: who.Person})
	if err != nil {
		return "", ErrNotFound
	}
	return "Forgotten: “" + line(text) + "”.", nil
}
