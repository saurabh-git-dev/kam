package pilot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"

	asked "kam/internal/contracts/assistant"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// A surface other than the web app shows the actions of an answer as its plan, one line a step, with the buttons of
// the steps that are open. A press comes back through Decide and goes through the same rules as a card on the web.

// Plan is what one answer changes, step by step.
func (s Service) Plan(ctx context.Context, request int64) ([]asked.Step, error) {
	rows, err := s.Queries.RequestActions(ctx, request)
	if err != nil {
		return nil, err
	}
	steps := make([]asked.Step, 0, len(rows))
	for _, row := range rows {
		var fields []assistant.Field
		if err := json.Unmarshal(row.Input, &fields); err != nil {
			return nil, err
		}
		item := ""
		if row.Number > 0 {
			item = fmt.Sprintf("%s-%d", row.ProjectKey, row.Number)
		}
		step := asked.Step{ID: row.ID, Line: stepLine(row.Kind, row.ProjectKey, item, fields), State: row.Status, Direct: !row.NeedsApproval, Note: row.Reason}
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

// stepLine says in one line what a step does.
func stepLine(kind, project, item string, fields []assistant.Field) string {
	var title string
	var changed []string
	for _, field := range fields {
		if field.Name == "title" {
			title = field.New
		}
		changed = append(changed, strings.ReplaceAll(field.Name, "_", " "))
	}
	switch {
	case kind == "create_item" && item != "":
		return fmt.Sprintf("Create %s “%s”", item, title)
	case kind == "create_item":
		return fmt.Sprintf("Create “%s” in %s", title, project)
	case kind == "comment":
		return "Comment on " + item
	}
	return fmt.Sprintf("Change %s: %s", item, strings.Join(changed, ", "))
}

// Decide carries out a press on a step of a plan in one of the person's sessions, and gives back the plan after it.
func (s Service) Decide(ctx context.Context, person uuid.UUID, pressed asked.Pressed) (asked.Decided, error) {
	request, err := s.Queries.ActionRequest(ctx, queries.ActionRequestParams{ID: pressed.Step, SessionID: pressed.Session, Actor: person})
	if err != nil {
		return asked.Decided{}, err
	}
	var decided asked.Decided
	if about, err := s.Queries.AIChat(ctx, queries.AIChatParams{ID: pressed.Session, Actor: person}); err != nil || about.Locked {
		decided.Problem = "You can no longer open this session."
	} else if !map[string]bool{"apply": true, "dismiss": true, "undo": true, "undo_anyway": true, "refresh": true}[pressed.Press] {
		return asked.Decided{}, errors.New("pilot: an unknown press on a plan")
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
	decided.Plan, err = s.Plan(ctx, *request)
	return decided, err
}
