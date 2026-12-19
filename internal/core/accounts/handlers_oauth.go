package accounts

import (
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"kam/internal/core/base"
	"kam/internal/platform/product"

	"kam/internal/core/accounts/oauth"
	"kam/internal/core/accounts/queries"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const accessSeconds = 15 * 60

// Both cookies stay for as long as a sign-in can last. An access cookie that is too old tells that renewing may help.
const cookieSeconds = 30 * 24 * 60 * 60

func (s Handlers) webCookies(c *gin.Context, access, refresh string, age int) {
	s.cookie(c, product.Name+"_access", access, "/api", age)
	s.cookie(c, product.Name+"_session", refresh, oauth.OAuthPath, age)
	// Where the session was before there were two tokens.
	s.cookie(c, product.Name+"_session", "", "/", -1)
}

// createSession signs a person in to the web app.
func (s Handlers) createSession(c *gin.Context, id uuid.UUID) bool {
	return s.createSessionFrom(c, id, ProviderSession{})
}

// createSessionFrom signs a person in who came through a provider, which may end the session later.
func (s Handlers) createSessionFrom(c *gin.Context, id uuid.UUID, from ProviderSession) bool {
	ctx := c.Request.Context()
	var access, refresh string
	err := s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		var grant uuid.UUID
		var err error
		var noted *string
		if device := Device(c.Request.UserAgent()); device != "" {
			noted = &device
		}
		if from.Provider == uuid.Nil {
			grant, err = q.StartGrant(ctx, queries.StartGrantParams{AppID: oauth.WebApp, PersonID: id, Device: noted})
		} else {
			grant, err = q.StartProviderGrant(ctx, queries.StartProviderGrantParams{AppID: oauth.WebApp, PersonID: id, ProviderID: from.Provider, ProviderSession: from.Session, SealedIDToken: from.SealedIDToken, SealedRefreshToken: from.SealedRefreshToken, Device: noted})
		}
		if err == nil {
			access, refresh, err = oauth.NewTokens(ctx, tx, grant)
		}
		return err
	})
	if err != nil {
		log.Printf("A session could not be started: %v", err)
		base.Problem(c, base.Internal, "")
		return false
	}
	s.webCookies(c, access, refresh, cookieSeconds)
	s.linkPending(c, id)
	return true
}

// usedWithin says whether the person used the page lately: the page notes when they last clicked, typed or scrolled. Requests
// that the page makes on its own do not count.
func usedWithin(c *gin.Context, d time.Duration) bool {
	value, _ := c.Cookie(product.Name + "_used")
	at, err := strconv.ParseInt(value, 10, 64)
	return err == nil && time.Since(time.Unix(at, 0)) < d
}

// renewWeb gives the web app new cookies. A session that follows its provider's session asks the provider first.
func (s Handlers) renewWeb(c *gin.Context) bool {
	token, _ := c.Cookie(product.Name + "_session")
	err := error(nil)
	if row, found := s.Queries.RefreshToken(c.Request.Context(), queries.RefreshTokenParams{TokenHash: support.Digest(token), AppID: oauth.WebApp}); found == nil {
		if err = s.Service.FollowProvider(c.Request.Context(), row.GrantID, usedWithin(c, accessSeconds*time.Second)); errors.Is(err, ErrProviderEnded) {
			err = oauth.ErrGrant
		}
	}
	var access, refresh string
	if err == nil {
		access, refresh, _, err = s.OAuth.Renew(c.Request.Context(), oauth.WebApp, token)
	}
	switch {
	case errors.Is(err, oauth.ErrGrant):
		s.webCookies(c, "", "", -1)
		c.JSON(401, OAuthError{Error: "invalid_grant"})
	case err != nil:
		log.Printf("A session could not be renewed: %v", err)
		base.Problem(c, base.Internal, "")
	default:
		s.webCookies(c, access, refresh, cookieSeconds)
	}
	return err == nil
}

// ContinueSession renews the cookies and goes back to what the browser asked for.
func (s Handlers) ContinueSession(c *gin.Context) {
	to := c.Query("to")
	if target, err := url.Parse(to); err != nil || !strings.HasPrefix(to, "/api/") || target.Host != "" || strings.Contains(to, "\\") {
		base.Problem(c, base.BadRequest, "")
		return
	}
	if s.renewWeb(c) {
		c.Redirect(http.StatusFound, to)
	}
}

// Logout ends the web session. Someone who asks to sign out at the provider as well, where that is possible, gets the address
// to go to.
func (s Handlers) Logout(c *gin.Context) {
	var input LogoutInput
	// Anyone can call this, so the body is small or ignored.
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	_ = c.ShouldBindJSON(&input)
	var ended queries.EndWebGrantRow
	if token, err := c.Cookie(product.Name + "_session"); err == nil {
		ended, err = s.Queries.EndWebGrant(c.Request.Context(), queries.EndWebGrantParams{TokenHash: support.Digest(token), AppID: oauth.WebApp})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			base.Problem(c, base.Internal, "")
			return
		}
	}
	s.webCookies(c, "", "", -1)
	if input.Provider && ended.ProviderID != uuid.Nil {
		if to := s.Service.SignOutAddress(c.Request.Context(), ended.ProviderID, ended.SealedIDToken); to != "" {
			c.JSON(200, LogoutAnswer{To: to})
			return
		}
	}
	c.Status(204)
}

