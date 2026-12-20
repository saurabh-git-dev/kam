package oauth

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/url"
	"slices"
	"strings"

	"kam/internal/core/access"
	"kam/internal/core/accounts/queries"
	"kam/internal/core/app"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/jackc/pgx/v5"
)

// The page where a person approves an app, and the list of what they approved.

// Authorization is what an app asks a person for.
type Authorization struct {
	App       queries.OAuthAppRow
	Redirect  string
	Challenge string
	State     string
	// Agent means that the access is only for MCP.
	Agent bool
	// Can is what the person can choose from: what the app asks for that they have, on the allow-list.
	Can []string
}

// Shown is a problem to show on the page. It must not go back to the app, because the app or the address is not known.
type Shown string

func (e Shown) Error() string { return string(e) }

// SentBack goes back to the app, in the form of the standard.
type SentBack struct{ Code, About string }

func (e SentBack) Error() string { return e.Code }

func (s Service) ReadAuthorization(ctx context.Context, query url.Values, person app.Person) (a Authorization, err error) {
	for name, values := range query {
		if len(values) > 1 && name != "resource" {
			return a, Shown("This link is not valid. " + name + " is there more than once.")
		}
	}
	if a.App, err = s.appToApprove(ctx, query.Get("client_id")); err != nil {
		return a, err
	}
	if a.App.Owner.Valid && a.App.Owner.Bytes != person.ID {
		return a, Shown("This app belongs to someone else, and only they can sign in with it. You can add your own under Linked Apps in your settings, if your role allows it.")
	}
	a.Redirect = query.Get("redirect_uri")
	if a.Redirect == "" && len(a.App.Redirects) == 1 {
		a.Redirect = a.App.Redirects[0]
	}
	if !slices.ContainsFunc(a.App.Redirects, func(known string) bool { return sameRedirect(known, a.Redirect) }) {
		return a, Shown(a.App.Name + " wants to send you to an address that does not belong to it. Do not go on, and tell the person who runs " + product.Name + ".")
	}
	a.State, a.Challenge = query.Get("state"), query.Get("code_challenge")
	write, known := WantsWrite(query.Get("scope"), false)
	switch {
	case query.Get("response_type") != "code":
		return a, SentBack{"unsupported_response_type", "Use response_type=code."}
	case query.Get("code_challenge_method") != "S256" || !challengeFormat.MatchString(a.Challenge):
		return a, SentBack{"invalid_request", product.Name + " needs PKCE with S256."}
	case !known:
		return a, SentBack{"invalid_scope", "Use read or write."}
	case slices.ContainsFunc(query["resource"], func(one string) bool { return !s.Ours(one) }):
		return a, SentBack{"invalid_target", product.Name + " gives tokens only for itself."}
	case query.Get("prompt") == "none":
		return a, SentBack{"interaction_required", "The person has to approve."}
	}
	// An app that describes itself is only for MCP, whatever it asks for.
	a.Agent = a.App.Kind == "address" || len(query["resource"]) > 0 && !slices.ContainsFunc(query["resource"], func(one string) bool { return one != s.Origin+MCPPath })
	if a.Agent {
		settings, err := s.Shared().InstanceSettings(ctx)
		if err != nil {
			return a, err
		}
		if problem := MCPProblem(settings.Mcp, person.Permissions); problem != "" {
			return a, Shown(problem)
		}
		a.Can = MCPRights
	} else {
		a.Can = access.OAuthGrantable
	}
	has, err := s.Has(ctx, person)
	if err != nil {
		return a, err
	}
	a.Can = Offered(a.Can, has)
	if a.App.Kind != "address" {
		a.Can = Both(a.Can, a.App.Rights)
	}
	if !write {
		a.Can = Reads(a.Can)
	}
	if len(a.Can) == 0 {
		return a, SentBack{"invalid_scope", "This app may not do what it asks for."}
	}
	return a, nil
}

