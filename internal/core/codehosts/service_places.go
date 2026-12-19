package codehosts

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"kam/internal/contracts/codehost"
	"kam/internal/core/app"
	"kam/internal/core/codehosts/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Place is one host of the workspace as projects, previews and Pilot see it: one reached through an app, or one an admin
// connected. Features ask for a place by its key and never ask which one it is.
type Place interface {
	// Key names the place among the hosts of a project's repositories and of items' links: the host's ID.
	Key() string
	ID() uuid.UUID
	// Name is what the workspace calls the host; Kind its kind, and KindName what people call the kind.
	Name() string
	Kind() string
	KindName() string
	// ReadLink reads a web address of this host.
	ReadLink(typed string) (codehost.Link, bool)
	// Linked says whether the person has linked an account of their own here.
	Linked(ctx context.Context, person app.Person) (bool, error)
	// Repositories lists what the person's own account can open here. With addable, it also says which a project can
	// add, which can take more calls to the host. ErrNoAccount when the person has no account that works.
	Repositories(ctx context.Context, person app.Person, addable bool) ([]RepositoryChoice, error)
	// Reader reads code as the person, or is nil when they have no account that works here.
	Reader(ctx context.Context, person app.Person) (codehost.Code, error)
	// add saves a repository that the person can open to a project, with what the host needs first.
	add(ctx context.Context, params queries.AddProjectRepositoryParams, choice RepositoryChoice) error
	// dropped tidies up after the last project let go of a repository. hookLeft says that the host kept its webhook.
	dropped(ctx context.Context, id int64) (hookLeft bool, err error)
}

