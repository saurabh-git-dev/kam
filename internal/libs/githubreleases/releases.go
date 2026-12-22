// Package githubreleases asks GitHub's public API for the newest release of a repository. It sends no token and
// nothing but the repository's name.
package githubreleases

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// What can go wrong, each a reason people can act on.
var (
	ErrUnreachable = errors.New("GitHub could not be reached")
	ErrRateLimited = errors.New("GitHub asked to wait before asking again")
	ErrNoRelease   = errors.New("the repository has no stable release")
	ErrBadAnswer   = errors.New("GitHub's answer could not be read")
)

const (
	defaultBase = "https://api.github.com"
	timeout     = 5 * time.Second
)

type Client struct {
	// Base is the address of GitHub's API; empty is api.github.com.
	Base string
	// UserAgent names the program that asks. GitHub refuses a request without one.
	UserAgent string
	// HTTP is nil for Go's default client.
	HTTP *http.Client
}

type Release struct {
	// Version is the tag without a leading v.
	Version   string
	Published time.Time
	URL       string
}

// Latest is the highest stable release of repository ("owner/name"). Drafts, pre-releases and tags that are no version
// are skipped.
func (c Client) Latest(ctx context.Context, repository string) (Release, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	base := strings.TrimRight(c.Base, "/")
	if base == "" {
		base = defaultBase
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/repos/"+repository+"/releases?per_page=30", nil)
	if err != nil {
		return Release{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", c.UserAgent)
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return Release{}, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusNotFound:
		return Release{}, ErrNoRelease
	case res.StatusCode == http.StatusTooManyRequests || res.StatusCode == http.StatusForbidden && (res.Header.Get("X-RateLimit-Remaining") == "0" || res.Header.Get("Retry-After") != ""):
		return Release{}, ErrRateLimited
	case res.StatusCode != http.StatusOK:
		return Release{}, fmt.Errorf("%w: it answered %s", ErrUnreachable, res.Status)
	}
	var found []published
	if err := json.NewDecoder(http.MaxBytesReader(nil, res.Body, 8<<20)).Decode(&found); err != nil {
		if ctx.Err() != nil {
			return Release{}, fmt.Errorf("%w: %v", ErrUnreachable, err)
		}
		return Release{}, fmt.Errorf("%w: %v", ErrBadAnswer, err)
	}
	return pick(found)
}

type published struct {
	Tag         string    `json:"tag_name"`
	URL         string    `json:"html_url"`
	PublishedAt time.Time `json:"published_at"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
}

// offered says whether a release may be suggested: only stable ones are. A release is a pre-release when GitHub marks
// it so or when its version has a pre-release part, such as 0.5.0-beta.1.
func offered(one published, v version) bool {
	return !one.Draft && !one.Prerelease && len(v.pre) == 0
}

func pick(found []published) (Release, error) {
	var best *version
	var chosen Release
	for _, one := range found {
		v, ok := parse(one.Tag)
		if !ok || !offered(one, v) || !strings.HasPrefix(one.URL, "https://") {
			continue
		}
		if best == nil || compare(v, *best) > 0 {
			best = &v
			chosen = Release{Version: strings.TrimPrefix(strings.TrimSpace(one.Tag), "v"), Published: one.PublishedAt, URL: one.URL}
		}
	}
	if best == nil {
		return Release{}, ErrNoRelease
	}
	return chosen, nil
}