func (s Service) appToApprove(ctx context.Context, id string) (queries.OAuthAppRow, error) {
	if strings.HasPrefix(id, "https://") {
		settings, err := s.Shared().InstanceSettings(ctx)
		if err != nil {
			return queries.OAuthAppRow{}, err
		}
		if !settings.Mcp {
			return queries.OAuthAppRow{}, Shown(MCPOff)
		}
		name, redirects, err := s.readApp(ctx, id)
		if err != nil {
			log.Printf("The app %q could not be read: %v", id, err)
			return queries.OAuthAppRow{}, Shown("This app does not describe itself correctly, so " + product.Name + " can’t connect it.")
		}
		return queries.OAuthAppRow{ID: id, Kind: "address", Name: name, Redirects: redirects}, nil
	}
	app, err := s.Queries.OAuthApp(ctx, queries.OAuthAppParams{ID: id, SecretHash: []byte{}})
	if errors.Is(err, pgx.ErrNoRows) || err == nil && app.Kind != "registered" {
		return app, Shown(product.Name + " does not know this app. It may have been removed.")
	}
	if err == nil && app.Stopped {
		return app, Shown(StoppedApp)
	}
	return app, err
}

// readApp reads what an app says about itself at the address that is its client ID.
func (s Service) readApp(ctx context.Context, id string) (string, []string, error) {
	address, err := url.Parse(id)
	if err != nil || len(id) > 500 || address.User != nil || strings.Contains(id, "#") || address.Path == "" || address.Path == "/" || address.JoinPath().String() != id {
		return "", nil, errors.New("the client ID is not a valid address")
	}
	body, err := s.Documents(ctx, id)
	if err != nil {
		return "", nil, err
	}
	var about struct {
		ClientID  string   `json:"client_id"`
		Name      string   `json:"client_name"`
		Redirects []string `json:"redirect_uris"`
		Method    string   `json:"token_endpoint_auth_method"`
	}
	if err := json.Unmarshal(body, &about); err != nil {
		return "", nil, err
	}
	switch {
	case about.ClientID != id:
		return "", nil, errors.New("the file is about another client ID")
	case about.Method != "" && about.Method != "none":
		return "", nil, errors.New("the app wants to prove itself in a way that " + product.Name + " does not support")
	case len(about.Redirects) == 0 || len(about.Redirects) > 20 || !ValidRedirects(about.Redirects):
		return "", nil, errors.New("the app has no valid redirect address")
	}
	if about.Name = strings.TrimSpace(about.Name); !support.ValidName(about.Name) {
		about.Name = address.Hostname()
	}
	return about.Name, about.Redirects, nil
}

func LoopbackHost(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || ip != nil && ip.IsLoopback()
}

// ValidRedirects allows web addresses, programs on the person's own computer, and the own scheme of a phone app.
func ValidRedirects(all []string) bool {
	return !slices.ContainsFunc(all, func(one string) bool {
		u, err := url.Parse(one)
		if err != nil || len(one) > 500 || u.User != nil || strings.ContainsAny(one, "#\\ \r\n\t*") {
			return true
		}
		switch u.Scheme {
		case "https":
			return u.Hostname() == ""
		case "http":
			return !LoopbackHost(u.Hostname())
		default:
			// A name with a dot, like com.example.app. That leaves out javascript: and data:.
			return !strings.Contains(u.Scheme, ".")
		}
	})
}

// sameRedirect compares exactly. Only a program on the person's own computer may use another port each time.
func sameRedirect(known, asked string) bool {
	if known == asked {
		return true
	}
	a, err := url.Parse(known)
	b, failed := url.Parse(asked)
	if err != nil || failed != nil || a.Scheme != "http" || b.Scheme != "http" || !LoopbackHost(a.Hostname()) || !ValidRedirects([]string{asked}) {
		return false
	}
	return a.Hostname() == b.Hostname() && a.EscapedPath() == b.EscapedPath() && a.RawQuery == b.RawQuery
}

// AnswerTo is the address that sends the person back to the app.
func (s Service) AnswerTo(a Authorization, values url.Values) string {
	u, _ := url.Parse(a.Redirect)
	query := u.Query()
	for name := range values {
		value := values.Get(name)
		if name == "error_description" {
			value = Described(value)
		}
		query.Set(name, value)
	}
	if a.State != "" {
		query.Set("state", a.State)
	}
	query.Set("iss", s.Origin)
	u.RawQuery = query.Encode()
	return u.String()
}

// AppHost is the site that vouches for an app which describes itself.
func AppHost(kind, id string) string {
	if u, err := url.Parse(id); err == nil && kind == "address" {
		return u.Host
	}
	return ""
}
