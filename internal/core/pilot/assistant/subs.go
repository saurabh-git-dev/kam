package assistant

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
)

// SubSessions are the sub sessions an answer may open for longer work that the person asked to run on its own. Each
// works next to its parent, reads no more than it, and its result is posted where the person asked. A sub session is
// also the person's: any of their conversations within the place's reach can check, tell, stop or retry it.
type SubSessions interface {
	Open(ctx context.Context, task, name string) (uuid.UUID, error)
	// Check says how it is doing, its notes and what it answered last.
	Check(ctx context.Context, session uuid.UUID) (string, error)
	Tell(ctx context.Context, session uuid.UUID, text string) error
	Stop(ctx context.Context, session uuid.UUID) error
	// Retry starts it again with a narrower task, in this conversation, and stops it if it still works.
	Retry(ctx context.Context, session uuid.UUID, task, name string) (uuid.UUID, error)
}

// SubResult is what a session keeps of a sub session's end, for its next answers: which one it was, and what it
// found or why it has no result. ResultOf is that without the line that names the sub session.
func SubResult(title, text string, failed bool) string {
	if failed && strings.HasPrefix(text, StoppedByPerson) {
		return "The sub session “" + title + "”" + subCancelled + strings.TrimPrefix(text, StoppedByPerson)
	}
	if failed {
		return "The sub session “" + title + "”" + subStopped + text
	}
	return "The sub session “" + title + "”" + subFinished + text
}

func ResultOf(kept string) string {
	for _, said := range []string{subFinished, subStopped, subCancelled} {
		if _, result, found := strings.Cut(kept, "”"+said); found {
			return result
		}
	}
	return kept
}

// SubEnd is how one sub session ended: its task and the result it handed over, as its parent keeps it.
type SubEnd struct{ Task, Kept string }

// EndResult is what a place that shows only the end result gets once every sub session of a question has ended: what
// they found, with no word of sub sessions. One alone is its result; several come each under its task. It is failed
// when none of them has a result. One the person stopped is left out, and the text is empty when they stopped them all.
func EndResult(ends []SubEnd) (text string, failed bool) {
	ends = slices.DeleteFunc(slices.Clone(ends), func(end SubEnd) bool { return strings.Contains(end.Kept, "”"+subCancelled) })
	if len(ends) == 0 {
		return "", false
	}
	failed = true
	parts := make([]string, len(ends))
	for i, end := range ends {
		stopped := strings.Contains(end.Kept, "”"+subStopped)
		failed = failed && stopped
		parts[i] = ResultOf(end.Kept)
		if len(ends) == 1 {
			break
		}
		if stopped {
			parts[i] = "This part has no result. " + parts[i]
		}
		parts[i] = "**" + end.Task + "**\n\n" + parts[i]
	}
	return strings.Join(parts, "\n\n"), failed
}

const (
	subFinished = " finished:\n\n"
	subStopped  = " stopped without a result: "
	// subCancelled is followed by nothing, or by the notes it made until then.
	subCancelled = " was stopped by the person."
)

// StoppedByPerson starts what a sub session hands over when the person stopped it: no place is told of that.
const StoppedByPerson = "The person stopped it."

// Refuse is a reason for the model why a tool did nothing, such as a limit, so that it can tell the person.
func Refuse(text string) error { return inputError(text) }

const subID = "The sub session ID, from open_sub_session, list_sub_sessions or the context"

var subTools = []Tool{
	{Name: "open_sub_session", Description: "Start a sub session: a longer lookup that runs on its own next to this conversation, such as going through many work items. Only when the person asks for work to run on its own. Its result is posted where they asked once it is done, so say that, and don't wait for it.",
		Properties: map[string]any{"task": text("What the sub session should find out or do, complete in itself: it does not read this conversation"),
			"name": text("A name of three to six words that tells it from the others, such as Open bugs of ATL: its result is shown under it")},
		Required: []string{"task", "name"}, run: openSub},
	{Name: "list_sub_sessions", Description: "List the person's recent sub sessions, from any of their conversations within reach, those started nearest this place first: their IDs, states (working, done, failed, ended empty, stopped, interrupted) and the start of each result.",
		Properties: map[string]any{}, run: listSubs},
	{Name: "check_sub_session", Description: "See how one of the person's sub sessions is doing: its state, its notes so far and what it answered last.",
		Properties: map[string]any{"session": text(subID)}, Required: []string{"session"}, run: checkSub},
	{Name: "read_sub_session", Description: "Read what one of the person's sub sessions was told and answered. A long one comes in parts.",
		Properties: map[string]any{"session": text(subID), "part": map[string]any{"type": "integer", "description": "Which part to read. Defaults to 1"}},
		Required:   []string{"session"}, run: readSub},
	{Name: "tell_sub_session", Description: "Send one of the person's sub sessions an instruction from the person, which it takes after what it is doing.",
		Properties: map[string]any{"session": text(subID), "text": text("The instruction")}, Required: []string{"session", "text"}, run: tellSub},
	{Name: "stop_sub_session", Description: "Stop one of the person's sub sessions when the person asks for it.",
		Properties: map[string]any{"session": text(subID)}, Required: []string{"session"}, run: stopSub},
	{Name: "retry_sub_session", Description: "Start a sub session that failed, ended empty or went wrong again, with a narrower task: name fewer places to look, or a smaller question. Never the same task again. The old one stops if it still works.",
		Properties: map[string]any{"session": text(subID), "task": text("The narrower task, complete in itself"),
			"name": text("A name of three to six words for the narrower task")}, Required: []string{"session", "task", "name"}, run: retrySub},
}

