package codehosts

import (
	"context"
	"errors"

	"kam/internal/contracts/points/codehost"
	"kam/internal/contracts/provider"
	"kam/internal/core/codehosts/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// A host reached through an app, such as GitHub through its App, is a code host with its own row, but no admin connects
// it: its integration keeps the app, people's own accounts there and its webhook. What it links to items is kept here,
// with every other host's, under the host's ID.

type AppHost struct {
	Row   queries.CodeHost
	Reach codehost.Reach
	Pages codehost.Host
}

func (h AppHost) Key() string { return h.Row.ID.String() }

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

// Plug is what this kam hands the code-host provider of kind, with codehost.Core.
func (s Service) Plug(kind string) *provider.Plug {
	return s.PlugOn(codehost.Families.Name, kind, s.Core(kind))
}

// Core is what codehost.Core answers the code-host provider of kind.
func (s Service) Core(kind string) any { return appCore{s, kind} }

type appCore struct {
	s    Service
	kind string
}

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

func (c appCore) SetPersonLogin(ctx context.Context, tx pgx.Tx, person uuid.UUID, login string) error {
	return c.s.Queries.WithTx(tx).UpsertCodeHostPerson(ctx, queries.UpsertCodeHostPersonParams{Site: c.kind, PersonID: person, Login: login})
}

func (c appCore) RemovePersonLogin(ctx context.Context, tx pgx.Tx, person uuid.UUID) error {
	return c.s.Queries.WithTx(tx).DeleteCodeHostPerson(ctx, queries.DeleteCodeHostPersonParams{Site: c.kind, PersonID: person})
}

func (c appCore) RemoveAllLogins(ctx context.Context, tx pgx.Tx) error {
	return c.s.Queries.WithTx(tx).DeleteCodeHostPeople(ctx, c.kind)
}

// SetSite names the site as the kind's family does, such as GitHub.
func (c appCore) SetSite(ctx context.Context, tx pgx.Tx, installation int64, address string) error {
	name := c.kind
	if family, ok := codehost.Lookup(c.kind); ok {
		for _, kind := range family.Kinds {
			if kind.ID == c.kind {
				name = kind.Name
			}
		}
	}
	var installed *int64
	if installation > 0 {
		installed = &installation
	}
	return c.s.Queries.WithTx(tx).UpsertCodeHostSite(ctx, queries.UpsertCodeHostSiteParams{Kind: c.kind, Name: name, InstallationID: installed, Address: address})
}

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