// Places are the hosts of the workspace: those reached through an app while it is installed, then every connected
// host.
func (s Service) Places(ctx context.Context) ([]Place, error) {
	var found []Place
	apps, err := s.Queries.AppHosts(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range apps {
		place, err := s.appPlace(ctx, row)
		switch {
		case err == nil:
			found = append(found, place)
		case !errors.Is(err, ErrNotInstalled) && !errors.Is(err, pgx.ErrNoRows):
			return nil, err
		}
	}
	rows, err := s.Queries.CodeHosts(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		found = append(found, connectedPlace{s, row})
	}
	return found, nil
}

// HostKey is the key of a host: its ID. A host reached through an app can also be named by its kind, as the API named
// GitHub before it had a row of its own (ATL-253).
func (s Service) HostKey(ctx context.Context, key string) (string, error) {
	if _, err := uuid.Parse(key); err == nil || key == "" {
		return key, nil
	}
	id, err := s.Queries.AppHost(ctx, key)
	if errors.Is(err, pgx.ErrNoRows) {
		return key, nil
	}
	return id.String(), err
}

// Place finds a host of the workspace by its key. pgx.ErrNoRows when there is none; ErrNotInstalled for a host reached
// through an app that is not installed.
func (s Service) Place(ctx context.Context, key string) (Place, error) {
	key, err := s.HostKey(ctx, key)
	if err != nil {
		return nil, err
	}
	id, err := uuid.Parse(key)
	if err != nil {
		return nil, pgx.ErrNoRows
	}
	row, err := s.Queries.CodeHost(ctx, id)
	if err == nil {
		return connectedPlace{s, row}, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	apps, err := s.Queries.AppHosts(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range apps {
		if row.ID == id {
			return s.appPlace(ctx, row)
		}
	}
	return nil, pgx.ErrNoRows
}

// appPlace is a host reached through an app while the app is installed: pgx.ErrNoRows when its integration is not in
// the build, ErrNotInstalled without an installation.
func (s Service) appPlace(ctx context.Context, row queries.CodeHost) (Place, error) {
	host, ok := s.appHost(row)
	if !ok {
		return nil, pgx.ErrNoRows
	}
	installation, err := host.Reach.Installation(ctx)
	if err != nil {
		return nil, err
	}
	return appPlace{s, host, installation}, nil
}

// appPlace is a host reached through the workspace's app: people read with their own account what the app's active
// installation reaches.
type appPlace struct {
	s            Service
	host         AppHost
	installation int64
}

func (p appPlace) Key() string      { return p.host.Key() }
func (p appPlace) ID() uuid.UUID    { return p.host.Row.ID }
func (p appPlace) Name() string     { return p.host.Row.Name }
func (p appPlace) Kind() string     { return p.host.Row.Kind }
func (p appPlace) KindName() string { return codehost.Name(p.host.Row.Kind) }

func (p appPlace) ReadLink(typed string) (codehost.Link, bool) {
	return codehost.ReadLink(p.host.Row.Kind, p.host.Row.Address, typed)
}

func (p appPlace) Linked(ctx context.Context, person app.Person) (bool, error) {
	return p.host.Reach.Linked(ctx, person.ID)
}

// Repositories lists the repositories of the app's active installation that the person's own account can open.
func (p appPlace) Repositories(ctx context.Context, person app.Person, _ bool) ([]RepositoryChoice, error) {
	ctx, cancel := CodeHostContext(ctx)
	defer cancel()
	account, err := p.host.Reach.As(ctx, person.ID)
	if errors.Is(err, codehost.ErrUnlinked) {
		return nil, ErrNoAccount
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoAccount, err)
	}
	seen, err := account.Installed(ctx, p.installation)
	if errors.Is(err, codehost.ErrSignIn) {
		return nil, ErrNoAccount
	}
	if err != nil {
		return nil, err
	}
	found := []RepositoryChoice{}
	for _, repo := range seen {
		found = append(found, RepositoryChoice{ID: repo.ID, Name: repo.Path, Addable: true})
	}
	return found, nil
}

func (p appPlace) Reader(ctx context.Context, person app.Person) (codehost.Code, error) {
	ctx, cancel := CodeHostContext(ctx)
	defer cancel()
	account, err := p.host.Reach.As(ctx, person.ID)
	if err != nil {
		// Not linked, or the host ended it.
		return nil, nil
	}
	return account, nil
}

func (p appPlace) add(ctx context.Context, params queries.AddProjectRepositoryParams, _ RepositoryChoice) error {
	params.InstallationID = &p.installation
	_, err := p.s.Queries.AddProjectRepository(ctx, params)
	return err
}

// The app's installation is not the project's to change.
func (appPlace) dropped(context.Context, int64) (bool, error) { return false, nil }

// connectedPlace is a host that an admin connected with an account of the host; people link their own accounts.
type connectedPlace struct {
	s   Service
	row queries.CodeHost
}

func (c connectedPlace) Key() string      { return c.row.ID.String() }
func (c connectedPlace) ID() uuid.UUID    { return c.row.ID }
func (c connectedPlace) Name() string     { return c.row.Name }
func (c connectedPlace) Kind() string     { return c.row.Kind }
func (c connectedPlace) KindName() string { return codehost.Name(c.row.Kind) }

func (c connectedPlace) ReadLink(typed string) (codehost.Link, bool) {
	return codehost.ReadLink(c.row.Kind, c.row.Address, typed)
}

func (c connectedPlace) Linked(ctx context.Context, person app.Person) (bool, error) {
	accounts, err := c.s.Queries.CodeHostAccounts(ctx, person.ID)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(accounts, func(one queries.CodeHostAccountsRow) bool { return one.HostID == c.row.ID }), nil
}

func (c connectedPlace) Repositories(ctx context.Context, person app.Person, addable bool) ([]RepositoryChoice, error) {
	return c.s.connectedPersonRepositories(ctx, person, c.row, addable)
}

func (c connectedPlace) Reader(ctx context.Context, person app.Person) (codehost.Code, error) {
	own, err := c.s.personHost(ctx, person, c.row)
	if errors.Is(err, ErrNoAccount) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return own.(codehost.Code), nil
}

func (c connectedPlace) add(ctx context.Context, params queries.AddProjectRepositoryParams, choice RepositoryChoice) error {
	return c.s.addConnectedRepository(ctx, params, c.row, choice)
}

func (c connectedPlace) dropped(ctx context.Context, id int64) (bool, error) {
	return c.s.ForgetCodeHostRepository(ctx, c.row.ID, id)
}
