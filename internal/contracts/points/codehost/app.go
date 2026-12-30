package codehost

import (
	"context"
	"errors"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrNotInstalled = errors.New("the app of the host is not installed")
	ErrUnlinked     = errors.New("no account of this person is linked")
)

// AppAccess is a host as one kam reaches it through an app: people read with their own accounts what the app's
// installation reaches.
type AppAccess interface {
	Installation(ctx context.Context) (int64, error)
	Linked(ctx context.Context, person uuid.UUID) (bool, error)
	// As opens the host with the person's own account: ErrUnlinked when they linked none, another error when it no
	// longer works.
	As(ctx context.Context, person uuid.UUID) (PersonAccess, error)
}

type PersonAccess interface {
	Reader
	// Installed lists the repositories of the installation that the account can open. ErrSignIn when the host no
	// longer takes the account.
	Installed(ctx context.Context, installation int64) ([]Repository, error)
	// Names are the names of the repositories that the account can open. verified is false when the host did not
	// answer for at least one of them.
	Names(ctx context.Context, ids []int64) (names map[int64]string, verified bool)
	// Fetch reads an issue or a pull request as the account sees it now; an issue address can lead to a pull request.
	// ErrSignIn when the host no longer takes the account, ErrHidden when it is not there or not for this account.
	Fetch(ctx context.Context, path, kind string, number int64) (repositoryID int64, subject Subject, err error)
	RefFinder
}

// Core is what the provider of a host reached through an app asks of the core of kam, handed in Plug.Core. kind is
// the provider's own: core keeps what it sends under the host of that kind. A transaction given is the
// provider's own, so its changes and these commit together.
type Core interface {
	// Record keeps an issue or a pull request that the host sent, or forgets one that is removed, and links the items
	// that it mentions. It returns the keys of the projects whose items changed.
	Record(ctx context.Context, tx pgx.Tx, kind string, repositoryID int64, subject Subject, removed bool) ([]string, error)
	EnsureBots(ctx context.Context) error
	// ToFollow says whether repositories of projects at the host are under another installation than this one, noted as
	// unreachable, or without a name yet.
	ToFollow(ctx context.Context, kind string, installation int64) (bool, error)
	// Follow moves the repositories of projects at the host to the installation, with the names it gives. Those it
	// cannot reach are noted as unreachable, and those it reaches again are connected again.
	Follow(ctx context.Context, tx pgx.Tx, kind string, installation int64, reachable []Repository) (moved, noted int64, err error)
	// SetPersonLogin records, in tx, the person's login at the app's site.
	SetPersonLogin(ctx context.Context, tx pgx.Tx, person uuid.UUID, login string) error
	// RemovePersonLogin removes, in tx, the person's login at the app's site.
	RemovePersonLogin(ctx context.Context, tx pgx.Tx, person uuid.UUID) error
	// RemoveAllLogins removes, in tx, every login at the app's site.
	RemoveAllLogins(ctx context.Context, tx pgx.Tx) error
	// SetSite records, in tx, the app's site: its address and the installation kam reaches it through, 0 for none.
	SetSite(ctx context.Context, tx pgx.Tx, installation int64, address string) error
}

// Visible gives the names of the repositories that look finds, each asked once, a few at a time. verified is false
// when look had no answer for at least one of them.
func Visible(ids []int64, look func(id int64) (name string, answered bool)) (names map[int64]string, verified bool) {
	names, verified = make(map[int64]string), true
	checked := make(map[int64]bool)
	var mu sync.Mutex
	var wait sync.WaitGroup
	slots := make(chan struct{}, 4)
	for _, id := range ids {
		if checked[id] {
			continue
		}
		checked[id] = true
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			name, answered := look(id)
			mu.Lock()
			defer mu.Unlock()
			if name != "" && answered {
				names[id] = name
			}
			verified = verified && answered
		})
	}
	wait.Wait()
	return names, verified
}
