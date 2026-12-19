package accounts

import (
	"context"
	"encoding/json"
	"net"
	"net/url"
	"strings"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"kam/internal/core/accounts/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

func (s Service) UseMailCode(ctx context.Context, who uuid.UUID, code string) (bool, error) {
	code = PlainCode(code)
	if len(code) != 6 {
		return false, nil
	}
	count, err := s.Queries.UseMailCode(ctx, queries.UseMailCodeParams{PersonID: who, Data: support.Digest(code)})
	return count == 1, err
}

// PasskeysWork tells whether browsers allow passkeys at the address of this kam: a name, with HTTPS or on this computer.
func (s Service) PasskeysWork() bool {
	address, err := url.Parse(s.Origin)
	if err != nil || address.Hostname() == "" || net.ParseIP(address.Hostname()) != nil {
		return false
	}
	return address.Scheme == "https" || address.Hostname() == "localhost" || strings.HasSuffix(address.Hostname(), ".localhost")
}

func (s Service) PasskeyParty() (*webauthn.WebAuthn, error) {
	address, err := url.Parse(s.Origin)
	if err != nil {
		return nil, err
	}
	return webauthn.New(&webauthn.Config{RPID: address.Hostname(), RPDisplayName: product.Name, RPOrigins: []string{s.Origin}})
}

// keyOwner is a person as the passkey library wants to see them.
type keyOwner struct {
	id   uuid.UUID
	st   Steps
	Keys []webauthn.Credential
}

func (o keyOwner) WebAuthnID() []byte { return o.id[:] }

func (o keyOwner) WebAuthnName() string { return o.st.Address }

func (o keyOwner) WebAuthnDisplayName() string { return o.st.Name }

func (o keyOwner) WebAuthnCredentials() []webauthn.Credential { return o.Keys }

func (s Service) KeyOwner(ctx context.Context, who uuid.UUID, st Steps) (keyOwner, error) {
	owner := keyOwner{id: who, st: st}
	rows, err := s.Queries.Passkeys(ctx, who)
	for _, row := range rows {
		var key webauthn.Credential
		if err := json.Unmarshal(row.Credential, &key); err != nil {
			return owner, err
		}
		owner.Keys = append(owner.Keys, key)
	}
	return owner, err
}

// TakePasskey gives back the question that was asked, once.
func (s Service) TakePasskey(ctx context.Context, who uuid.UUID, kind string) (session webauthn.SessionData, err error) {
	data, err := s.Queries.TakeChallenge(ctx, queries.TakeChallengeParams{PersonID: who, Kind: kind})
	if err == nil {
		err = json.Unmarshal(data, &session)
	}
	return session, err
}
