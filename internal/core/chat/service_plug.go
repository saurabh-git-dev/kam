package chat

import (
	"context"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/provider"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Plug is what this kam hands the chat provider of kind, with chat.Core.
func (s Service) Plug(kind string) *provider.Plug {
	return s.PlugOn(chat.Families.Name, kind, s.Core(kind))
}

// Core is what chat.Core answers the provider of kind.
func (s Service) Core(kind string) any { return chatCore{s, kind} }

func (s Service) Connected(ctx context.Context) (bool, error) {
	for _, family := range chat.Families.All() {
		if connected := family.Impl.Connected; connected != nil {
			if yes, err := connected(s.Plug(family.Kind))(ctx); yes || err != nil {
				return yes, err
			}
		}
	}
	return false, nil
}

// ForgetPerson removes, in tx, what every chat service keeps of a person whose account is deleted. Their providers do
// it in their own stores.
func (s Service) ForgetPerson(ctx context.Context, tx pgx.Tx, person uuid.UUID) error {
	for _, family := range chat.Families.All() {
		if forget := family.Impl.Forget; forget != nil {
			if err := forget(s.Plug(family.Kind))(ctx, tx, person); err != nil {
				return err
			}
		}
	}
	return nil
}

type chatCore struct {
	s    Service
	kind string
}

func (c chatCore) Can(ctx context.Context, person uuid.UUID, permission string) (bool, error) {
	return c.s.Shared().Can(ctx, shared.CanParams{PersonID: person, Permission: permission})
}
