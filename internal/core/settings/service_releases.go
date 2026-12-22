package settings

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"kam/internal/core/app"
	"kam/internal/libs/githubreleases"
	"kam/internal/platform/product"
)

// How long an answer is kept before GitHub is asked again.
const (
	releaseKept       = 7 * 24 * time.Hour
	releaseFailedKept = 24 * time.Hour
)

// Releases looks for a newer release of the product on GitHub when Root asks, and keeps the answer in memory, so a
// restart asks again. It never looks by itself, and never downloads or installs anything.
type Releases struct {
	client githubreleases.Client
	// Off is KAM_RELEASE_CHECK=off: GitHub is never asked.
	Off bool
	// mu is held across a check, so requests that come together ask GitHub once.
	mu    sync.Mutex
	cache releaseCache
}

type releaseCache struct {
	// Version is empty until a release was found. A failed check keeps the one found before.
	Version, URL         string
	Published, CheckedAt time.Time
	Failure              string
}

func NewReleases(a *app.App) *Releases {
	return &Releases{client: githubreleases.Client{Base: a.ReleasesAPI, UserAgent: product.Name}, Off: a.ReleaseCheckOff}
}

// ReleaseState is a copy of what the cache holds, read under the lock.
type ReleaseState struct {
	Latest    *githubreleases.Release
	CheckedAt time.Time
	Failure   string
}

// Why the last check failed.
const (
	releaseUnreachable = "unreachable"
	releaseRateLimited = "rate-limited"
	releaseNone        = "no-release"
	releaseBadAnswer   = "bad-answer"
)

var releaseFailures = map[string]string{
	releaseUnreachable: "GitHub could not be reached.",
	releaseRateLimited: "GitHub asked to wait before asking again.",
	releaseNone:        "GitHub has no stable release of " + product.Name + " yet.",
	releaseBadAnswer:   "GitHub's answer could not be read.",
}

// State is what the last check found, after asking GitHub when nothing is known yet or the answer is old: a week, or
// a day after a failed check.
func (r *Releases) State(ctx context.Context) ReleaseState {
	if r.Off {
		return ReleaseState{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	kept := releaseKept
	if r.cache.Failure != "" {
		kept = releaseFailedKept
	}
	if r.cache.CheckedAt.IsZero() || time.Since(r.cache.CheckedAt) >= kept {
		r.ask(ctx)
	}
	return r.read()
}

// Check asks GitHub now, whatever is kept, unless the check is switched off.
func (r *Releases) Check(ctx context.Context) ReleaseState {
	if r.Off {
		return ReleaseState{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ask(ctx)
	return r.read()
}

func (r *Releases) read() ReleaseState {
	state := ReleaseState{CheckedAt: r.cache.CheckedAt, Failure: r.cache.Failure}
	if r.cache.Version != "" {
		state.Latest = &githubreleases.Release{Version: r.cache.Version, URL: r.cache.URL, Published: r.cache.Published}
	}
	return state
}

// ask stores what GitHub answered; GitHub out of reach is an answer to show, not an error. The check goes on when the
// one who asked leaves, since others may wait for it; the helper's own timeout ends it.
func (r *Releases) ask(ctx context.Context) {
	found, err := r.client.Latest(context.WithoutCancel(ctx), product.Repository)
	r.cache.CheckedAt = time.Now()
	if err == nil {
		r.cache.Version, r.cache.URL, r.cache.Published, r.cache.Failure = found.Version, found.URL, found.Published, ""
		return
	}
	log.Printf("Looking for a newer release: %v", err)
	r.cache.Failure = releaseUnreachable
	switch {
	case errors.Is(err, githubreleases.ErrRateLimited):
		r.cache.Failure = releaseRateLimited
	case errors.Is(err, githubreleases.ErrNoRelease):
		r.cache.Failure = releaseNone
	case errors.Is(err, githubreleases.ErrBadAnswer):
		r.cache.Failure = releaseBadAnswer
	}
}
