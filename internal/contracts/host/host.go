// Package host is what the core of kam offers its providers, whatever extension points they join: small services,
// handed in provider.Plug.Host. What applies a person's rights is reached only through Services.As, bound to that
// person once: no call after it can name someone else, or nobody.
package host

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Services are the host services, handed to every provider in provider.Plug.Host.
type Services struct {
	People People
	Items  Items
	Files  Files
	Brand  Brand
	// ExternalConversations is for the providers of the external conversation point.
	ExternalConversations ExternalConversations
	// Bind gives the services bound to a person, as As does. Core sets it; a provider calls As.
	Bind func(person uuid.UUID) PersonServices
	// RunInTx runs a unit of work, as InTx does. Core sets it; a provider calls InTx.
	RunInTx func(ctx context.Context, fn func(Tx) error) error
}

// InTx runs fn as one unit of work of core's, in one transaction that core begins: when fn answers nil core commits it,
// and when fn answers an error or panics core rolls it back and answers that error, or panics again. A failed commit is
// answered too. What the unit changes in work items shows as made in the provider's service. Without RunInTx, as in a Plug
// that has no host services, it is ErrNoHost.
func (s Services) InTx(ctx context.Context, fn func(Tx) error) error {
	if s.RunInTx == nil {
		return ErrNoHost
	}
	return s.RunInTx(ctx, fn)
}

// Tx is one unit of work of core's, one transaction.
type Tx interface {
	// Tx is the unit's transaction, for the provider's own queries and the calls of point contracts that take one.
	Tx() pgx.Tx
	// As gives the services bound to person, the person of kam behind the request, in this unit.
	As(person uuid.UUID) PersonServicesInTx
	// People are the people of kam as this unit reads them.
	People() People
	// ExternalConversations is for the providers of the external conversation point, in this unit.
	ExternalConversations() ExternalConversationsInTx
	// InTx runs fn as a part of this unit that can fail alone: when fn answers an error or panics, only what fn did is
	// undone and the unit goes on; what fn did is undone too when the unit itself fails.
	InTx(ctx context.Context, fn func(Tx) error) error
}

// ErrNoHost is a unit of work asked of a Plug without host services.
var ErrNoHost = errors.New("no host services")

// As gives the services that act with the rights of person, the person of kam behind the request. Every call of them
// applies that person's rights, and with uuid.Nil every one is ErrNoActor. Without Bind, as in a Plug that has no host
// services, it gives none.
func (s Services) As(person uuid.UUID) PersonServices {
	if s.Bind == nil {
		return PersonServices{}
	}
	return s.Bind(person)
}

// PersonServices are the host services bound to one person, whose rights apply to each call: lookups, outside any unit of work.
type PersonServices struct {
	People    ActingPeople
	Items     ActingItems
	Reminders ActingReminders
	// ExternalConversations is for the providers of the external conversation point.
	ExternalConversations ActingExternalConversations
}

// PersonServicesInTx are the host services bound to one person in a unit of work: every lookup, which sees what the unit
// wrote, and what locks or changes, which only a unit of work can.
type PersonServicesInTx struct {
	People    ActingPeople
	Items     ActingItemsInTx
	Edits     ActingEdits
	Files     ActingFiles
	Reminders ActingRemindersInTx
	// ExternalConversations is for the providers of the external conversation point.
	ExternalConversations ActingExternalConversationsInTx
}

// ErrNoActor is any call of services bound to no person.
var ErrNoActor = errors.New("no person to act as")

// People is who the people of kam are. Every call is about the people it names, with no one's rights applied to it.
// In a unit of work, from Tx.People, each reads in the unit.
type People interface {
	// Sender is the person of kam whose account in the service the provider knows, while they are active, with
	// whether their role includes Pilot AI. It is pgx.ErrNoRows for anyone else. In a unit of work, the person stays
	// as they are until the unit ends.
	Sender(ctx context.Context, sender uuid.UUID) (Sender, error)
	ActivePeople(ctx context.Context, people []uuid.UUID) ([]PersonName, error)
	// Names are the names of people, whether or not they are active.
	Names(ctx context.Context, people []uuid.UUID) ([]PersonName, error)
	// Mentions are the Markdown that mentions each of these people in a text of the project, and tells them. Whoever may
	// not open the project has none, and must stay plain text.
	Mentions(ctx context.Context, key string, people []uuid.UUID) (map[uuid.UUID]string, error)
}

// ActingPeople is what the acting person may do.
type ActingPeople interface {
	// Can says whether the person has a right of the workspace, such as integrations.manage.
	Can(ctx context.Context, permission string) (bool, error)
	// Assignable says whether the person may give assignee work in the project, as pgx.ErrNoRows when not.
	Assignable(ctx context.Context, key string, assignee uuid.UUID) error
}

type Sender struct {
	ID     uuid.UUID
	MayAsk bool
}

// Brand is how this kam looks to the people of a service.
type Brand interface {
	// AppIcon is the picture that stands for this kam, a square PNG of 512 pixels: its logo, or the product's icon.
	AppIcon(ctx context.Context) ([]byte, error)
}
