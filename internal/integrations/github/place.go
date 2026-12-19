package github

import (
	"context"
	"errors"
	"net/url"
	"strings"

	"github.com/jackc/pgx/v5"
)

// DefaultAddress is where GitHub is unless an admin names a GitHub Enterprise server.
const DefaultAddress = "https://github.com"

// place is one GitHub: github.com, or a GitHub Enterprise server with its pages at its address and its API below
// /api/v3.
type place struct{ web, api string }

// dotCom is github.com.
var dotCom = place{web: DefaultAddress, api: "https://api.github.com"}

// placeOf is the GitHub at an address that Address gave. Anything else is github.com.
func placeOf(address string) place {
	web, ok := Address(address)
	if !ok || web == DefaultAddress {
		return dotCom
	}
	return place{web: web, api: web + "/api/v3"}
}

// Address reads the address of a GitHub as an admin typed it, such as github.com or https://github.example.com: its
// pages over https, without a query or a slash at the end.
func Address(typed string) (string, bool) {
	typed = strings.TrimSpace(typed)
	if typed == "" {
		return DefaultAddress, true
	}
	if !strings.Contains(typed, "://") {
		typed = "https://" + typed
	}
	u, err := url.Parse(typed)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		len(typed) > 200 {
		return "", false
	}
	host := strings.ToLower(u.Host)
	if host == "github.com" || host == "www.github.com" || host == "api.github.com" {
		return DefaultAddress, true
	}
	return "https://" + host + strings.TrimRight(u.EscapedPath(), "/"), true
}

// host is the host name of its pages.
func (p place) host() string {
	u, _ := url.Parse(p.web)
	return u.Host
}

// place is the GitHub of the registered App, or github.com before one is registered.
func (h Hub) place(ctx context.Context) (place, error) {
	app, err := h.store.GetRegisteredGitHubApp(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return dotCom, nil
	}
	if err != nil {
		return place{}, err
	}
	return placeOf(app.Address), nil
}
