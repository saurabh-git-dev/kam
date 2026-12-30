package app

import (
	"context"
	"crypto/cipher"

	"kam/internal/contracts/host"
	"kam/internal/contracts/provider"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Plug is what this kam hands the provider p: its store, its secrets, its addresses, the host services, and the core
// of each of its points that has one.
func (s *App) Plug(p provider.Provider) *provider.Plug {
	plug := s.plug(p.Kind())
	for _, point := range p.About().Points {
		if core, ok := s.Cores[point]; ok {
			plug.Cores = append(plug.Cores, core(p.Kind()))
		}
	}
	return plug
}

// PlugOn is the Plug that the service of a point hands the provider of kind there, with own, the point's core, if it
// has one. The cores of the provider's other points come from Cores. A kind that no provider registered on the point
// gets own alone.
func (s *App) PlugOn(point, kind string, own any) *provider.Plug {
	plug := s.plug(kind)
	if own != nil {
		plug.Cores = []any{own}
	}
	p, ok := provider.Lookup(point, kind)
	if !ok {
		return plug
	}
	for _, other := range p.About().Points {
		if core, ok := s.Cores[other]; ok && other != point {
			plug.Cores = append(plug.Cores, core(kind))
		}
	}
	return plug
}

// RemovePerson asks every provider that keeps something of people to remove what it keeps of a person whose account is deleted, in tx.
func (s *App) RemovePerson(ctx context.Context, tx pgx.Tx, person uuid.UUID) error {
	for _, p := range provider.Registered() {
		if remover, ok := p.(provider.PersonRemover); ok {
			if err := remover.RemovePerson(ctx, s.Plug(p), tx, person); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *App) plug(kind string) *provider.Plug {
	var db provider.DB = s.DB
	if s.ProviderDB != nil {
		db = s.ProviderDB
	}
	env := func(string) string { return "" }
	if s.ProviderEnv != nil {
		env = s.ProviderEnv(kind)
	}
	var services host.Services
	if s.HostServices != nil {
		services = s.HostServices(kind)
	}
	return &provider.Plug{
		Kind: kind, DB: db, Secrets: secrets{s.IntegrationCipher}, SealScope: SealScope, Origin: s.Origin,
		Env:       env,
		Host:      services,
		SaveError: func(ctx context.Context, doing string, err error) { s.SaveIntegrationError(ctx, kind, doing, err) },
		Announce:  func(ctx context.Context, project string) { s.Announce(ctx, ProjectChannel{Key: project}) },
	}
}

type secrets struct{ aead cipher.AEAD }

func (k secrets) Seal(plain, scope []byte) []byte { return k.aead.Seal(nil, nil, plain, scope) }

func (k secrets) Open(sealed, scope []byte) ([]byte, error) {
	return k.aead.Open(nil, nil, sealed, scope)
}
