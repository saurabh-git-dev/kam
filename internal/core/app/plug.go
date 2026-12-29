package app

import (
	"context"
	"crypto/cipher"

	"kam/internal/contracts/provider"
)

// Plug is what this kam hands the provider p: its store, its secrets, its addresses, the core of each of its
// points that has one, and the host services it uses.
func (s *App) Plug(p provider.Provider) *provider.Plug {
	plug := s.plug(p.Kind())
	for _, point := range p.About().Points {
		if core, ok := s.Cores[point]; ok {
			plug.Cores = append(plug.Cores, core(p.Kind()))
		}
	}
	s.handHosts(plug, p.About())
	return plug
}

// PlugOn is the Plug that the service of a point hands the provider of kind there, with own, the point's core. The
// cores of the provider's other points come from Cores, and its host services from Hosts. A kind that no provider
// registered on the point gets own alone.
func (s *App) PlugOn(point, kind string, own any) *provider.Plug {
	plug := s.plug(kind)
	plug.Cores = []any{own}
	p, ok := provider.Lookup(point, kind)
	if !ok {
		return plug
	}
	for _, other := range p.About().Points {
		if core, ok := s.Cores[other]; ok && other != point {
			plug.Cores = append(plug.Cores, core(kind))
		}
	}
	s.handHosts(plug, p.About())
	return plug
}

func (s *App) handHosts(plug *provider.Plug, about provider.About) {
	for _, name := range about.Uses {
		if service, ok := s.Hosts[name]; ok {
			plug.Cores = append(plug.Cores, service(plug.Kind))
		}
	}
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
	return &provider.Plug{
		Kind: kind, DB: db, Secrets: secrets{s.IntegrationCipher}, SealScope: SealScope, Origin: s.Origin,
		Env:      env,
		Note:     func(ctx context.Context, doing string, err error) { s.NoteError(ctx, kind, doing, err) },
		Announce: func(ctx context.Context, project string) { s.Announce(ctx, ProjectChannel{Key: project}) },
	}
}

type secrets struct{ aead cipher.AEAD }

func (k secrets) Seal(plain, scope []byte) []byte { return k.aead.Seal(nil, nil, plain, scope) }

func (k secrets) Open(sealed, scope []byte) ([]byte, error) {
	return k.aead.Open(nil, nil, sealed, scope)
}
