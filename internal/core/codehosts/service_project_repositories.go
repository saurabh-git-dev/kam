package codehosts

import (
	"context"
	"errors"
	"slices"
	"strings"

	"kam/internal/contracts/points/codehost"
	"kam/internal/core/app"
	"kam/internal/core/codehosts/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The repositories of a project come from the site and the other code hosts, in one list. Someone who may manage
// the list adds only what their own account at the host can open, so nobody adds code they could not see themselves.

var (
	ErrNoAccount    = errors.New("no account of this person at the host")
	ErrNotInstalled = codehost.ErrNotInstalled
	ErrNotVisible   = errors.New("the repository is not open to this account")
	ErrNoWebhook    = errors.New("the host account may not add a webhook")
)

type RepositoryChoice struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Addable bool   `json:"addable"`
}

func (s Service) PersonRepositories(ctx context.Context, person app.Person, host string) ([]RepositoryChoice, error) {
	remote, err := s.Remote(ctx, host)
	if err != nil {
		return nil, err
	}
	return remote.Repositories(ctx, person, true)
}

// connectedPersonRepositories lists what the person's linked account at a connected host owns or works on. With
// addable, a repository can be added when the account of the host may add its webhook or a project has it already.
func (s Service) connectedPersonRepositories(ctx context.Context, person app.Person, row queries.CodeHost, addable bool) ([]RepositoryChoice, error) {
	own, err := s.personHost(ctx, person, row)
	if err != nil {
		return nil, err
	}
	ctx, cancel := CodeHostContext(ctx)
	defer cancel()
	seen, err := own.Repositories(ctx)
	if errors.Is(err, codehost.ErrSignIn) {
		return nil, ErrNoAccount
	}
	if err != nil {
		return nil, err
	}
	if !addable {
		found := make([]RepositoryChoice, 0, len(seen))
		for _, repo := range seen {
			found = append(found, RepositoryChoice{ID: repo.ID, Name: repo.Path})
		}
		return found, nil
	}
	// A webhook is added with the account of the host, so it must be an admin there, unless there is one already.
	admin, err := s.OpenCodeHost(row)
	if err != nil {
		return nil, err
	}
	setup, err := admin.Repositories(ctx)
	if err != nil {
		s.SaveIntegrationError(ctx, "host:"+row.ID.String(), "Listing the repositories", err)
	}
	hooked, err := s.Queries.CodeHostRepositories(ctx)
	if err != nil {
		return nil, err
	}
	found := make([]RepositoryChoice, 0, len(seen))
	for _, repo := range seen {
		addable := slices.ContainsFunc(setup, func(one codehost.Repository) bool { return one.ID == repo.ID && one.Admin }) ||
			slices.ContainsFunc(hooked, func(one queries.CodeHostRepositoriesRow) bool {
				return one.HostID == row.ID && one.RepositoryID == repo.ID
			})
		found = append(found, RepositoryChoice{ID: repo.ID, Name: repo.Path, Addable: addable})
	}
	return found, nil
}

func (s Service) AddProjectRepository(ctx context.Context, key string, person app.Person, host string, id int64) error {
	project, err := s.Queries.RepositoryProject(ctx, queries.RepositoryProjectParams{Key: key, Actor: person.ID})
	if err != nil {
		return err
	}
	if host, err = s.HostKey(ctx, host); err != nil {
		return err
	}
	remote, err := s.Remote(ctx, host)
	if err != nil {
		return err
	}
	visible, err := remote.Repositories(ctx, person, true)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(visible, func(one RepositoryChoice) bool { return one.ID == id })
	if i < 0 {
		return ErrNotVisible
	}
	if !visible[i].Addable {
		return ErrNoWebhook
	}
	return remote.add(ctx, queries.AddProjectRepositoryParams{ProjectID: project, Host: remote.Key(), RepositoryID: id, Name: visible[i].Name, Actor: person.ID}, visible[i])
}