// BackChannelLogout is where a provider of OpenID Connect says that someone signed out there, with a signed logout token.
func (s Handlers) BackChannelLogout(c *gin.Context) {
	id, err := uuid.Parse(c.Param("provider"))
	if err != nil {
		base.Problem(c, base.BadRequest, "")
		return
	}
	if _, err := s.Service.EndProviderSessions(c.Request.Context(), id, c.PostForm("logout_token")); err != nil {
		log.Printf("A logout from provider %s was not taken: %v", id, err)
		base.Problem(c, base.BadRequest, "")
		return
	}
	c.Status(200)
}

// DescribeSignIn tells other apps how to get tokens.
func (s Handlers) DescribeSignIn(c *gin.Context) {
	settings, err := s.Shared().InstanceSettings(c.Request.Context())
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	base, methods := s.Origin+oauth.OAuthPath, []string{"none", "client_secret_basic", "client_secret_post"}
	c.JSON(200, DescribeSignInAnswer{Issuer: s.Origin, AuthorizationEndpoint: base + "/authorize", TokenEndpoint: base + "/token", RevocationEndpoint: base + "/revoke", ScopesSupported: []string{"read", "write"}, ResponseTypesSupported: []string{"code"}, ResponseModesSupported: []string{"query"}, GrantTypesSupported: []string{"authorization_code", "refresh_token", "client_credentials"}, CodeChallengeMethodsSupported: []string{"S256"}, TokenEndpointAuthMethodsSupported: methods, RevocationEndpointAuthMethodsSupported: methods, AuthorizationResponseIssParameterSupported: true, ClientIDMetadataDocumentSupported: settings.Mcp})
}

// DescribeResource tells other apps who gives tokens for a part of kam.
func (s Handlers) DescribeResource(path string, scopes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(200, DescribeResourceAnswer{Resource: s.Origin + path, ResourceName: product.Name, AuthorizationServers: []string{s.Origin}, ScopesSupported: scopes, BearerMethodsSupported: []string{"header"}})
	}
}

func OpenAuthorization(c *gin.Context) {
	c.Redirect(http.StatusFound, "/authorize?"+c.Request.URL.RawQuery)
}

// oauthError is an answer in the form that OAuth clients expect.
func oauthError(c *gin.Context, status int, code, about string) {
	if status == 401 && c.GetHeader("Authorization") != "" {
		c.Header("WWW-Authenticate", `Basic realm="`+product.Name+`"`)
	}
	c.JSON(status, OAuthError{Error: code, ErrorDescription: oauth.Described(about)})
}

// oauthForm reads the body, and the app that sent it.
func (s Handlers) oauthForm(c *gin.Context) (url.Values, queries.OAuthAppRow, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	var app queries.OAuthAppRow
	if err := c.Request.ParseForm(); err != nil {
		oauthError(c, 400, "invalid_request", "The body must be a form.")
		return nil, app, false
	}
	// Values in the address would end up in logs, so only the body counts.
	form := c.Request.PostForm
	for name, values := range form {
		if len(values) > 1 {
			oauthError(c, 400, "invalid_request", name+" is there more than once.")
			return nil, app, false
		}
	}
	id, secret := form.Get("client_id"), form.Get("client_secret")
	if user, password, ok := c.Request.BasicAuth(); ok {
		user, err := url.QueryUnescape(user)
		password, failed := url.QueryUnescape(password)
		if err != nil || failed != nil || secret != "" || id != "" && id != user {
			oauthError(c, 401, "invalid_client", "The app’s ID or secret is not right.")
			return nil, app, false
		}
		id, secret = user, password
	}
	app, err := s.Queries.OAuthApp(c.Request.Context(), queries.OAuthAppParams{ID: id, SecretHash: support.Digest(secret)})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		base.Problem(c, base.Internal, "")
		return nil, app, false
	}
	needed := app.HasSecret || app.Kind == "machine"
	if err != nil || needed && !app.SecretRight || !needed && secret != "" {
		oauthError(c, 401, "invalid_client", "The app’s ID or secret is not right.")
		return nil, app, false
	}
	return form, app, true
}

