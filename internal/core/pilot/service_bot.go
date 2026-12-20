package pilot

import (
	"context"
	"errors"
	"log"

	"kam/internal/contracts/bot"
	"kam/internal/core/app"
	"kam/internal/core/items"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Bot is Pilot as a bot: it acts for whoever mentions it, with their rights, and answers in the comments.
func (s Service) Bot() bot.Bot {
	return bot.Bot{Key: "pilot", Name: "Pilot", Mentionable: true, Access: bot.Delegated, OnMention: s.onMention, Offered: s.offered,
		Description: "Answers when someone mentions it in a comment, with the rights of whoever asked."}
}

func (s Service) onMention(ctx context.Context, m bot.Mention) {
	person := app.Person{ID: m.Asker.ID, Email: m.Asker.Email, Name: m.Asker.Name, Role: m.Asker.Role, Permissions: m.Asker.Permissions, Web: m.Asker.Web}
	s.AskPilot(ctx, person, items.ItemDetailsParams{Actor: m.Asker.ID, Key: m.Project, ItemID: m.Item}, m.Comment, m.Text)
}

func (s Service) offered(ctx context.Context, project string, asker uuid.UUID) bool {
	offered, err := s.Queries.PilotOffered(ctx, queries.PilotOfferedParams{Actor: asker, Key: project})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		log.Printf("Could not tell whether Pilot is offered: %v", err)
	}
	return offered
}
