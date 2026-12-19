package accounts

import (
	"errors"
	"log"

	"kam/internal/core/base"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"kam/internal/platform/product"
)

// A first sign-in through a provider whose verified address belongs to an existing account waits, with a token in this
// cookie, until that account signs in (ATL-238). The cookie goes only to the sign-in addresses under StepPath.
const pendingCookie = product.Name + "_link"

// linkPending links what a pending link kept, after someone signed in in this browser. It never stops the sign-in.
func (s Handlers) linkPending(c *gin.Context, person uuid.UUID) {
	token, err := c.Cookie(pendingCookie)
	if err != nil || token == "" {
		return
	}
	s.cookie(c, pendingCookie, "", StepPath, -1)
	provider, err := s.Service.LinkPending(c.Request.Context(), token, person)
	if err != nil {
		log.Printf("A pending sign-in link could not be made: %v", err)
		return
	}
	if provider != uuid.Nil {
		c.Set("linked", provider.String())
	}
}

// afterSignIn is where a provider's sign-in lands: the account's ways to sign in when it linked a provider on the way.
func afterSignIn(c *gin.Context) string {
	if provider := c.GetString("linked"); provider != "" {
		return "/settings/security?link=joined&provider=" + provider
	}
	return "/"
}

// PendingLink says which account a provider's sign-in found, and how that account can sign in, for the page that asks them
// to sign in to it first. It shows only the ways that account has.
func (s Handlers) PendingLink(c *gin.Context) {
	ctx := c.Request.Context()
	token, _ := c.Cookie(pendingCookie)
	link, err := s.Queries.PendingLink(ctx, support.Digest(token))
	if errors.Is(err, pgx.ErrNoRows) || token == "" {
		base.Problem(c, base.NotFound, "That took too long, or it was used already. Sign in again.")
		return
	}
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	mine, err := s.Queries.MyProviders(ctx, link.PersonID)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	settings, err := s.Shared().InstanceSettings(ctx)
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	password, err := s.Queries.PersonHasPassword(ctx, link.PersonID)
	if err == nil && password {
		password, err = s.Queries.PasswordAllowed(ctx, link.PersonID)
	}
	if err != nil {
		base.Problem(c, base.Internal, "")
		return
	}
	answer := PendingLinkAnswer{Name: link.Name, Provider: link.Provider, ProviderID: link.ProviderID, Kind: link.Kind,
		Password: password && settings.PasswordLogin, Providers: []SignInWay{}}
	for _, one := range mine {
		if one.Enabled && one.ID != link.ProviderID {
			answer.Providers = append(answer.Providers, SignInWay{ID: one.ID, Kind: one.Kind, Name: one.Name})
		}
	}
	c.JSON(200, answer)
}

// CancelPendingLink is the Back of that page: the pending link goes, and nothing is signed in or linked.
func (s Handlers) CancelPendingLink(c *gin.Context) {
	if token, err := c.Cookie(pendingCookie); err == nil && token != "" {
		if _, err := s.Queries.TakePendingLink(c.Request.Context(), support.Digest(token)); err != nil && !errors.Is(err, pgx.ErrNoRows) {
			base.Problem(c, base.Internal, "")
			return
		}
	}
	s.cookie(c, pendingCookie, "", StepPath, -1)
	c.Status(204)
}

// PendingLinkAnswer is the account that a provider's verified address belongs to, the provider waiting to be linked, and
// the ways that account can sign in.
type PendingLinkAnswer struct {
	Kind       string      `json:"kind" enum:"@signin"`
	Name       string      `json:"name"`
	Password   bool        `json:"password"`
	Provider   string      `json:"provider"`
	ProviderID uuid.UUID   `json:"providerId"`
	Providers  []SignInWay `json:"providers"`
}

// SignInWay is a sign-in provider that an account is linked to.
type SignInWay struct {
	ID   uuid.UUID `json:"id"`
	Kind string    `json:"kind" enum:"@signin"`
	Name string    `json:"name"`
}
