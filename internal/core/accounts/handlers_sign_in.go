package accounts

import (
	"cmp"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"kam/internal/contracts/auth"
	"kam/internal/core/accounts/queries"
	shared "kam/internal/core/app/queries"
	"kam/internal/core/base"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/oauth2"
	"kam/internal/platform/product"
)

func (s Handlers) cookie(c *gin.Context, name, value, path string, age int) {
	http.SetCookie(c.Writer, &http.Cookie{Name: name, Value: value, Path: path, MaxAge: age, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: strings.HasPrefix(s.Origin, "https://")})
}

func (s Handlers) SignInOptions(c *gin.Context) {
	ctx := c.Request.Context()
	settings, err := s.Shared().InstanceSettings(ctx)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	providers, err := s.Queries.EnabledProviders(ctx)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	c.JSON(200, SignInOptionsAnswer{Password: settings.PasswordLogin, Providers: providers, Reset: settings.PasswordLogin && s.Email != nil, Setup: !settings.HasRoot})
}

// attempt counts a try to sign in to an account, and returns what to forget when it succeeds. It answers the request
// itself when there were too many.
func (s Handlers) attempt(c *gin.Context, kind, account string) ([]string, bool) {
	address, _, _ := net.SplitHostPort(c.Request.RemoteAddr)
	if len(s.TrustedProxies) > 0 {
		address = c.ClientIP()
	}
	name := func(parts ...string) string {
		hash := sha256.Sum256([]byte(strings.Join(parts, "\n")))
		return hex.EncodeToString(hash[:16])
	}
	type limit struct {
		key string
		max int32
	}
	limits := []limit{{name(kind, account, address), 6}, {name(kind, account), 60}}
	if kind == "code" {
		// Only someone with the password gets here, and there are just a million codes.
		limits[1].max = 10
	}
	// Success forgets only the limits of this account. The one of the address stays, or signing in to one's own account
	// would let the address try other accounts again.
	forget := len(limits)
	// A private address is most likely a proxy that everyone comes through.
	if ip := net.ParseIP(address); ip != nil && !ip.IsPrivate() && !ip.IsLoopback() {
		limits = append(limits, limit{name("address", address), 60})
	}
	var keys []string
	for i, one := range limits {
		count, err := s.Queries.CountAttempt(c.Request.Context(), one.key)
		if err != nil {
			base.Problem(c, base.Internal, "")
			return nil, false
		}
		if count > one.max {
			base.Problem(c, base.RateLimited, "Too many attempts. Wait 15 minutes and try again.")
			return nil, false
		}
		if i < forget {
			keys = append(keys, one.key)
		}
	}
	return keys, true
}

func (s Handlers) Login(c *gin.Context) {
	var input LoginInput
	if !base.Bind(c, &input) {
		return
	}
	ctx := c.Request.Context()
	settings, err := s.Shared().InstanceSettings(ctx)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	if !settings.PasswordLogin {
		base.Problem(c, base.NotFound, "")
		return
	}
	login := strings.ToLower(strings.TrimSpace(input.Login))
	keys, ok := s.attempt(c, "person", login)
	if !ok {
		return
	}
	person, err := s.Queries.PersonByLogin(ctx, login)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		base.Problem(c, base.Internal, "")
		return
	}
	// The check runs either way, so the answer takes as long.
	if ok := CheckPassword(ctx, input.Password, person.PasswordHash); !ok || !person.PasswordAllowed {
		base.Problem(c, base.Unauthorized, "")
		return
	}
	if err := s.Queries.ForgetAttempts(ctx, keys); err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	s.afterPassword(c, person.ID)
}

// StartSignIn sends someone to a provider of this kind. A provider of another kind is not found here.
func (s Handlers) StartSignIn(kind string) gin.HandlerFunc {
	return func(c *gin.Context) { s.startSignIn(c, kind) }
}

func (s Handlers) startSignIn(c *gin.Context, kind string) {
	id, err := uuid.Parse(c.Param("provider"))
	if err != nil {
		c.Redirect(303, "/login?error=sso")
		return
	}
	row, method, err := s.Service.EnabledProvider(c.Request.Context(), id)
	if err == nil && row.Kind != kind {
		err = pgx.ErrNoRows
	}
	if err != nil {
		log.Printf("Sign-in provider %s is not available: %v", id, err)
		if !errors.Is(err, pgx.ErrNoRows) {
			s.NoteError(c.Request.Context(), "sign-in:"+id.String(), "Starting a sign-in", err)
		}
		c.Redirect(303, "/login?error=provider")
		return
	}
	flow := auth.Flow{Provider: id.String(), State: support.Token(), Nonce: support.Token(), Verifier: oauth2.GenerateVerifier()}
	s.cookie(c, product.Name+"_oidc", flow.Encode(), SignInPath(kind), 600)
	c.Redirect(302, method.Begin(flow.State, flow.Nonce, flow.Verifier))
}

