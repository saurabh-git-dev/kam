// Package chat is the extension point of the services where people talk, such as Slack. Its provider is all of the
// service in kam: the app there, sign-in with it and people's own accounts, and kam's bot there with its commands,
// cards and replies. What it reads and changes in kam, the rules that read a message and Pilot AI, it
// asks of core through Core.
package chat

import (
	"context"

	"kam/internal/contracts/extension"
	"kam/internal/contracts/host"
	"kam/internal/contracts/provider"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Kind struct{ ID, Name string }

type Family struct {
	Kind Kind
	// FetchFile, when set, fetches one file that people asked to keep from the service, with the Plug of this kam.
	// It says whether there was one. Core runs it with its own file work, while this kam stores files.
	FetchFile func(p *provider.Plug) func(ctx context.Context) (bool, error)
	// Connected, when set, says whether the service is connected to this kam, for the settings.
	Connected func(p *provider.Plug) func(ctx context.Context) (bool, error)
	// Forget, when set, removes in tx what the service keeps of a person whose account is deleted: their account there
	// and what they had started. Core forgets the rest of them in the same transaction.
	Forget func(p *provider.Plug) func(ctx context.Context, tx pgx.Tx, person uuid.UUID) error
	// Reacted, when set, passes on a reaction made in kam to the messages of the comment in the service, when there
	// are any. Core calls it after the change is saved.
	Reacted func(p *provider.Plug) func(ctx context.Context, reaction Reaction) error
}

var Families = extension.Point[Family]{Name: "chat"}

func Lookup(kind string) (Family, bool) {
	for _, one := range Families.All() {
		if one.Kind == kind {
			return one.Impl, true
		}
	}
	return Family{}, false
}

// Core is what a chat provider asks of the core of kam, handed in provider.Plug.Cores: the provider takes it out with
// provider.CoreOf[chat.Core]. Who a person is in the service, the provider knows from its own store; core is asked
// about the person of kam.
type Core interface {
	host.People
	host.Items
	host.Edits
	host.Files
	host.Reminders
	host.Brand

	Bot

	// LeaveOutSecrets is the text without what looks like a password or key, by the rules that read a message.
	LeaveOutSecrets(text string) string
}
