// Package openid signs people in with OpenID Connect. It is no provider itself: the families oidc and google use it.
package openid

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"kam/internal/contracts/auth"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type method struct {
	oauth    oauth2.Config
	provider *oidc.Provider
	path     []string
	hooks    Hooks
	// endSession is where people sign out at the provider, if it says so in its description.
	endSession string
	// introspection is where the provider tells whether a token is still good.
	introspection string
}

// Hooks are what a family changes in OpenID Connect.
type Hooks struct {
	// Begin adds to the address people are sent to.
	Begin []oauth2.AuthCodeOption
	// auth.Identity checks and completes who someone is, with the claims of their ID token.
	Identity func(who auth.Identity, claim func(string) string) (auth.Identity, error)
	// SignInAgain lets the provider sign people in again when they are signed in there already.
	SignInAgain bool
}

// again is a method of a provider that can sign people in again.
type again struct{ method }

// Open reads the provider's public description and prepares sign-in with it.
func Open(ctx context.Context, config auth.Config, hooks Hooks) (auth.Method, error) {
	path, err := auth.RolesPath(config.RolesPath)
	if err != nil {
		return nil, err
	}
	// The library keeps this context for later key requests, so it must not end with the request.
	ctx = oidc.ClientContext(context.WithoutCancel(ctx), auth.Client())
	provider, err := oidc.NewProvider(ctx, config.Issuer)
	if err != nil {
		return nil, err
	}
	scopes := strings.Fields(config.Scopes)
	var described struct {
		EndSession    string `json:"end_session_endpoint"`
		Introspection string `json:"introspection_endpoint"`
	}
	_ = provider.Claims(&described)
	m := method{endSession: described.EndSession, introspection: described.Introspection,
		oauth:    oauth2.Config{ClientID: config.ClientID, ClientSecret: config.ClientSecret, Endpoint: provider.Endpoint(), RedirectURL: config.RedirectURL, Scopes: scopes},
		provider: provider, path: path, hooks: hooks,
	}
	if hooks.SignInAgain {
		return again{m}, nil
	}
	return m, nil
}

func (m method) Begin(state, nonce, verifier string) string {
	options := []oauth2.AuthCodeOption{oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("nonce", nonce)}
	options = append(options, m.hooks.Begin...)
	return m.oauth.AuthCodeURL(state, options...)
}

// BeginAgain asks the provider to sign the person in again now, and to say when they did.
func (m again) BeginAgain(state, nonce, verifier string) string {
	return m.oauth.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("nonce", nonce),
		oauth2.SetAuthURLParam("prompt", "login"), oauth2.SetAuthURLParam("max_age", "0"))
}

func (m method) Finish(ctx context.Context, code, nonce, verifier string) (auth.Identity, error) {
	ctx = oidc.ClientContext(ctx, auth.Client())
	token, err := m.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return auth.Identity{}, err
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok {
		return auth.Identity{}, errors.New("the provider sent no ID token")
	}
	id, err := m.provider.Verifier(&oidc.Config{ClientID: m.oauth.ClientID}).Verify(ctx, raw)
	if err != nil {
		return auth.Identity{}, err
	}
	if id.Nonce != nonce || id.Subject == "" {
		return auth.Identity{}, errors.New("the ID token does not belong to this sign-in")
	}
	return m.identity(ctx, token, raw, id)
}

