package chat

import (
	"context"
	"errors"
	"log"
	"time"

	"kam/internal/contracts/chat"
	"kam/internal/core/access"
	"kam/internal/core/accounts"
	"kam/internal/core/app"
	"kam/internal/core/chat/queries"
	"kam/internal/core/pilot"
	pilotservice "kam/internal/core/pilot"
	"kam/internal/core/pilot/assistant"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// What Pilot in a chat service asks of core: Pilot AI, which answers only what the person asked, and Pilot's numbers.
// The rules that read a message are in rules.go.

func (c chatCore) Asker(ctx context.Context, id uuid.UUID) (chat.Asker, error) {
	person, err := c.s.Queries.ChatAsker(ctx, id)
	return chat.Asker{ID: person.ID, Email: person.Email, Name: person.Name, Role: person.Role, Permissions: person.Permissions,
		MayAsk: err == nil && access.Can(person.Permissions, "ai.use")}, err
}

func (c chatCore) AIReady(ctx context.Context, tx pgx.Tx) (bool, error) {
	settings, err := pilot.AISettings(ctx, c.db(tx))
	return err == nil && settings.Enabled && settings.HasProvider, err
}

// Ask is a question to Pilot AI from the service, where only the person who asked sees the answer. The same question
// and answer are a private chat in kam.
func (c chatCore) Ask(ctx context.Context, asker chat.Asker, text string, deliver func(context.Context, chat.Answer)) (func(context.Context), error) {
	answer, err := c.ask(ctx, asker, text, deliver)
	if refusal, ok := errors.AsType[pilotservice.Refusal](err); ok {
		return nil, chat.Refusal{Message: refusal.Message}
	}
	return answer, err
}

func (c chatCore) ask(ctx context.Context, asker chat.Asker, text string, deliver func(context.Context, chat.Answer)) (func(context.Context), error) {
	s := c.s
	person := app.Person{ID: asker.ID, Email: asker.Email, Name: asker.Name, Role: asker.Role, Permissions: asker.Permissions}
	settings, err := pilot.AISettings(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	if !settings.Enabled || !settings.HasProvider {
		return nil, pilotservice.Refusal{Status: 409, Message: "AI is turned off in this " + product.Name + "."}
	}
	who := assistant.Caller{Person: person.ID}
	projects, err := pilot.AIProjects(ctx, s.DB, person.ID)
	if err != nil {
		return nil, err
	}
	pilotservice.AllowProjects(&who, projects)
	var names []string
	for _, p := range projects {
		if p.Mode != "off" {
			names = append(names, p.Name+" ("+p.Key+")")
		}
	}
	a := &pilotservice.Answer{Service: s.Pilot, Who: who, Sources: &pilotservice.Sources{Service: s.Pilot, Person: person}, Emit: func(any) {}}
	if a.Web, err = s.Pilot.Web(ctx); err != nil {
		return nil, err
	}
	if a.Outside, err = s.Pilot.OutsideFor(ctx, who, false, nil); err != nil {
		return nil, err
	}
	err = s.Tx(ctx, func(tx pgx.Tx) (err error) {
		if a.Chat, err = pilot.CreateAIChat(ctx, tx, pilot.CreateAIChatParams{Actor: person.ID}); err != nil {
			return err
		}
		return pilot.TouchAIChat(ctx, tx, pilot.TouchAIChatParams{ID: a.Chat, Title: pilotservice.ChatTitle(text)})
	})
	if err != nil {
		return nil, err
	}
	// Suggestions need their card, which the service does not have. The person can go on in kam.
	a.History = []assistant.Message{assistant.Question(text, c.today(ctx, person.ID), person.Name, names, nil, assistant.InSlack()+a.Web.Context()+a.Outside.Context(), nil)}
	return func(ctx context.Context) {
		ctx, cancel := context.WithTimeout(ctx, pilotservice.AnswerTimeout)
		defer cancel()
		defer a.Outside.Close()
		err := a.Once(ctx, c.kind)
		late, done := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer done()
		answer := chat.Answer{Chat: a.Chat, Text: a.Final}
		if err != nil {
			answer.Text, answer.Failed = pilotservice.WhyNoAnswer(err, c.kind), true
			// Without an answer, the chat would only be an empty entry in the person's list.
			if _, err := pilot.DeleteAIChat(late, s.DB, pilot.DeleteAIChatParams{ID: a.Chat, Actor: person.ID}); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				log.Print("The chat of a failed answer could not be deleted")
			}
		}
		deliver(late, answer)
	}, nil
}

// today is now in the person's own time zone, the day their overdue work is counted on.
func (c chatCore) today(ctx context.Context, person uuid.UUID) time.Time {
	zone, _ := accounts.MyTimeZone(ctx, c.s.DB, person)
	return assistant.InZone(time.Now(), zone)
}

func (c chatCore) CountPilot(ctx context.Context, tx pgx.Tx, topics, names []string) error {
	return c.queries(tx).CountPilot(ctx, queries.CountPilotParams{Topics: topics, Names: names})
}

// KeepUnclear keeps a message that has nothing like a password in it.
func (c chatCore) KeepUnclear(ctx context.Context, tx pgx.Tx, text string) error {
	if text == "" || support.ScrubSecrets(text) != text {
		return nil
	}
	return c.queries(tx).KeepUnclearMessage(ctx, text)
}
