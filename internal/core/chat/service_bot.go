package chat

import (
	"context"

	"kam/internal/contracts/assistant"
	"kam/internal/contracts/commands"
	"kam/internal/core/access"
	"kam/internal/core/chat/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (c chatCore) Asker(ctx context.Context, id uuid.UUID) (assistant.Asker, error) {
	person, err := c.s.Queries.ChatAsker(ctx, id)
	return assistant.Asker{ID: person.ID, Email: person.Email, Name: person.Name, Role: person.Role, Permissions: person.Permissions,
		MayAsk: err == nil && access.Can(person.Permissions, "ai.use")}, err
}

func (c chatCore) Assistant() assistant.Service { return c.s.Pilot }

func (c chatCore) CountUse(ctx context.Context, tx pgx.Tx, outcome string, action commands.Action) error {
	topics, names := []string{"chat:" + c.kind}, []string{outcome}
	if action != "" {
		topics, names = append(topics, "request"), append(names, string(action))
	}
	return c.queries(tx).CountPilot(ctx, queries.CountPilotParams{Topics: topics, Names: names})
}
