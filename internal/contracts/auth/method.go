package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// A Method sends someone away to prove who they are, and reads the answer they come back with.
// Each family of internal/signin opens its own.
type Method interface {
	Begin(state, nonce, verifier string) string
	Finish(ctx context.Context, code, nonce, verifier string) (Identity, error)
}

// SignInAgain is a method that can make the person sign in again at the provider, even with a session there. Google and
// GitHub cannot: they let a session there through and do not say when it started.
type SignInAgain interface {
	BeginAgain(state, nonce, verifier string) string
}

// Identity is what a method says about someone. Issuer and Subject together never change for a person.
type Identity struct {
	Issuer, Subject string
	Name, Email     string
	// Account is what the person is called at the provider, such as a login, to tell which account is linked.
	Account       string
	EmailVerified bool
	// EmailWeak means that the provider checked the address once, but does not know who has it now.
	EmailWeak bool
	Roles     []string
	// Session is the provider's own session (sid), when it says which. Signing out there ends it here as well.
	Session string
	// IDToken is the token as the provider signed it, which it takes back when kam signs someone out there.
	IDToken string
	// RefreshToken renews the provider's session, for sessions that follow it.
	RefreshToken string
	// SignedInAt is when the person last signed in at the provider (auth_time), zero when it does not say.
	SignedInAt time.Time
}

// ErrSessionEnded means that the provider's session is over: it timed out, or someone ended it.
var ErrSessionEnded = errors.New("the session at the provider ended")

// Follow is what a provider of OpenID Connect offers for keeping a session in step with its own.
type Follow interface {
	// Refresh renews the provider's session with a refresh token, and gives the new refresh token, empty when the provider
	// keeps the old one, and who the new ID token says the person is now, nil when the provider sent none.
	Refresh(ctx context.Context, refreshToken string) (newRefreshToken string, who *Identity, err error)
	// Active asks whether the session of a refresh token is still on, without renewing it. A provider that cannot tell says yes.
	Active(ctx context.Context, refreshToken string) (bool, error)
}

// SignOut is what a provider of OpenID Connect may offer for signing out.
type SignOut interface {
	// EndSession is where a browser goes to sign out at the provider and come back to back, or "" when it has no such address.
	// With the ID token of the session the provider needs no question.
	EndSession(back, idToken string) string
	// LogoutToken checks a token that the provider sent to end sessions, and says whose and which session.
	LogoutToken(ctx context.Context, raw string) (subject, session string, err error)
}

// ErrNotFrom means that someone is not from one of the places that may sign in.
var ErrNotFrom = errors.New("the account is not from an allowed domain or organization")

// ErrClient means that the provider does not know the client ID or the secret.
var ErrClient = errors.New("the client ID or the secret is not right")

// Config describes one provider. RolesPath says where in the claims the roles are, and can be empty. OnlyFrom are the domains
// at Google or the organizations at GitHub that people have to be from, separated by spaces.
type Config struct {
	Kind, OnlyFrom string

	Issuer, ClientID, ClientSecret, RedirectURL, Scopes, RolesPath string
}

// Transport is replaced in tests. Nil uses the default one.
var Transport http.RoundTripper

// Client is how providers call out. Tests replace Transport.
func Client() *http.Client {
	return &http.Client{Timeout: 10 * time.Second, Transport: Transport}
}

// Open prepares sign-in with a provider of any family.
func Open(ctx context.Context, config Config) (Method, error) {
	family, ok := Lookup(config.Kind)
	if !ok {
		return nil, fmt.Errorf("no sign-in provider is of the kind %q", config.Kind)
	}
	return family.Open(ctx, config)
}

// Again gives the method's way to sign the person in again, when it has one.
func Again(m Method) (SignInAgain, bool) {
	again, ok := m.(SignInAgain)
	return again, ok
}

