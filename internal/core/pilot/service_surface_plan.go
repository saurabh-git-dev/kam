package pilot

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	pilotpoint "kam/internal/contracts/points/pilot"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// A surface other than the web app shows the actions of an answer as its plan, one line a step, with the buttons of
// the steps that are open. A press comes back through Decide and goes through the same rules as a card on the web.

// Plan is what one answer of the person changes, step by step.
func (s Service) Plan(ctx context.Context, person uuid.UUID, request int64) ([]pilotpoint.Step, error) {
	rows, err := s.Queries.RequestActions(ctx, request)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	projects, err := s.Queries.ProjectSettings(ctx, person)
	if err != nil {
		return nil, err
	}
	suggests := map[string]string{}
	for _, p := range projects {
		if p.Allowed == "propose" {
			suggests[p.Key] = p.Name
		}
	}
	steps := make([]pilotpoint.Step, 0, len(rows))
	for _, row := range rows {
		var fields []engine.Field
		if err := json.Unmarshal(row.Input, &fields); err != nil {
			return nil, err
		}
		item := ""
		if row.Number > 0 {
			item = fmt.Sprintf("%s-%d", row.ProjectKey, row.Number)
		}
		step := pilotpoint.Step{ID: row.ID, State: row.Status, Direct: !row.NeedsApproval, Note: row.Reason, Item: item, Made: row.Kind == "create_item",
			Offered: len(fields) > 0 && !slices.ContainsFunc(fields, func(f engine.Field) bool { return !f.Optional })}
		if row.Status == "open" && row.Reason == "" {
			step.OnlySuggests = suggests[row.ProjectKey]
		}
		step.Line, step.Details = stepLine(row.Kind, cmp.Or(row.ProjectName, row.ProjectKey), item, row.Title, fields)
		switch row.Status {
		case "failed":
			step.Note = row.Failure
		case "waiting":
			step.Note = "Waits for the step before it."
		}
		steps = append(steps, step)
	}
	return steps, nil
}

// stepValueLimit is the most of one value that a step shows. The rest is on its card in the web app.
const stepValueLimit = 60

// stepLine names what a step is about and says what it does there: each field with its old and new value, and long
// text by its first words. What Pilot only offers is not saved from a plan, so it is counted and left to the card.
func stepLine(kind, project, item, title string, fields []engine.Field) (string, string) {
	shown := func(text, value string) string {
		if text == "" && value != "" {
			text = strings.ToUpper(value[:1]) + value[1:] // A value kept as its own name, such as a priority.
		}
		return support.Cut(strings.Join(strings.Fields(text), " "), stepValueLimit)
	}
	var details []string
	offered := 0
	// A step that is only what Pilot offers shows it, as the step is the offer.
	whole := !slices.ContainsFunc(fields, func(f engine.Field) bool { return !f.Optional })
	// An owner or a label put in place of the only one taken away reads as one change.
	added, removed := map[string]int{}, map[string][]engine.Field{}
	for _, field := range fields {
		switch {
		case !field.Several() || field.Optional && !whole:
		case field.New != "":
			added[field.Name]++
		default:
			removed[field.Name] = append(removed[field.Name], field)
		}
	}
	for _, field := range fields {
		if field.Optional && !whole {
			offered++
			continue
		}
		name := strings.ReplaceAll(field.Name, "_", " ")
		name = strings.ToUpper(name[:1]) + name[1:]
		now := shown(field.NewText, field.New)
		switch {
		case field.Name == "title" && kind == "create_item":
			title = field.New
		case field.Name == "comment" || field.Name == "description" || field.Name == "add_to_description":
			details = append(details, name+": “"+now+"”")
		case field.Name == "relation" && field.New == "":
			details = append(details, "− "+field.RelationText())
		case field.Name == "relation":
			details = append(details, field.RelationText())
		case field.File != nil:
			details = append(details, "File: "+now)
		case field.Several():
			gone := removed[field.Name]
			swapped := len(gone) == 1 && added[field.Name] == 1
			switch {
			case swapped && field.New == "":
			case swapped:
				details = append(details, name+": "+shown(gone[0].OldText, gone[0].Old)+" → "+now)
			case field.New != "":
				details = append(details, name+": + "+now)
			default:
				details = append(details, name+": − "+shown(field.OldText, field.Old))
			}
		case field.Old == "" || kind == "create_item":
			details = append(details, name+": "+now)
		default:
			details = append(details, name+": "+shown(field.OldText, field.Old)+" → "+now)
		}
	}
	if offered == 1 {
		details = append(details, "1 more option in "+product.Name)
	} else if offered > 1 {
		details = append(details, fmt.Sprintf("%d more options in %s", offered, product.Name))
	}
	changes := strings.Join(details, " · ")
	switch {
	case kind == "create_item" && item != "":
		return "New item " + item + " · " + title, changes
	case kind == "create_item":
		return "New item in " + project + " · " + title, changes
	}
	return item + " · " + title, changes
}