// FinishSignIn is where a provider of this kind sends someone back. The cookie of the flow is only sent to the addresses of
// the kind that started it.
func (s Handlers) FinishSignIn(kind string) gin.HandlerFunc {
	return func(c *gin.Context) { s.finishSignIn(c, kind) }
}

func (s Handlers) finishSignIn(c *gin.Context, kind string) {
	value, _ := c.Cookie(product.Name + "_oidc")
	s.cookie(c, product.Name+"_oidc", "", SignInPath(kind), -1)
	flow, ok := auth.DecodeFlow(value)
	id, err := uuid.Parse(flow.Provider)
	if !ok || err != nil || subtle.ConstantTimeCompare([]byte(c.Query("state")), []byte(flow.State)) != 1 || c.Query("code") == "" {
		c.Redirect(303, "/login?error=sso")
		return
	}
	if flow.Link != "" {
		s.finishLink(c, id, flow)
		return
	}
	if flow.Prove != "" {
		s.finishSignInAgain(c, id, flow)
		return
	}
	person, from, err := s.Service.SignInWithProvider(c.Request.Context(), id, c.Query("code"), flow)
	var reason Refusal
	var pending PendingLink
	switch {
	case errors.As(err, &pending):
		// Nothing is signed in or linked: the page asks them to sign in to the account that exists first.
		s.cookie(c, pendingCookie, pending.Token, StepPath, 600)
		c.Redirect(303, "/link-account")
	case errors.As(err, &reason):
		c.Redirect(303, "/login?error="+string(reason))
	case err != nil:
		log.Printf("Sign-in with provider %s failed: %v", id, err)
		s.NoteError(c.Request.Context(), "sign-in:"+id.String(), "Signing someone in", err)
		c.Redirect(303, "/login?error=sso")
	default:
		if s.createSessionFrom(c, person, from) {
			c.Redirect(303, afterSignIn(c))
		}
	}
}

// LinkMyProvider starts adding a provider to one's own account. The browser goes to the address it answers with.
func (s Handlers) LinkMyProvider(c *gin.Context) {
	id, ok := base.SettingsID(c, "provider")
	if !ok || !s.RecentProof(c) {
		return
	}
	row, method, err := s.Service.EnabledProvider(c.Request.Context(), id)
	if err != nil {
		base.Problem(c, base.NotFound, "This provider is not available now.")
		return
	}
	flow := auth.Flow{Provider: id.String(), State: support.Token(), Nonce: support.Token(), Verifier: oauth2.GenerateVerifier(), Link: base.Me(c).ID.String()}
	s.cookie(c, product.Name+"_oidc", flow.Encode(), SignInPath(row.Kind), 600)
	c.JSON(200, LinkMyProviderAnswer{To: method.Begin(flow.State, flow.Nonce, flow.Verifier)})
}

// finishLink only links for the person who started it, only while they are still signed in, and only while their proof
// is fresh.
func (s Handlers) finishLink(c *gin.Context, id uuid.UUID, flow auth.Flow) {
	const back = "/settings/security"
	token, _ := c.Cookie(product.Name + "_access")
	me, err := s.Shared().SessionPerson(c.Request.Context(), shared.SessionPersonParams{TokenHash: support.Digest(token), Web: true})
	if err != nil || me.ID.String() != flow.Link {
		c.Redirect(303, back+"?link=session")
		return
	}
	if fresh, err := s.StepUp.Recent(c.Request.Context(), me.GrantID); err != nil || !fresh {
		c.Redirect(303, back+"?link=prove")
		return
	}
	err = s.Service.LinkProvider(c.Request.Context(), id, c.Query("code"), flow, me.ID)
	var reason Refusal
	switch {
	case errors.As(err, &reason):
		c.Redirect(303, back+"?link="+string(reason))
	case err != nil:
		log.Printf("Linking provider %s failed: %v", id, err)
		s.NoteError(c.Request.Context(), "sign-in:"+id.String(), "Linking an account", err)
		c.Redirect(303, back+"?link=failed")
	default:
		c.Redirect(303, back+"?link=done")
	}
}