// Issuer checks the address of a provider. Only a provider on this computer may go without encryption.
func Issuer(raw string) error {
	address, err := url.Parse(raw)
	if err != nil || address.Host == "" || address.User != nil || address.RawQuery != "" || address.Fragment != "" {
		return errors.New("the issuer must be a web address without a query")
	}
	host := address.Hostname()
	if address.Scheme != "https" && (address.Scheme != "http" || host != "localhost" && host != "127.0.0.1" && host != "::1" && !strings.HasSuffix(host, ".localhost")) {
		return errors.New("the issuer must start with https://")
	}
	return nil
}

// RolesPath reads a path such as realm_access.roles. A name that has dots itself goes in quotes: "https://x.example/roles".
func RolesPath(raw string) ([]string, error) {
	raw = strings.TrimPrefix(strings.TrimSpace(raw), "$.")
	if raw == "" {
		return nil, nil
	}
	var path []string
	for rest := raw; ; {
		var part string
		if strings.HasPrefix(rest, `"`) {
			end := strings.Index(rest[1:], `"`)
			if end < 0 {
				return nil, fmt.Errorf("a quote is missing in %s", raw)
			}
			part, rest = rest[1:end+1], rest[end+2:]
		} else {
			end := strings.IndexByte(rest, '.')
			if end < 0 {
				end = len(rest)
			}
			part, rest = rest[:end], rest[end:]
		}
		if part == "" {
			return nil, fmt.Errorf("a name is missing in %s", raw)
		}
		path = append(path, part)
		if rest == "" {
			return path, nil
		}
		if rest[0] != '.' {
			return nil, fmt.Errorf("names in %s must be separated by dots", raw)
		}
		rest = rest[1:]
	}
}

// CheckRolesPath says what is wrong with a path.
func CheckRolesPath(raw string) error { _, err := RolesPath(raw); return err }

// RolesAt reads the roles at a path of the claims.
func RolesAt(claims map[string]any, path []string) []string {
	if len(path) == 0 {
		return nil
	}
	var at any = claims
	for _, name := range path {
		group, ok := at.(map[string]any)
		if !ok {
			return nil
		}
		at = group[name]
	}
	switch value := at.(type) {
	case string:
		return []string{value}
	case []any:
		var roles []string
		for _, one := range value {
			if role, ok := one.(string); ok {
				roles = append(roles, role)
			}
		}
		return roles
	}
	return nil
}

// Methods remembers providers, so their public description is not read for every sign-in.
type Methods struct {
	mu    sync.Mutex
	known map[string]keptMethod
}

type keptMethod struct {
	config Config
	method Method
	at     time.Time
}

// Get returns the method for a provider. It is read again after an hour, or when its settings change.
func (m *Methods) Get(ctx context.Context, key string, config Config) (Method, error) {
	m.mu.Lock()
	kept, ok := m.known[key]
	m.mu.Unlock()
	if ok && kept.config == config && time.Since(kept.at) < time.Hour {
		return kept.method, nil
	}
	method, err := Open(ctx, config)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.known == nil {
		m.known = map[string]keptMethod{}
	}
	m.known[key] = keptMethod{config, method, time.Now()}
	return method, nil
}

// Flow is what a sign-in needs between leaving and coming back.
// Flow is kept in a cookie during a sign-in. Link is the person who adds the provider to their account, when they are signed in.
// Flow is a sign-in on its way through a provider. Link is the person who adds the provider to their account, and Prove
// the person who signs in again there to confirm that it is them.
type Flow struct{ Provider, State, Nonce, Verifier, Link, Prove string }

func (f Flow) Encode() string {
	raw, _ := json.Marshal(f)
	return url.QueryEscape(string(raw))
}

func DecodeFlow(value string) (Flow, bool) {
	var f Flow
	raw, err := url.QueryUnescape(value)
	if err != nil || json.Unmarshal([]byte(raw), &f) != nil || f.State == "" || f.Nonce == "" || f.Verifier == "" {
		return Flow{}, false
	}
	return f, true
}
