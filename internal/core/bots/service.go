// Package bots is the bots of kam: which there are, which an admin has on, and who hears a mention. What each bot is
// comes from its description in code (contracts/points/bot); this area never asks which bot it is.
package bots

import (
	"context"
	"log"
	"regexp"

	"kam/internal/contracts/points/bot"
	"kam/internal/core/app"
	"kam/internal/core/bots/queries"

	"github.com/google/uuid"
)

type Service struct {
	*app.App
	Queries *queries.Queries
	kinds   []bot.Bot
}

// NewService takes core's own bots, such as Pilot; those of integrations come from their extension point.
func NewService(a *app.App, own ...bot.Bot) Service {
	return Service{App: a, Queries: queries.New(a.DB), kinds: append(own, bot.Registered()...)}
}

func (s Service) Kinds() []bot.Bot { return s.kinds }

func (s Service) Described(key string) (bot.Bot, bool) {
	for _, one := range s.kinds {
		if one.Key == key {
			return one, true
		}
	}
	return bot.Bot{}, false
}

var mentioned = regexp.MustCompile(`\]\(person:([0-9a-f-]{36})\)`)

// Mentioned tells each bot that is on and can be mentioned that a comment mentions it. It never fails the comment,
// which is saved already.
func (s Service) Mentioned(ctx context.Context, person app.Person, project string, item uuid.UUID, comment int64, text string) {
	var people []uuid.UUID
	for _, match := range mentioned.FindAllStringSubmatch(text, -1) {
		if id, err := uuid.Parse(match[1]); err == nil {
			people = append(people, id)
		}
	}
	if len(people) == 0 {
		return
	}
	rows, err := s.Queries.MentionedBots(ctx, people)
	if err != nil {
		log.Printf("Could not read the bots that a comment mentions: %v", err)
		return
	}
	asker := bot.Asker{ID: person.ID, Email: person.Email, Name: person.Name, Role: person.Role, Permissions: person.Permissions, Web: person.Web}
	for _, row := range rows {
		if kind, ok := s.Described(row.Key); ok && kind.Mentionable && kind.OnMention != nil {
			kind.OnMention(ctx, bot.Mention{Bot: row.PersonID, Asker: asker, Project: project, Item: item, Comment: comment, Text: text})
		}
	}
}
