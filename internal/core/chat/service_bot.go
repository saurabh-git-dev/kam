package chat

import (
	"context"

	"kam/internal/contracts/assistant"
	"kam/internal/core/access"
	"kam/internal/core/chat/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (c chatCore) Asker(ctx context.Context, id uuid.UUID) (assistant.Asker, error) {
	person, err := c.s.Queries.ChatAsker(ctx, id)
	return assistant.Asker{ID: person.ID, Email: person.Email, Name: person.Name, Role: person.Role, Permissions: person.Permissions,
		MayAsk: err == nil && access.Can(person.Permissions, "ai.use")}, err
}

func (c chatCore) Assistant() assistant.Service { return c.s.Pilot }

func (c chatCore) CountUse(ctx context.Context, tx pgx.Tx, topics, names []string) error {
	return c.queries(tx).CountPilot(ctx, queries.CountPilotParams{Topics: topics, Names: names})
}

// KeepUnclear keeps a message that has nothing like a password in it.
func (c chatCore) KeepUnclear(ctx context.Context, tx pgx.Tx, text string) error {
	if text == "" || support.ScrubSecrets(text) != text {
		return nil
	}
	return c.queries(tx).KeepUnclearMessage(ctx, text)
}
