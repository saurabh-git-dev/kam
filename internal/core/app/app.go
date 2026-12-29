// Package app holds what the whole server shares: the database, the settings it runs with and live updates.
package app

import (
	"context"
	"net/http"

	"kam/internal/contracts/auth"
	"kam/internal/contracts/provider"
	"kam/internal/core/app/queries"
	"kam/internal/platform/email"
	"kam/internal/platform/objectstore"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	PushTransport http.RoundTripper
	// AIHTTP is the client every AI provider calls through; nil gives each a plain one. Tests put a fake here.
	AIHTTP *http.Client
	// Email sends every kind of mail in place of the saved email settings. Only tests set it.
	Email             email.Sender
	IntegrationCipher *SecretKey
	// ProviderEnv gives a provider the reader of its own settings in the environment; nil reads none.
	ProviderEnv func(kind string) func(name string) string
	DB          *pgxpool.Pool
	Attachments *objectstore.S3
	Events      *ProjectEvents
	// Keys are the API keys checked a moment ago. StartLiveUpdates clears them when the database says a key changed.
	Keys *KeyCache
	// SharedDB is the database that Shared reads. Nil uses DB; a test hands its own.
	SharedDB queries.DBTX
	// ProviderDB is the database that the stores of providers use. Nil uses DB; a test hands its own.
	ProviderDB provider.DB
	// Cores are what each extension point with a core hands its providers, by point, such as codehost.Core for the
	// kind of a code host. services.New sets them; Plug hands a provider those of its points.
	Cores map[string]func(kind string) any
	// Hosts are the host services of contracts/host, by the name a provider gives in About().Uses, each for the
	// provider of kind. services.New sets them; Plug hands a provider those it names.
	Hosts map[string]func(kind string) any
	// TrustedProxies are the addresses that may say where a request came from.
	TrustedProxies []string
	Methods        *auth.Methods
	Documents      func(context.Context, string) ([]byte, error)
	Origin         string
	// ReleasesAPI is where the newest release is asked; empty is GitHub's API. Tests point it at a stand-in.
	ReleasesAPI string
	// ReleaseCheckOff keeps the server from ever asking for a newer release.
	ReleaseCheckOff bool
	// PolicyReportOnly sends the Content-Security-Policy so that a browser reports what it breaks without blocking it.
	PolicyReportOnly bool
}

// Shared are the queries on what the whole instance shares: its settings and name, the history of changes, the
// errors of integrations and the state of background work. Everything else belongs to an area's own queries.
func (s *App) Shared() *queries.Queries {
	if s.SharedDB != nil {
		return queries.New(s.SharedDB)
	}
	return queries.New(s.DB)
}

// Tx runs work in one transaction. An area takes its own queries into it with WithTx(tx).
func (s *App) Tx(ctx context.Context, work func(pgx.Tx) error) error {
	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if err := work(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// SealScope is in the context of secrets that kam seals. kam once had workspaces, and the only one was named
// default; secrets sealed then carry the name, so new ones carry it too and every secret opens with the same text.
const SealScope = "default"
