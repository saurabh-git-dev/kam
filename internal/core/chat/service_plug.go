package chat

import (
	"context"
	"crypto/cipher"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/chat"
	"kam/internal/contracts/provider"
	"kam/internal/core/app"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Plug is what this kam hands a chat provider of this kind. The core that it asks for is this service.
func (s Service) Plug(kind string) *provider.Plug {
	var db provider.DB = s.DB
	if s.ProviderDB != nil {
		db = s.ProviderDB
	}
	return &provider.Plug{
		Kind: kind, DB: db, Secrets: secrets{s.IntegrationCipher}, SealScope: app.SealScope, Origin: s.Origin, Relay: s.DevRelayURL,
		Note:     func(ctx context.Context, doing string, err error) { s.NoteError(ctx, kind, doing, err) },
		Announce: func(ctx context.Context, project string) { s.Announce(ctx, app.ProjectChannel{Key: project}) },
		Core:     chatCore{s, kind},
	}
}

// Connected says whether a chat service is connected to this kam: its provider says so.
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

// secrets seals with the key of this kam.
type secrets struct{ aead cipher.AEAD }

func (k secrets) Seal(plain, scope []byte) []byte { return k.aead.Seal(nil, nil, plain, scope) }

func (k secrets) Open(sealed, scope []byte) ([]byte, error) {
	return k.aead.Open(nil, nil, sealed, scope)
}

// chatCore is chat.Core: what the provider of a chat service of this kind asks of kam.
type chatCore struct {
	s    Service
	kind string
}

// Addresses are where the service reaches this kam. Sign-in and installing come back to the callback origin when one
// is set, and commands, interactions and events go through it when they are relayed.
func (c chatCore) Addresses() chat.Addresses {
	at := chat.Addresses{CallbackOrigin: c.s.SlackSignInCallbackOrigin, CommandOrigin: c.s.Origin, InteractionOrigin: c.s.Origin}
	if at.CallbackOrigin == "" {
		at.CallbackOrigin = c.s.Origin
	}
	if c.s.SlackCommandRelayEnabled && c.s.SlackSignInCallbackOrigin != "" {
		at.CommandOrigin = c.s.SlackSignInCallbackOrigin
	}
	if c.s.SlackInteractionRelayEnabled && c.s.SlackCommandRelayEnabled {
		at.InteractionOrigin = c.s.SlackSignInCallbackOrigin
	}
	return at
}

func (c chatCore) Can(ctx context.Context, person uuid.UUID, permission string) (bool, error) {
	return c.s.Shared().Can(ctx, shared.CanParams{PersonID: person, Permission: permission})
}
