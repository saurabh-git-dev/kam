package pilot

import (
	"context"
	"errors"
	"log"
	"time"

	asked "kam/internal/contracts/assistant"
	"kam/internal/core/app"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"

	"github.com/jackc/pgx/v5"
)

// Pilot as a service of the rest of kam, such as a chat bot that asks it about a message its rules could not read.

var _ asked.Service = Service{}

func (s Service) Ready(ctx context.Context, tx pgx.Tx) (bool, error) {
	q := s.Queries
	if tx != nil {
		q = q.WithTx(tx)
	}
	settings, err := q.AISettings(ctx)
	return err == nil && settings.Enabled && settings.HasProvider, err
}

// Ask answers where only the person who asked sees it. The same question and answer are a private chat in kam.
func (s Service) Ask(ctx context.Context, question asked.Question, deliver func(context.Context, asked.Answer)) (func(context.Context), error) {
	answer, err := s.ask(ctx, question, deliver)
	if refusal, ok := errors.AsType[Refusal](err); ok {
		return nil, asked.Refusal{Message: refusal.Message}
	}
	return answer, err
}

func (s Service) ask(ctx context.Context, question asked.Question, deliver func(context.Context, asked.Answer)) (func(context.Context), error) {
	asker, text, kind := question.Asker, question.Text, question.Where.Kind
	person := app.Person{ID: asker.ID, Email: asker.Email, Name: asker.Name, Role: asker.Role, Permissions: asker.Permissions}
	if ready, err := s.Ready(ctx, nil); err != nil || !ready {
		if err == nil {
			err = Refusal{Status: 409, Message: "AI is turned off in this " + product.Name + "."}
		}
		return nil, err
	}
	who := assistant.Caller{Person: person.ID}
	if len(question.Where.Place) > 0 {
		who.Here = assistant.Here{Kind: kind, Place: question.Where.Place}
	}
	projects, err := s.Queries.AIProjects(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	AllowProjects(&who, projects)
	var names []string
	for _, p := range projects {
		if p.Mode != "off" {
			names = append(names, p.Name+" ("+p.Key+")")
		}
	}
	a := &Answer{Service: s, Who: who, Sources: &Sources{Service: s, Person: person}, Emit: func(any) {}}
	var actions []asked.Action
	a.Did = func(action asked.Action) { actions = append(actions, action) }
	if a.Web, err = s.Web(ctx); err != nil {
		return nil, err
	}
	if a.Outside, err = s.OutsideFor(ctx, who, false, nil); err != nil {
		return nil, err
	}
	err = s.Tx(ctx, func(tx pgx.Tx) (err error) {
		q := s.Queries.WithTx(tx)
		if a.Chat, err = q.CreateAIChat(ctx, queries.CreateAIChatParams{Actor: person.ID, Category: question.Where.Kind, Archived: true}); err != nil {
			return err
		}
		return q.TouchAIChat(ctx, queries.TouchAIChatParams{ID: a.Chat, Title: ChatTitle(text)})
	})
	if err != nil {
		return nil, err
	}
	// Suggestions need their card, which the surface does not have. The person can go on in kam.
	place := assistant.Elsewhere(question.Where.Name) + a.Web.Context() + a.Outside.Context()
	a.History = []assistant.Message{assistant.Question(text, s.Today(ctx, person.ID), person.Name, names, nil, place, nil)}
	return func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, AnswerTimeout)
		defer cancel()
		defer a.Outside.Close()
		err := a.Once(ctx, kind)
		late, done := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer done()
		answer := asked.Answer{Chat: a.Chat, Text: a.Final, Actions: actions}
		if err != nil {
			answer.Text, answer.Failed = WhyNoAnswer(err, kind), true
			// Without an answer, the chat would only be an empty entry in the person's list.
			if _, err := s.Queries.DeleteAIChat(late, queries.DeleteAIChatParams{ID: a.Chat, Actor: person.ID}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				log.Print("The chat of a failed answer could not be deleted")
			}
		}
		deliver(late, answer)
	}, nil
}
