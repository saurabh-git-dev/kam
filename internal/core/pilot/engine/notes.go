package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"kam/internal/contracts/points/inference"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
)

// A session keeps working notes, so that what it found is not lost when its window fills or its answer ends early.
// They are the session's and go with it; a person's memories are theirs and last.

const (
	// NoteLimit is how long one note may be, in characters.
	NoteLimit = 2000
	// maxNotes is how many notes one session keeps.
	maxNotes = 100
)

var noteTools = []Tool{
	{Name: "save_note", Description: "Keep a working note in this session: one finding with its source (work item key, file and line, page), the moment you have it, so that it is not lost when the conversation is shortened or the answer ends early. Notes are this session's, not the person's memories.",
		Properties: map[string]any{"text": text("The finding and where it comes from, up to 2000 characters")}, Required: []string{"text"}, run: saveNote},
	{Name: "list_notes", Description: "Read the working notes of this session.", Properties: map[string]any{}, run: listNotes},
}

func notesClosed(who Caller) error {
	if who.Session == uuid.Nil {
		return inputError("Notes can't be kept here.")
	}
	return nil
}

func saveNote(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Text string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := notesClosed(who); err != nil {
		return "", err
	}
	note := support.LeaveOutSecrets(strings.TrimSpace(input.Text))
	if note == "" || utf8.RuneCountInString(note) > NoteLimit || strings.ContainsRune(note, 0) {
		return "", inputError("Write the note in 1 to 2000 characters.")
	}
	added, err := t.Queries.AddNote(ctx, queries.AddNoteParams{SessionID: who.Session, Content: pack(inference.TextBlock(note)), Text: note, Max: maxNotes})
	if err != nil {
		return "", err
	}
	if added == 0 {
		return "", inputError(fmt.Sprintf("This session keeps %d notes, the most. Answer with what you have.", maxNotes))
	}
	return "Noted.", nil
}

func listNotes(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := notesClosed(who); err != nil {
		return "", err
	}
	notes, err := t.Queries.SessionNotes(ctx, who.Session)
	if err != nil {
		return "", err
	}
	if len(notes) == 0 {
		return "This session has no notes.", nil
	}
	return NoteList(notes), nil
}

// NoteList is a session's notes as one text, oldest first.
func NoteList(notes []string) string {
	var out strings.Builder
	for _, note := range notes {
		out.WriteString("- " + strings.ReplaceAll(note, "\n", "\n  ") + "\n")
	}
	return strings.TrimSuffix(out.String(), "\n")
}

// WithNotes gives a history that starts at a summary the session's notes, which the summary may have left out.
func WithNotes(history []Message, notes []string) []Message {
	if len(notes) == 0 || len(history) == 0 {
		return history
	}
	out := append([]Message(nil), history...)
	out[0] = withText(out[0], "Your working notes in this session:\n"+NoteList(notes))
	return out
}