// MyProviders are the sign-in providers that the account of the person is linked to.
func (s Handlers) MyProviders(c *gin.Context) {
	ctx, me := c.Request.Context(), base.Me(c).ID
	rows, err := s.Queries.MyProviders(ctx, me)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	password, err := s.Queries.PersonHasPassword(ctx, me)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	settings, err := s.Shared().InstanceSettings(ctx)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	available, err := s.Queries.ProvidersFor(ctx, me)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	allowed, err := s.Queries.PasswordAllowed(ctx, me)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	// Whether they could choose a password, which an account from a provider does not have, and what they could link.
	c.JSON(200, MyProvidersAnswer{Providers: rows, Available: available, Password: password, PasswordAllowed: allowed, PasswordLogin: settings.PasswordLogin})
}

// UnlinkMyProvider takes a provider away from the person's own account, when they keep another way to sign in.
func (s Handlers) UnlinkMyProvider(c *gin.Context) {
	provider, ok := base.SettingsID(c, "provider")
	if !ok {
		return
	}
	me := base.Me(c).ID
	if s.SettingsChangeOf(c, me, "Unlinked a sign-in provider", func(ctx context.Context, tx pgx.Tx) (string, error) {
		q := s.Queries.WithTx(tx)
		if required, err := q.ProviderRequired(ctx, queries.ProviderRequiredParams{ProviderID: provider, PersonID: me}); err != nil || required {
			return "", cmp.Or[error](err, support.Kept("Everyone has to link this provider, so it stays."))
		}
		if other, err := q.OtherWaysIn(ctx, queries.OtherWaysInParams{ProviderID: provider, PersonID: me}); err != nil || !other {
			return "", cmp.Or[error](err, support.Kept("You would have no way left to sign in. Set a password first."))
		}
		if gone, err := q.UnlinkProvider(ctx, queries.UnlinkProviderParams{ProviderID: provider, PersonID: me}); err != nil || gone == 0 {
			return "", cmp.Or[error](err, pgx.ErrNoRows)
		}
		return "", hasRoot(ctx, tx)
	}) {
		c.Status(204)
	}
}

// MyPasswordLink lets someone choose a new password, or a first one for an account that came through a provider.
func (s Handlers) MyPasswordLink(c *gin.Context) {
	if !s.RecentProof(c) {
		return
	}
	me, link := base.Me(c).ID, ""
	if s.SettingsChangeOf(c, me, "Made a password link", func(ctx context.Context, tx pgx.Tx) (_ string, err error) {
		q := s.Queries.WithTx(tx)
		settings, err := s.Shared().WithTx(tx).InstanceSettings(ctx)
		if err != nil {
			return "", err
		}
		allowed, err := q.PasswordAllowed(ctx, me)
		switch {
		case err != nil:
			return "", err
		case !allowed:
			return "", support.Kept("Your account signs in through providers only. Ask someone who manages accounts to allow a password.")
		case !settings.PasswordLogin:
			return "", support.Kept("Signing in with a password is off here.")
		}
		link, err = PasswordLink(ctx, tx, s.Origin, me, time.Hour)
		return "", err
	}) {
		c.JSON(200, MyPasswordLinkAnswer{Link: link})
	}
}

// hasRoot keeps a way in for Root.
func hasRoot(ctx context.Context, tx pgx.Tx) error {
	settings, err := shared.New(tx).InstanceSettings(ctx)
	if err == nil && !settings.HasRoot {
		err = support.Kept("Someone with the Root role has to be able to sign in. Give the role to another person first.")
	}
	return err
}

// LoginInput is what Login reads.
type LoginInput struct {
	Login    string `json:"login,omitempty" check:"max=4000"`
	Password string `json:"password,omitempty" check:"max=4000"`
}

// SignInOptionsAnswer is how people can sign in here, and whether kam still waits for its first account.
type SignInOptionsAnswer struct {
	Password  bool                          `json:"password"`
	Providers []queries.EnabledProvidersRow `json:"providers"`
	Reset     bool                          `json:"reset"`
	Setup     bool                          `json:"setup"`
}

// LinkMyProviderAnswer is the provider's page, where linking starts.
type LinkMyProviderAnswer struct {
	To string `json:"to"`
}

// MyProvidersAnswer is the providers someone linked, those they could link, and whether they have or could choose a
// password.
type MyProvidersAnswer struct {
	Available       []queries.ProvidersForRow `json:"available"`
	Password        bool                      `json:"password"`
	PasswordAllowed bool                      `json:"passwordAllowed"`
	PasswordLogin   bool                      `json:"passwordLogin"`
	Providers       []queries.MyProvidersRow  `json:"providers"`
}

// MyPasswordLinkAnswer is a link to choose a new password with, valid for an hour.
type MyPasswordLinkAnswer struct {
	Link string `json:"link"`
}
