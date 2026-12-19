package outside

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"kam/internal/platform/product"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// Signing in to a service as one person. The service says where its sign-in is, and kam registers itself there when
// an admin did not give it an ID.

// Problem is safe to show to the person.
type Problem string

func (p Problem) Error() string { return string(p) }

// App is what kam is called at the sign-in of a service.
type App struct {
	// Issuer is empty for an app that an admin typed in.
	Issuer, ID, Secret string
}

// Way is what an admin said about the sign-in. All of it can be empty.
type Way struct {
	App App
	// Scopes replace what the service asks for.
	Scopes []string
	// AuthURL and TokenURL are for a service that does not describe its sign-in.
	AuthURL, TokenURL string
	// Document is the public address where kam describes itself, if it has one.
	Document string
	// Headers go with the requests to the service itself.
	Headers []Header
}

// Pending is a sign-in that has started.
type Pending struct {
	App                               App
	Verifier, TokenURL, AuthURL       string
	Resource, Redirect, Issuer, Style string
	// Names says that the service promised to name itself when it sends the person back.
	Names bool
}

// Account is a finished sign-in.
type Account struct {
	App             App
	TokenURL, Style string
	Token           oauth2.Token
}

// Begin finds out how to sign in and returns the address to send the person to.
func Begin(ctx context.Context, address string, way Way, redirect, state string) (string, Pending, error) {
	p := Pending{App: way.App, Redirect: redirect, Resource: address, Verifier: oauth2.GenerateVerifier()}
	client, _ := Service{URL: address, Headers: way.Headers}.client(ctx)
	if way.AuthURL != "" {
		if p.App.ID == "" {
			return "", p, Problem("This service needs the client ID of an app that is registered there.")
		}
		// Older sign-ins can refuse a resource that they do not know, so none is named.
		p.AuthURL, p.TokenURL, p.Resource, p.Style = way.AuthURL, way.TokenURL, "", "any"
		return p.address(state, way.Scopes), p, nil
	}
	about, scopes, err := describe(ctx, client, address)
	if err != nil {
		return "", p, err
	}
	if len(about.AuthorizationServers) == 0 {
		return "", p, Problem("This service does not say where to sign in.")
	}
	p.Resource, p.Issuer = about.Resource, about.AuthorizationServers[0]
	server, err := auth.GetAuthServerMetadata(ctx, p.Issuer, client)
	if err != nil || server == nil {
		return "", p, Problem("The sign-in of this service could not be reached.")
	}
	if !slices.Contains(server.CodeChallengeMethodsSupported, "S256") {
		return "", p, Problem("The sign-in of this service is not safe enough. It does not support PKCE.")
	}
	u, err := url.Parse(server.AuthorizationEndpoint)
	if err != nil || u.Scheme != "https" && u.Scheme != "http" || u.Hostname() == "" {
		return "", p, Problem("The sign-in of this service does not describe itself correctly.")
	}
	methods := server.TokenEndpointAuthMethodsSupported
	known := p.App.ID != "" && (p.App.Issuer == "" || p.App.Issuer == p.Issuer)
	if !known && server.RegistrationEndpoint == "" && server.ClientIDMetadataDocumentSupported && way.Document != "" {
		// The service reads the description of kam itself, so there is nothing to register.
		p.App, known = App{Issuer: p.Issuer, ID: way.Document}, true
	}
	if !known {
		if server.RegistrationEndpoint == "" {
			return "", p, Problem("This service needs an app that is registered there. Enter the client ID of that app in the settings of this service. The return address is " + redirect)
		}
		method := "none"
		if len(methods) > 0 && !slices.Contains(methods, "none") {
			method = methods[0]
		}
		made, err := oauthex.RegisterClient(ctx, server.RegistrationEndpoint, &oauthex.ClientRegistrationMetadata{ClientName: product.Name, RedirectURIs: []string{redirect}, TokenEndpointAuthMethod: method,
			GrantTypes: []string{"authorization_code", "refresh_token"}, ResponseTypes: []string{"code"}}, client)
		if err != nil || made.ClientID == "" {
			return "", p, Problem("This service did not accept " + product.Name + " as an app.")
		}
		p.App = App{Issuer: p.Issuer, ID: made.ClientID, Secret: made.ClientSecret}
	}
	if p.App.Secret != "" && (len(methods) == 0 || slices.Contains(methods, "client_secret_basic")) {
		p.Style = "header"
	}
	if len(way.Scopes) > 0 {
		scopes = way.Scopes
	} else if slices.Contains(server.ScopesSupported, "offline_access") && !slices.Contains(scopes, "offline_access") {
		scopes = append(scopes, "offline_access")
	}
	p.TokenURL, p.AuthURL, p.Names = server.TokenEndpoint, server.AuthorizationEndpoint, server.AuthorizationResponseIssParameterSupported
	return p.address(state, scopes), p, nil
}

