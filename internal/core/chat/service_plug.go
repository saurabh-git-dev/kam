package chat

import (
	"context"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/host"
	"kam/internal/contracts/provider"
	"kam/internal/core/chat/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Plug is what this kam hands the chat provider of kind, with chat.Core.
func (s Service) Plug(kind string) *provider.Plug {
	return s.PlugOn(chat.Families.Name, kind, s.Core(kind))
}

// Core is what chat.Core answers the provider of kind.
func (s Service) Core(kind string) any {
	hosts := s.Host.Hosts()
	return chatCore{s: s, kind: kind, hostPeople: hosts[host.UsesPeople](kind).(host.People), Items: hosts[host.UsesItems](kind).(host.Items),
		Edits: hosts[host.UsesEdits](kind).(host.Edits), Files: hosts[host.UsesFiles](kind).(host.Files),
		Reminders: hosts[host.UsesReminders](kind).(host.Reminders), Brand: hosts[host.UsesBrand](kind).(host.Brand)}
}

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

var _ chat.Core = chatCore{}

// hostPeople is host.People under another name, because the rules have a method People.
type hostPeople = host.People

// chatCore answers the host services through core/host until the chat provider asks those itself.
type chatCore struct {
	hostPeople
	host.Items
	host.Edits
	host.Files
	host.Reminders
	host.Brand
	s    Service
	kind string
}

func (c chatCore) queries(tx pgx.Tx) *queries.Queries {
	if tx == nil {
		return c.s.Queries
	}
	return c.s.Queries.WithTx(tx)
}