// identity reads who someone is from a checked ID token, and asks for more where the token leaves it out.
func (m method) identity(ctx context.Context, token *oauth2.Token, raw string, id *oidc.IDToken) (auth.Identity, error) {
	var claims map[string]any
	if err := id.Claims(&claims); err != nil {
		return auth.Identity{}, err
	}
	roles := auth.RolesAt(claims, m.path)
	// Some providers give these only on request.
	if (len(m.path) > 0 && len(roles) == 0 || claims["email"] == nil) && m.provider.UserInfoEndpoint() != "" {
		info, err := m.provider.UserInfo(ctx, oauth2.StaticTokenSource(token))
		if err != nil {
			return auth.Identity{}, err
		}
		if info.Subject != id.Subject {
			return auth.Identity{}, errors.New("the provider answered about someone else")
		}
		var more map[string]any
		if err := info.Claims(&more); err != nil {
			return auth.Identity{}, err
		}
		if len(roles) == 0 {
			roles = auth.RolesAt(more, m.path)
		}
		// The address and whether it was checked have to come from the same answer.
		if claims["email"] == nil {
			claims["email"], claims["email_verified"] = more["email"], more["email_verified"]
		}
		if claims["name"] == nil {
			claims["name"] = more["name"]
		}
	}
	text := func(key string) string { value, _ := claims[key].(string); return strings.TrimSpace(value) }
	// Some providers send this as text.
	verified := claims["email_verified"] == true || claims["email_verified"] == "true"
	who := auth.Identity{Issuer: id.Issuer, Subject: id.Subject, Name: text("name"), Email: strings.ToLower(text("email")), EmailVerified: verified, Roles: roles}
	who.Account, who.Session, who.IDToken, who.RefreshToken = cmp.Or(text("preferred_username"), who.Email, who.Name), text("sid"), raw, token.RefreshToken
	if at, ok := claims["auth_time"].(float64); ok && at > 0 {
		who.SignedInAt = time.Unix(int64(at), 0)
	}
	if m.hooks.Identity != nil {
		return m.hooks.Identity(who, text)
	}
	return who, nil
}

func (m method) EndSession(back, idToken string) string {
	if m.endSession == "" {
		return ""
	}
	address, err := url.Parse(m.endSession)
	if err != nil {
		return ""
	}
	query := address.Query()
	query.Set("client_id", m.oauth.ClientID)
	query.Set("post_logout_redirect_uri", back)
	if idToken != "" {
		query.Set("id_token_hint", idToken)
	}
	address.RawQuery = query.Encode()
	return address.String()
}

func (m method) Refresh(ctx context.Context, refreshToken string) (string, *auth.Identity, error) {
	ctx = oidc.ClientContext(ctx, auth.Client())
	token, err := m.oauth.TokenSource(ctx, &oauth2.Token{RefreshToken: refreshToken, Expiry: time.Unix(1, 0)}).Token()
	var refused *oauth2.RetrieveError
	if errors.As(err, &refused) && refused.ErrorCode == "invalid_grant" {
		return "", nil, auth.ErrSessionEnded
	}
	if err != nil {
		return "", nil, err
	}
	next := token.RefreshToken
	if next == refreshToken {
		next = ""
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok || raw == "" {
		return next, nil, nil
	}
	// A renewed ID token has no nonce to compare. Its subject is compared with the account later.
	id, err := m.provider.Verifier(&oidc.Config{ClientID: m.oauth.ClientID}).Verify(ctx, raw)
	if err != nil {
		return next, nil, err
	}
	who, err := m.identity(ctx, token, raw, id)
	if err != nil {
		return next, nil, err
	}
	return next, &who, nil
}

func (m method) Active(ctx context.Context, refreshToken string) (bool, error) {
	if m.introspection == "" {
		return true, nil
	}
	form := url.Values{"token": {refreshToken}, "token_type_hint": {"refresh_token"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.introspection, strings.NewReader(form.Encode()))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(url.QueryEscape(m.oauth.ClientID), url.QueryEscape(m.oauth.ClientSecret))
	res, err := auth.Client().Do(req)
	if err != nil {
		return false, err
	}
	defer res.Body.Close()
	var answer struct {
		Active bool `json:"active"`
	}
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("the provider answered %s", res.Status)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&answer); err != nil {
		return false, err
	}
	return answer.Active, nil
}

// backChannelLogout is the event of a logout token, as in OpenID Connect Back-Channel Logout.
const backChannelLogout = "http://schemas.openid.net/event/backchannel-logout"

func (m method) LogoutToken(ctx context.Context, raw string) (string, string, error) {
	ctx = oidc.ClientContext(ctx, auth.Client())
	token, err := m.provider.Verifier(&oidc.Config{ClientID: m.oauth.ClientID}).Verify(ctx, raw)
	if err != nil {
		return "", "", err
	}
	var claims struct {
		Session string                     `json:"sid"`
		Events  map[string]json.RawMessage `json:"events"`
		Nonce   *string                    `json:"nonce"`
	}
	if err := token.Claims(&claims); err != nil {
		return "", "", err
	}
	// A nonce would mean an ID token that someone sent here instead.
	if _, ok := claims.Events[backChannelLogout]; !ok || claims.Nonce != nil || token.Subject == "" && claims.Session == "" {
		return "", "", errors.New("this is not a logout token")
	}
	return token.Subject, claims.Session, nil
}