func (p Pending) address(state string, scopes []string) string {
	config := p.config()
	config.Scopes = scopes
	return config.AuthCodeURL(state, p.options(oauth2.S256ChallengeOption(p.Verifier))...)
}

func (p Pending) options(first oauth2.AuthCodeOption) []oauth2.AuthCodeOption {
	if p.Resource == "" {
		return []oauth2.AuthCodeOption{first}
	}
	return []oauth2.AuthCodeOption{first, oauth2.SetAuthURLParam("resource", p.Resource)}
}

// ClientDocument is what kam says about itself to services that read it from a public address: OAuth client
// metadata (RFC 7591), used as its client ID.
type ClientDocument struct {
	ClientID                string   `json:"client_id"`
	ClientName              string   `json:"client_name"`
	GrantTypes              []string `json:"grant_types"`
	RedirectURIs            []string `json:"redirect_uris"`
	ResponseTypes           []string `json:"response_types"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method"`
}

// Document is what kam says about itself to services that read it from a public address.
func Document(address, redirect string) ClientDocument {
	return ClientDocument{ClientID: address, ClientName: product.Name, GrantTypes: []string{"authorization_code", "refresh_token"}, RedirectURIs: []string{redirect},
		ResponseTypes: []string{"code"}, TokenEndpointAuthMethod: "none"}
}

// AppToken signs kam in as itself, without a person.
func AppToken(ctx context.Context, address string, way Way) (oauth2.Token, error) {
	client, _ := Service{URL: address, Headers: way.Headers}.client(ctx)
	config := clientcredentials.Config{ClientID: way.App.ID, ClientSecret: way.App.Secret, TokenURL: way.TokenURL, Scopes: way.Scopes}
	if config.TokenURL == "" {
		about, scopes, err := describe(ctx, client, address)
		if err != nil {
			return oauth2.Token{}, err
		}
		if len(about.AuthorizationServers) == 0 {
			return oauth2.Token{}, Problem("This service does not say where to sign in.")
		}
		server, err := auth.GetAuthServerMetadata(ctx, about.AuthorizationServers[0], client)
		if err != nil || server == nil {
			return oauth2.Token{}, Problem("The sign-in of this service could not be reached.")
		}
		config.TokenURL, config.EndpointParams = server.TokenEndpoint, url.Values{"resource": {about.Resource}}
		if len(config.Scopes) == 0 {
			config.Scopes = scopes
		}
	}
	token, err := config.Token(context.WithValue(ctx, oauth2.HTTPClient, client))
	if err != nil {
		var refused *oauth2.RetrieveError
		if errors.As(err, &refused) && refused.Response != nil && refused.Response.StatusCode < 500 {
			return oauth2.Token{}, ErrSignIn
		}
		return oauth2.Token{}, errors.New("the service gave no token")
	}
	if !strings.EqualFold(token.Type(), "Bearer") {
		return oauth2.Token{}, errors.New("the service uses a kind of token that " + product.Name + " does not know")
	}
	return *token, nil
}

