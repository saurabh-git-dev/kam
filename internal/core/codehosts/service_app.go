package codehosts

import (
	"context"
	"crypto/cipher"
	"errors"

	"kam/internal/contracts/codehost"
	"kam/internal/contracts/provider"
	"kam/internal/core/app"
	"kam/internal/core/codehosts/queries"

	"github.com/jackc/pgx/v5"
)

// A host reached through an app, such as GitHub through its App, is a code host with its own row, but no admin connects
// it: its integration keeps the app, people's own accounts there and its webhook. What it links to items is kept here,
// with every other host's, under the host's ID.

// AppHost is a host reached through an app, with its way in.
type AppHost struct {
	Row   queries.CodeHost
	Reach codehost.Reach
	// Pages reads and writes the host's web addresses; it has no account.
	Pages codehost.Host
}

// Key is the host's key among the hosts of items and repositories.
func (h AppHost) Key() string { return h.Row.ID.String() }

// AppHost is the first host reached through an app whose integration is in the build. ok is false when there is none.
func (s Service) AppHost(ctx context.Context) (host AppHost, ok bool, err error) {
	rows, err := s.Queries.AppHosts(ctx)
	if err != nil {
		return AppHost{}, false, err
	}
	for _, row := range rows {
		if host, ok = s.appHost(row); ok {
			return host, true, nil
		}
	}
	return AppHost{}, false, nil
}

// appHost gives the way in to a host reached through an app, while its integration is in the build.
func (s Service) appHost(row queries.CodeHost) (AppHost, bool) {
	family, ok := codehost.Lookup(row.Kind)
	if !ok || family.Reach == nil {
		return AppHost{}, false
	}
	pages, err := codehost.Open(row.Kind, row.Address, "")
	if err != nil {
		return AppHost{}, false
	}
	return AppHost{Row: row, Reach: family.Reach(s.Plug(row.Kind)), Pages: pages}, true
}

// Plug is what this kam hands a provider of this kind. The core that a code host's provider asks for is this service.
func (s Service) Plug(kind string) *provider.Plug {
	var db provider.DB = s.DB
	if s.ProviderDB != nil {
		db = s.ProviderDB
	}
	return &provider.Plug{
		Kind: kind, DB: db, Secrets: secrets{s.IntegrationCipher}, SealScope: app.SealScope, Origin: s.Origin, Relay: s.DevRelayURL,
		Note:     func(ctx context.Context, doing string, err error) { s.NoteError(ctx, kind, doing, err) },
		Announce: func(ctx context.Context, project string) { s.Announce(ctx, app.ProjectChannel{Key: project}) },
		Core:     appCore{s},
	}
}

// secrets seals with the key of this kam.
type secrets struct{ aead cipher.AEAD }

func (k secrets) Seal(plain, scope []byte) []byte { return k.aead.Seal(nil, nil, plain, scope) }

func (k secrets) Open(sealed, scope []byte) ([]byte, error) {
	return k.aead.Open(nil, nil, sealed, scope)
}

// appCore is codehost.Core: what the provider of a host reached through an app asks of kam, about the host of its
// kind.
type appCore struct{ s Service }

// key is the key of the host of this kind that is reached through an app.
func (c appCore) key(ctx context.Context, tx pgx.Tx, kind string) (string, error) {
	id, err := c.s.Queries.WithTx(tx).AppHost(ctx, kind)
	return id.String(), err
}

func (c appCore) Record(ctx context.Context, tx pgx.Tx, kind string, repositoryID int64, subject codehost.Subject, removed bool) ([]string, error) {
	host, err := c.key(ctx, tx, kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil // No App is registered, so there is no host to keep it under.
	}
	if err != nil {
		return nil, err
	}
	return recordAppSubject(ctx, tx, host, repositoryID, subject, removed)
}

func (c appCore) EnsureBots(ctx context.Context) error { return c.s.Queries.EnsureHostBots(ctx) }

func (c appCore) ToFollow(ctx context.Context, kind string, installation int64) (bool, error) {
	id, err := c.s.Queries.AppHost(ctx, kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return c.s.Queries.RepositoriesToFollow(ctx, queries.RepositoriesToFollowParams{Host: id.String(), InstallationID: installation})
}

func (c appCore) Follow(ctx context.Context, tx pgx.Tx, kind string, installation int64, reachable []codehost.Repository) (moved, noted int64, err error) {
	host, err := c.key(ctx, tx, kind)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, err
	}
	ids, names := make([]int64, len(reachable)), make([]string, len(reachable))
	for i, repo := range reachable {
		ids[i], names[i] = repo.ID, repo.Path
	}
	result, err := c.s.Queries.WithTx(tx).FollowInstallation(ctx, queries.FollowInstallationParams{
		Host: host, InstallationID: installation, Reachable: ids, Names: names,
	})
	return result.Moved, result.Noted, err
}