func subsClosed(who Caller) error {
	if who.Subs == nil {
		return inputError("No sub session can be used from here.")
	}
	return nil
}

// subInput reads the sub session a tool is about.
func subInput(raw json.RawMessage, who Caller, input any, id func() string) (uuid.UUID, error) {
	if err := decode(raw, input); err != nil {
		return uuid.Nil, err
	}
	if err := subsClosed(who); err != nil {
		return uuid.Nil, err
	}
	session, err := uuid.Parse(id())
	if err != nil {
		return session, ErrNotFound
	}
	return session, nil
}

func task(raw string) (string, error) {
	task := strings.TrimSpace(raw)
	if task == "" || utf8.RuneCountInString(task) > 4000 || strings.ContainsRune(task, 0) {
		return "", inputError("Describe the task in 1 to 4000 characters.")
	}
	return task, nil
}

func openSub(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Task, Name string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := subsClosed(who); err != nil {
		return "", err
	}
	task, err := task(input.Task)
	if err != nil {
		return "", err
	}
	id, err := who.Subs.Open(ctx, task, input.Name)
	if err != nil {
		return "", err
	}
	return "Started sub session " + id.String() + ". Its result is posted where the person asked once it is done.", nil
}

func listSubs(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{}
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if err := subsClosed(who); err != nil {
		return "", err
	}
	rows, err := t.Queries.PersonSubSessions(ctx, queries.PersonSubSessionsParams{Actor: who.Person, Surfaces: who.Reach.Surfaces(), Near: nonNilKeys(who.Reach.Near), Max: 15})
	if err != nil {
		return "", err
	}
	if len(rows) == 0 {
		return "The person has no sub sessions within reach.", nil
	}
	var out strings.Builder
	for _, row := range rows {
		fmt.Fprintf(&out, "%s · %s · %s · “%s”", row.ID, row.State, row.CreatedAt.Time.Format("2006-01-02 15:04"), line(row.Title))
		if row.Answer != "" {
			out.WriteString(" · Result begins: " + line(row.Answer))
		}
		out.WriteByte('\n')
	}
	return out.String(), nil
}

func checkSub(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Session string }
	id, err := subInput(raw, who, &input, func() string { return input.Session })
	if err != nil {
		return "", err
	}
	return who.Subs.Check(ctx, id)
}

func readSub(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct {
		Session string
		Part    int
	}
	id, err := subInput(raw, who, &input, func() string { return input.Session })
	if err != nil {
		return "", err
	}
	sub, err := t.Queries.PersonSubSession(ctx, queries.PersonSubSessionParams{ID: id, Actor: who.Person, Surfaces: who.Reach.Surfaces()})
	if err != nil {
		return "", ErrNotFound
	}
	rows, err := t.Queries.SubPassages(ctx, queries.SubPassagesParams{SessionID: id})
	if err != nil {
		return "", err
	}
	var parts []string
	var private [][]string
	var part strings.Builder
	var hidden []string
	for i, row := range rows {
		if row.Private {
			hidden = append(hidden, row.Text)
		}
		said := map[string]string{"user": "Told", "assistant": "It said"}[row.Role]
		fmt.Fprintf(&part, "%s · %s: %s\n\n", row.CreatedAt.Time.Format("2006-01-02 15:04"), said, whole(row.Text))
		if part.Len() >= sessionPart || i == len(rows)-1 {
			parts, private = append(parts, part.String()), append(private, hidden)
			part.Reset()
			hidden = nil
		}
	}
	if len(parts) == 0 {
		return "Nothing was said there yet.", nil
	}
	n := max(input.Part, 1)
	if n > len(parts) {
		return "", inputError(fmt.Sprintf("This sub session has %d parts.", len(parts)))
	}
	for _, one := range private[n-1] {
		who.Private.Read(one)
	}
	return fmt.Sprintf("Sub session “%s” (%s), part %d of %d:\n\n%s", line(sub.Title), sub.State, n, len(parts), parts[n-1]), nil
}

func tellSub(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Session, Text string }
	id, err := subInput(raw, who, &input, func() string { return input.Session })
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
	id, err := subInput(raw, who, &input, func() string { return input.Session })
	if err != nil {
		return "", err
	}
	if err := who.Subs.Stop(ctx, id); err != nil {
		return "", err
	}
	return "Stopped.", nil
}

func retrySub(ctx context.Context, t Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Session, Task, Name string }
	id, err := subInput(raw, who, &input, func() string { return input.Session })
	if err != nil {
		return "", err
	}
	task, err := task(input.Task)
	if err != nil {
		return "", err
	}
	started, err := who.Subs.Retry(ctx, id, task, input.Name)
	if err != nil {
		return "", err
	}
	return "Started sub session " + started.String() + " with the narrower task. Its result is posted where the person asked once it is done.", nil
}
