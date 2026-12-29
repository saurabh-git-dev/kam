package assistant

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// SubSessions are the sub sessions an answer may open for longer work that the person asked to run on its own. Each
// works next to its parent, reads no more than it, and its result is posted where the person asked.
type SubSessions interface {
	Open(ctx context.Context, task string, reasoning bool) (uuid.UUID, error)
	// Check says whether it still works, and what it answered last.
	Check(ctx context.Context, session uuid.UUID) (string, error)
	Tell(ctx context.Context, session uuid.UUID, text string) error
	Stop(ctx context.Context, session uuid.UUID) error
}

// Refuse is a reason for the model why a tool did nothing, such as a limit, so that it can tell the person.
func Refuse(text string) error { return inputError(text) }

var subTools = []Tool{
	{Name: "open_sub_session", Description: "Start a sub session: a longer lookup that runs on its own next to this conversation, such as going through many work items. Only when the person asks for work to run on its own. Its result is posted where they asked once it is done, so say that, and don't wait for it.",
		Properties: map[string]any{"task": text("What the sub session should find out or do, complete in itself: it does not read this conversation"),
			"reasoning": flag("The work needs to think hard, such as weighing many findings")},
		Required: []string{"task"}, run: openSub},
	{Name: "check_sub_session", Description: "See whether a sub session of this conversation still works, its notes so far and what it answered last.",
		Properties: map[string]any{"session": text("The sub session ID from open_sub_session")}, Required: []string{"session"}, run: checkSub},
	{Name: "tell_sub_session", Description: "Send a sub session of this conversation an instruction from the person, which it takes after what it is doing.",
		Properties: map[string]any{"session": text("The sub session ID from open_sub_session"), "text": text("The instruction")}, Required: []string{"session", "text"}, run: tellSub},
	{Name: "stop_sub_session", Description: "Stop a sub session of this conversation when the person asks for it.",
		Properties: map[string]any{"session": text("The sub session ID from open_sub_session")}, Required: []string{"session"}, run: stopSub},
}

func subsClosed(who Caller) error {
	if who.Subs == nil {
		return inputError("No sub session can be started from here.")
	}
	return nil
}

func subID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return id, ErrNotFound
	}
	return id, nil
}

func openSub(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		Task      string
		Reasoning bool
	}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := subsClosed(who); err != nil {
		return "", err
	}
	task := strings.TrimSpace(input.Task)
	if task == "" || utf8.RuneCountInString(task) > 4000 || strings.ContainsRune(task, 0) {
		return "", inputError("Describe the task in 1 to 4000 characters.")
	}
	id, err := who.Subs.Open(ctx, task, input.Reasoning)
	if err != nil {
		return "", err
	}
	return "Started sub session " + id.String() + ". Its result is posted where the person asked once it is done.", nil
}

func checkSub(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Session string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := subsClosed(who); err != nil {
		return "", err
	}
	id, err := subID(input.Session)
	if err != nil {
		return "", err
	}
	return who.Subs.Check(ctx, id)
}

func tellSub(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Session, Text string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := subsClosed(who); err != nil {
		return "", err
	}
	id, err := subID(input.Session)
	if err != nil {
		return "", err
	}
	said := strings.TrimSpace(input.Text)
	if said == "" || utf8.RuneCountInString(said) > 4000 || strings.ContainsRune(said, 0) {
		return "", inputError("Write the instruction in 1 to 4000 characters.")
	}
	if err := who.Subs.Tell(ctx, id, said); err != nil {
		return "", err
	}
	return "Sent. The sub session takes it after what it is doing.", nil
}

func stopSub(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Session string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := subsClosed(who); err != nil {
		return "", err
	}
	id, err := subID(input.Session)
	if err != nil {
		return "", err
	}
	if err := who.Subs.Stop(ctx, id); err != nil {
		return "", err
	}
	return "Stopped.", nil
}