func (s Handlers) OAuthToken(c *gin.Context) {
	form, app, ok := s.oauthForm(c)
	if !ok {
		return
	}
	if app.Stopped {
		oauthError(c, 400, "unauthorized_client", product.Name+" does not let this app in now.")
		return
	}
	if !s.OAuth.Ours(form.Get("resource")) {
		oauthError(c, 400, "invalid_target", product.Name+" gives tokens only for itself.")
		return
	}
	ctx := c.Request.Context()
	kind := form.Get("grant_type")
	if app.Kind == "web" {
		if c.GetHeader("Origin") != s.Origin {
			base.Problem(c, base.Forbidden, "")
			return
		}
		if kind != "refresh_token" {
			oauthError(c, 400, "unauthorized_client", "The web app signs in on its own page.")
			return
		}
		if s.renewWeb(c) {
			c.JSON(200, OAuthTokenAnswer{TokenType: "Bearer", ExpiresIn: accessSeconds})
		}
		return
	}
	var access, refresh string
	var write bool
	var err error
	switch {
	case kind == "client_credentials" && app.Kind == "machine":
		var known bool
		if write, known = oauth.WantsWrite(form.Get("scope"), oauth.Writes(app.Rights)); !known || write && !oauth.Writes(app.Rights) {
			oauthError(c, 400, "invalid_scope", "This machine account does not have that access.")
			return
		}
		rights := app.Rights
		if !write {
			rights = oauth.Reads(rights)
		}
		access, err = s.OAuth.MachineToken(ctx, app.ID, rights)
	case kind == "authorization_code" && app.Kind != "machine":
		access, refresh, write, err = s.OAuth.UseCodeGrant(ctx, app, form)
	case kind == "refresh_token" && app.Kind != "machine":
		access, refresh, write, err = s.OAuth.Renew(ctx, app.ID, form.Get("refresh_token"))
	case kind == "client_credentials" || kind == "authorization_code" || kind == "refresh_token":
		oauthError(c, 400, "unauthorized_client", "This app cannot get tokens that way.")
		return
	default:
		oauthError(c, 400, "unsupported_grant_type", "Use authorization_code, refresh_token or client_credentials.")
		return
	}
	if errors.Is(err, oauth.ErrGrant) {
		oauthError(c, 400, "invalid_grant", "The code or token is not right, or it was used already.")
		return
	}
	if err != nil {
		log.Printf("A token could not be made: %v", err)
		oauthError(c, 500, "server_error", "Try again.")
		return
	}
	c.JSON(200, OAuthTokenAnswer{AccessToken: access, ExpiresIn: accessSeconds, RefreshToken: refresh, Scope: oauth.ScopeText(write), TokenType: "Bearer"})
}

// OAuthRevoke ends everything that belongs to a token. The answer is the same for a token that does not exist.
func (s Handlers) OAuthRevoke(c *gin.Context) {
	form, app, ok := s.oauthForm(c)
	if !ok {
		return
	}
	if app.Kind == "web" {
		oauthError(c, 400, "unauthorized_client", "The web app signs out on its own page.")
		return
	}
	if err := s.Queries.EndGrantOfToken(c.Request.Context(), queries.EndGrantOfTokenParams{TokenHash: support.Digest(form.Get("token")), AppID: app.ID}); err != nil {
		oauthError(c, 500, "server_error", "Try again.")
		return
	}
	c.Status(200)
}

// ContinueSessionQuery is the query that ContinueSession reads.
type ContinueSessionQuery struct {
	To string `json:"to,omitempty"`
}

// LogoutInput is what Logout reads.
type LogoutInput struct {
	Provider bool `json:"provider,omitempty"`
}

// LogoutAnswer is where to go to sign out at the provider as well.
type LogoutAnswer struct {
	To string `json:"to"`
}

// DescribeSignInAnswer is the OAuth authorization server metadata (RFC 8414).
type DescribeSignInAnswer struct {
	AuthorizationEndpoint                      string   `json:"authorization_endpoint"`
	AuthorizationResponseIssParameterSupported bool     `json:"authorization_response_iss_parameter_supported"`
	ClientIDMetadataDocumentSupported          bool     `json:"client_id_metadata_document_supported"`
	CodeChallengeMethodsSupported              []string `json:"code_challenge_methods_supported"`
	GrantTypesSupported                        []string `json:"grant_types_supported"`
	Issuer                                     string   `json:"issuer"`
	ResponseModesSupported                     []string `json:"response_modes_supported"`
	ResponseTypesSupported                     []string `json:"response_types_supported"`
	RevocationEndpoint                         string   `json:"revocation_endpoint"`
	RevocationEndpointAuthMethodsSupported     []string `json:"revocation_endpoint_auth_methods_supported"`
	ScopesSupported                            []string `json:"scopes_supported"`
	TokenEndpoint                              string   `json:"token_endpoint"`
	TokenEndpointAuthMethodsSupported          []string `json:"token_endpoint_auth_methods_supported"`
}

// DescribeResourceAnswer is the OAuth protected resource metadata (RFC 9728).
type DescribeResourceAnswer struct {
	AuthorizationServers   []string `json:"authorization_servers"`
	BearerMethodsSupported []string `json:"bearer_methods_supported"`
	Resource               string   `json:"resource"`
	ResourceName           string   `json:"resource_name"`
	ScopesSupported        []string `json:"scopes_supported"`
}

// OAuthError is an error in the form that OAuth clients expect (RFC 6749 §5.2).
type OAuthError struct {
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description,omitempty"`
}

// OAuthTokenAnswer is a new token (RFC 6749 §5.1). The web app's tokens stay in its cookies, so it gets only the type
// and how long the token lasts.
type OAuthTokenAnswer struct {
	AccessToken  string `json:"access_token,omitempty"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
	TokenType    string `json:"token_type"`
}