// describe asks the service without a sign-in, and reads where its refusal points to.
func describe(ctx context.Context, client *http.Client, address string) (*oauthex.ProtectedResourceMetadata, []string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, address, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	res, err := client.Do(req)
	if err != nil {
		return nil, nil, Problem("This service could not be reached.")
	}
	res.Body.Close()
	u, _ := url.Parse(address)
	origin := u.Scheme + "://" + u.Host
	const wellKnown = "/.well-known/oauth-protected-resource"
	// The places are tried in this order. Each must be about the service itself.
	type place struct{ at, about string }
	var places []place
	var scopes []string
	challenges, _ := oauthex.ParseWWWAuthenticate(res.Header.Values("WWW-Authenticate"))
	for _, one := range challenges {
		if one.Scheme != "bearer" {
			continue
		}
		scopes = strings.Fields(one.Params["scope"])
		if at := one.Params["resource_metadata"]; at != "" {
			places = append(places, place{at, address}, place{at, origin}, place{at, origin + "/"})
		}
	}
	places = append(places, place{origin + wellKnown + strings.TrimSuffix(u.EscapedPath(), "/"), address}, place{origin + wellKnown, origin}, place{origin + wellKnown, origin + "/"})
	for _, one := range places {
		about, err := oauthex.GetProtectedResourceMetadata(ctx, one.at, one.about, client)
		if err != nil || about == nil {
			continue
		}
		if len(scopes) == 0 {
			scopes = slices.Clone(about.ScopesSupported)
		}
		return about, scopes, nil
	}
	return nil, nil, Problem("This service does not say how to sign in.")
}

func (p Pending) config() oauth2.Config {
	return config(p.App, p.AuthURL, p.TokenURL, p.Style, p.Redirect)
}

func config(app App, authURL, tokenURL, style, redirect string) oauth2.Config {
	way := oauth2.AuthStyleInParams
	switch style {
	case "header":
		way = oauth2.AuthStyleInHeader
	case "any":
		way = oauth2.AuthStyleAutoDetect
	}
	return oauth2.Config{ClientID: app.ID, ClientSecret: app.Secret, RedirectURL: redirect, Endpoint: oauth2.Endpoint{AuthURL: authURL, TokenURL: tokenURL, AuthStyle: way}}
}

// Finish exchanges the code. issuer is what the service said about itself on the way back.
func (p Pending) Finish(ctx context.Context, address, code, issuer string) (Account, error) {
	if p.Issuer != "" && issuer != p.Issuer && (issuer != "" || p.Names) {
		return Account{}, errors.New("another service answered")
	}
	client, _ := Service{URL: address}.client(ctx)
	config := p.config()
	token, err := config.Exchange(context.WithValue(ctx, oauth2.HTTPClient, client), code, p.options(oauth2.VerifierOption(p.Verifier))...)
	if err != nil {
		// The error can hold what the service answered, so it is not passed on.
		return Account{}, errors.New("the code was not accepted")
	}
	if !strings.EqualFold(token.Type(), "Bearer") {
		return Account{}, errors.New("the service uses a kind of token that " + product.Name + " does not know")
	}
	return Account{App: p.App, TokenURL: p.TokenURL, Style: p.Style, Token: *token}, nil
}

// Fresh reports whether the token still works for a whole answer.
func (a Account) Fresh() bool {
	return a.Token.AccessToken != "" && (a.Token.Expiry.IsZero() || time.Until(a.Token.Expiry) > 5*time.Minute)
}

// Renew gets a new token. It returns ErrSignIn when the person has to sign in again.
func (a Account) Renew(ctx context.Context, address string) (Account, error) {
	if a.Token.RefreshToken == "" {
		if a.Token.Valid() {
			return a, nil
		}
		return a, ErrSignIn
	}
	client, _ := Service{URL: address}.client(ctx)
	config := config(a.App, "", a.TokenURL, a.Style, "")
	old := a.Token
	old.Expiry = time.Now().Add(-time.Minute)
	token, err := config.TokenSource(context.WithValue(ctx, oauth2.HTTPClient, client), &old).Token()
	if err != nil {
		var refused *oauth2.RetrieveError
		if errors.As(err, &refused) && refused.Response != nil && refused.Response.StatusCode < 500 {
			return a, ErrSignIn
		}
		return a, errors.New("the sign-in could not be renewed")
	}
	a.Token = *token
	return a, nil
}

// Pack turns one of these into what is stored, sealed by the caller.
func Pack(value any) []byte {
	raw, _ := json.Marshal(value)
	return raw
}