// Decide carries out a press on a step of a plan in one of the person's sessions, and gives back the plan after it.
func (s Service) Decide(ctx context.Context, person uuid.UUID, pressed pilotpoint.Pressed) (pilotpoint.Decided, error) {
	request, err := s.Queries.ActionRequest(ctx, queries.ActionRequestParams{ID: pressed.Step, SessionID: pressed.Session, Actor: person})
	if err != nil {
		return pilotpoint.Decided{}, err
	}
	var decided pilotpoint.Decided
	if about, err := s.Queries.Session(ctx, queries.SessionParams{ID: pressed.Session, Actor: person}); err != nil || about.Locked {
		decided.Problem = "You can no longer open this session."
	} else if !map[string]bool{"apply": true, "dismiss": true, "undo": true, "undo_anyway": true, "refresh": true}[pressed.Press] {
		return pilotpoint.Decided{}, errors.New("pilot: an unknown press on a plan")
	} else {
		d := Deciding{Actor: person, Files: s}
		err = s.Tx(ctx, func(tx pgx.Tx) error {
			d.Q, d.Tx = s.Queries.WithTx(tx), tx
			return d.Decide(ctx, pressed.Session, pressed.Step, pressed.Press)
		})
		if err != nil {
			d.Failed(ctx)
			if decided.Problem = NotSaved(err); decided.Problem == "" {
				log.Printf("A step of Pilot's plan could not be saved: %v", err)
				decided.Problem = product.Name + " could not save this. Try again."
			}
			decided.Offer = OfferOf(err)
		}
	}
	decided.Plan, err = s.Plan(ctx, person, *request)
	return decided, err
}

// Shown is one of the person's answers as it is now: its text, what was asked, its plan and what the surface
// delivered for it.
func (s Service) Shown(ctx context.Context, person, session uuid.UUID, number int64) (pilotpoint.Post, error) {
	about, err := s.Queries.Session(ctx, queries.SessionParams{ID: session, Actor: person})
	if err == nil && about.Locked {
		err = pgx.ErrNoRows
	}
	if err != nil {
		return pilotpoint.Post{}, err
	}
	delivered, err := s.Queries.ShownRequest(ctx, queries.ShownRequestParams{ID: number, SessionID: session, Actor: person})
	if err != nil {
		return pilotpoint.Post{}, err
	}
	rows, err := s.Queries.Messages(ctx, queries.MessagesParams{SessionID: session, Actor: person})
	if err != nil {
		return pilotpoint.Post{}, err
	}
	rows = slices.DeleteFunc(rows, func(row queries.MessagesRow) bool { return row.RequestID == nil || *row.RequestID != number })
	asking, text, calls, err := answerOf(rows)
	if err != nil {
		return pilotpoint.Post{}, err
	}
	text = shownText(about.Surface, text, calls)
	answer := pilotpoint.Answer{Session: session, Number: number, Asked: asking, Text: text, Private: delivered.PrivateContext}
	if answer.Plan, err = s.Plan(ctx, person, number); err != nil {
		return pilotpoint.Post{}, err
	}
	return pilotpoint.Post{Session: session, Person: person, Delivered: delivered.Delivered, Answer: answer}, nil
}

// answerOf is what the person asked in these messages, and the text of the last answer, as they read them in kam,
// with the tools it called.
func answerOf(rows []queries.MessagesRow) (asking, text string, calls []engine.Call, err error) {
	messages, endings, times := make([]engine.Message, len(rows)), make([]string, len(rows)), make([]time.Time, len(rows))
	for i, row := range rows {
		messages[i], endings[i], times[i] = engine.Message{Role: row.Role, Content: row.Content}, row.Ending, row.CreatedAt.Time
	}
	entries, err := engine.Show(messages, endings, times, nil)
	if err != nil {
		return "", "", nil, err
	}
	var asked []string
	for _, entry := range entries {
		var parts []string
		for _, piece := range entry.Parts {
			if piece.Text != "" {
				parts = append(parts, piece.Text)
			}
		}
		switch entry.Role {
		case "user":
			asked = append(asked, strings.Join(parts, "\n\n"))
		case "assistant":
			text = strings.Join(parts, "\n\n")
		}
	}
	return strings.Join(asked, "\n\n"), text, engine.CallsIn(messages), nil
}

// shownText is the text of an answer as a place outside kam shows it. Where its steps and reminders come with their
// own buttons, a text that only repeats them is left out. kam's own chat shows the session itself, with its text.
func shownText(surface, text string, calls []engine.Call) string {
	if place, ok := pilotpoint.Lookup(surface); ok && place.Post != nil && place.Shows.Buttons && engine.OnlyRepeats(calls) {
		return ""
	}
	return text
}
