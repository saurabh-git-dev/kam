package pilot

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"

	asked "kam/internal/contracts/assistant"
	"kam/internal/core/app"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"

	"github.com/google/uuid"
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

// Ask answers a message handed over by a surface, and posts the answer through it. The question and answer are one of
// the person's sessions in kam.
func (s Service) Ask(ctx context.Context, message asked.Message) (func(context.Context), error) {
	answer, err := s.ask(ctx, message)
	if refusal, ok := errors.AsType[Refusal](err); ok {
		return nil, asked.Refusal{Message: refusal.Message}
	}
	return answer, err
}

func (s Service) ask(ctx context.Context, message asked.Message) (func(context.Context), error) {
	asker, text, kind := message.Asker, message.Text, message.Surface
	surface, known := asked.Lookup(kind)
	if !known {
		return nil, errors.New("pilot: no surface " + kind)
	}
	person := app.Person{ID: asker.ID, Email: asker.Email, Name: asker.Name, Role: asker.Role, Permissions: asker.Permissions}
	if ready, err := s.Ready(ctx, nil); err != nil || !ready {
		if err == nil {
			err = Refusal{Status: 409, Message: "AI is turned off in this " + product.Name + "."}
		}
		return nil, err
	}
	who := assistant.Caller{Person: person.ID}
	// A reminder asked for "here" is posted for everyone at the place, so only where others read it.
	if message.Shared && len(message.Place) > 0 {
		who.Here = assistant.Here{Kind: kind, Place: message.Place}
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
	a := &Answer{Service: s, Who: who, Sources: &Sources{Service: s, Person: person}, Emit: func(any) {}, Origin: message.Origin}
	var actions []asked.Action
	a.Did = func(action asked.Action) { actions = append(actions, action) }
	var choices []string
	a.Offer = func(offered []string) { choices = offered }
	if a.Web, err = s.Web(ctx); err != nil {
		return nil, err
	}
	if a.Outside, err = s.OutsideFor(ctx, who, false, nil); err != nil {
		return nil, err
	}
	var earlier []assistant.Message
	if message.Session != uuid.Nil {
		if earlier, err = s.goOnIn(ctx, message.Session, person.ID); err != nil {
			return nil, err
		}
		a.Chat = message.Session
	} else if err = s.Tx(ctx, func(tx pgx.Tx) (err error) {
		q := s.Queries.WithTx(tx)
		if a.Chat, err = q.CreateAIChat(ctx, queries.CreateAIChatParams{Actor: person.ID, Surface: kind, Archived: true,
			PlaceKey: message.PlaceKey, Place: message.Place}); err != nil {
			return err
		}
		return q.TouchAIChat(ctx, queries.TouchAIChatParams{ID: a.Chat, Title: ChatTitle(text)})
	}); err != nil {
		return nil, err
	}
	// Suggestions need their card, which the surface does not have. The person can go on in kam.
	channels, err := s.ReminderChannels(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	place := assistant.Elsewhere(surface.Label) + a.Web.Context() + a.Outside.Context() + channels
	a.History = append(earlier, assistant.Question(text, s.Today(ctx, person.ID), person.Name, names, nil, place, nil))
	return func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, AnswerTimeout)
		defer cancel()
		defer a.Outside.Close()
		err := a.Once(ctx, kind)
		late, done := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer done()
		answer := asked.Answer{Session: a.Chat, Asked: text, Text: a.Final, Actions: actions, Choices: choices}
		if err != nil {
			answer.Text, answer.Failed = WhyNoAnswer(err, kind), true
			// Without an answer, a new session would only be an empty entry in the person's list. One that went on
			// keeps what came before.
			if message.Session == uuid.Nil {
				if _, err := s.Queries.DeleteAIChat(late, queries.DeleteAIChatParams{ID: a.Chat, Actor: person.ID}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
					log.Print("The session of a failed answer could not be deleted")
				}
			}
		}
		var request int64
		if a.Asking != nil {
			request = a.Asking.Number
		}
		s.Post(late, kind, request, asked.Post{Session: a.Chat, Origin: message.Origin, Place: message.Place, Answer: answer})
	}, nil
}

// Post shows an answer through its surface, and keeps what the surface posted for the request. A surface that fails
// is noted in its integration's errors; the answer stays in the session.
func (s Service) Post(ctx context.Context, kind string, request int64, post asked.Post) {
	surface, ok := asked.Lookup(kind)
	if !ok || surface.Post == nil {
		return
	}
	delivered, err := surface.Post(s.PlugOn(asked.Surfaces.Name, kind, s))(ctx, post)
	if err != nil {
		s.NoteError(ctx, kind, "posting an answer of Pilot", err)
		return
	}
	if request != 0 && len(delivered) > 0 {
		if err := s.Queries.Delivered(ctx, queries.DeliveredParams{ID: request, Delivered: delivered}); err != nil {
			log.Printf("What was posted for an answer could not be kept: %v", err)
		}
	}
}

// goOnIn is what came before in one of the person's chats, to go on in it: only one they may still open, whose last
// answer is finished.
func (s Service) goOnIn(ctx context.Context, chat, person uuid.UUID) ([]assistant.Message, error) {
	gone := Refusal{Status: 404, Message: "That chat is no longer there. Ask again."}
	about, err := s.Queries.AIChat(ctx, queries.AIChatParams{ID: chat, Actor: person})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && about.Locked {
		return nil, gone
	}
	if err != nil {
		return nil, err
	}
	history, last, _, err := s.ChatHistory(ctx, chat, person, false, false)
	if err != nil {
		return nil, err
	}
	if last != "assistant" {
		return nil, Refusal{Status: 409, Message: "Pilot is still answering there. Wait for it, then choose."}
	}
	return history, nil
}

// LastAnswer is the text of Pilot's last answer in one of the person's chats, as they read it in kam.
func (s Service) LastAnswer(ctx context.Context, person, chat uuid.UUID) (string, error) {
	about, err := s.Queries.AIChat(ctx, queries.AIChatParams{ID: chat, Actor: person})
	if err != nil {
		return "", err
	}
	if about.Locked {
		return "", pgx.ErrNoRows
	}
	rows, err := s.Queries.AIMessages(ctx, queries.AIMessagesParams{SessionID: chat, Actor: person})
	if err != nil {
		return "", err
	}
	messages, endings, times := make([]assistant.Message, len(rows)), make([]string, len(rows)), make([]time.Time, len(rows))
	for i, row := range rows {
		messages[i], endings[i], times[i] = assistant.Message{Role: row.Role, Content: row.Content}, row.Ending, row.CreatedAt.Time
	}
	entries, err := assistant.Show(messages, endings, times)
	if err != nil {
		return "", err
	}
	for i := len(entries) - 1; i >= 0; i-- {
		if entries[i].Role != "assistant" {
			continue
		}
		var parts []string
		for _, piece := range entries[i].Parts {
			if piece.Text != "" {
				parts = append(parts, piece.Text)
			}
		}
		return strings.Join(parts, "\n\n"), nil
	}
	return "", pgx.ErrNoRows
}