// addConnectedRepository adds the webhook with the account of the host, if no project has the repository yet, and then
// the repository to the project.
func (s Service) addConnectedRepository(ctx context.Context, params queries.AddProjectRepositoryParams, row queries.CodeHost, choice RepositoryChoice) error {
	id := params.RepositoryID
	ctx, cancel := CodeHostContext(ctx)
	defer cancel()
	admin, err := s.OpenCodeHost(row)
	if err != nil {
		return err
	}
	saved, err := s.Queries.CodeHostRepository(ctx, queries.CodeHostRepositoryParams{HostID: row.ID, RepositoryID: id})
	hook, added := saved.HookID, false
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		secret, err := s.IntegrationCipher.Open(nil, nil, row.EncryptedSecret, CodeHostSecretScope(row.ID))
		if err != nil {
			return err
		}
		hook, err = admin.Watch(ctx, choice.Name, HookAddress(s.Origin, row.ID, id), RepositorySecret(secret, id))
		s.SaveIntegrationError(ctx, "host:"+row.ID.String(), "Adding a webhook", err)
		if errors.Is(err, codehost.ErrHidden) {
			return ErrNoWebhook
		}
		if err != nil {
			return err
		}
		added = true
	case err != nil:
		return err
	}
	err = s.Queries.SaveCodeHostRepository(ctx, queries.SaveCodeHostRepositoryParams{HostID: row.ID, RepositoryID: id, Name: choice.Name, HookID: hook})
	if err == nil {
		_, err = s.Queries.AddProjectRepository(ctx, params)
	}
	if err != nil && added {
		_ = admin.Unwatch(ctx, choice.Name, hook)
		_ = s.Queries.RemoveCodeHostRepository(ctx, queries.RemoveCodeHostRepositoryParams{HostID: row.ID, RepositoryID: id})
	}
	return err
}

// RemoveProjectRepository takes a repository off a project. The webhook of another host goes when no project lists the
// repository any more. hookLeft says that the host did not let kam take it away.
func (s Service) RemoveProjectRepository(ctx context.Context, key string, person app.Person, host string, id int64) (hookLeft bool, err error) {
	project, err := s.Queries.RepositoryProject(ctx, queries.RepositoryProjectParams{Key: key, Actor: person.ID})
	if err != nil {
		return false, err
	}
	if host, err = s.HostKey(ctx, host); err != nil {
		return false, err
	}
	result, err := s.Queries.RemoveProjectRepository(ctx, queries.RemoveProjectRepositoryParams{ProjectID: project, Host: host, RepositoryID: id, Actor: person.ID})
	if err != nil || result.Removed == 0 || result.Elsewhere > 0 {
		return false, err
	}
	remote, err := s.Remote(ctx, host)
	if err != nil {
		return false, nil
	}
	return remote.dropped(ctx, id)
}

func (s Service) RemoveCodeHostRepository(ctx context.Context, hostID uuid.UUID, id int64) (hookLeft bool, err error) {
	row, err := s.Queries.CodeHost(ctx, hostID)
	if err != nil {
		return false, err
	}
	which := queries.CodeHostRepositoryParams{HostID: hostID, RepositoryID: id}
	saved, err := s.Queries.CodeHostRepository(ctx, which)
	if err != nil {
		return false, err
	}
	ctx, cancel := CodeHostContext(ctx)
	defer cancel()
	admin, err := s.OpenCodeHost(row)
	gone := err == nil && Unwatch(ctx, admin, id, saved.HookID)
	return !gone, s.Queries.RemoveCodeHostRepository(ctx, queries.RemoveCodeHostRepositoryParams(which))
}

func (s Service) personHost(ctx context.Context, person app.Person, row queries.CodeHost) (codehost.Host, error) {
	id := row.ID
	accounts, err := s.Queries.CodeHostAccounts(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(accounts, func(one queries.CodeHostAccountsRow) bool { return one.HostID == id })
	if i < 0 {
		return nil, ErrNoAccount
	}
	token, err := s.IntegrationCipher.Open(nil, nil, accounts[i].EncryptedToken, CodeHostAccountScope(id, person.ID))
	if err != nil {
		return nil, ErrNoAccount
	}
	return codehost.Open(row.Kind, row.Address, strings.TrimSpace(string(token)))
}
