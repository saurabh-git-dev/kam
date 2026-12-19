package accounts

import (
	"context"
	"errors"
	"log"
	"slices"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/auth"
	"kam/internal/core/base"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"kam/internal/platform/product"
)

// signInAgainWays are the providers linked to the account that can confirm it is the person by a fresh sign-in there. As
// the password, they count only without a second step. Google and GitHub let a session there through, so they cannot.
func (s Handlers) signInAgainWays(ctx context.Context, who uuid.UUID, st Steps) ([]SignInWay, error) {
	ways := []SignInWay{}
	if len(st.Usable()) > 0 {
		return ways, nil
	}
	rows, err := s.Queries.MyProviders(ctx, who)
	for _, row := range rows {
		if family, _ := auth.Lookup(row.Kind); row.Enabled && family.OpenID {
			ways = append(ways, SignInWay{ID: row.ID, Kind: row.Kind, Name: row.Name})
		}
	}
	return ways, err
}

// SignInAgain sends the person to sign in again at a provider linked to their account, to confirm that it is them. The
// browser goes to the address it answers with, and comes back to the security settings.
func (s Handlers) SignInAgain(c *gin.Context) {
	id, ok := base.SettingsID(c, "provider")
	if !ok {
		return
	}
	s.withSteps(c, func(c *gin.Context, who uuid.UUID, st Steps) {
		ctx := c.Request.Context()
		ways, err := s.signInAgainWays(ctx, who, st)
		if err != nil {
			base.Problem(c, base.Internal, "")
			return
		}
		if !slices.ContainsFunc(ways, func(way SignInWay) bool { return way.ID == id }) {
			base.Problem(c, base.NotFound, "This provider cannot confirm that it is you.")
			return
		}
		row, method, err := s.Service.EnabledProvider(ctx, id)
		again, can := auth.Again(method)
		if err != nil || !can {
			base.Problem(c, base.NotFound, "This provider cannot confirm that it is you.")
			return
		}
		flow := auth.Flow{Provider: id.String(), State: support.Token(), Nonce: support.Token(), Verifier: oauth2.GenerateVerifier(), Prove: who.String()}
		s.cookie(c, product.Name+"_oidc", flow.Encode(), SignInPath(row.Kind), 600)
		c.JSON(200, LinkMyProviderAnswer{To: again.BeginAgain(flow.State, flow.Nonce, flow.Verifier)})
	})
}

// finishSignInAgain confirms that it is the person, for the session that started it, when the provider signed in the
// identity linked to them just now.
func (s Handlers) finishSignInAgain(c *gin.Context, id uuid.UUID, flow auth.Flow) {
	const back = "/settings/security?prove="
	ctx := c.Request.Context()
	token, _ := c.Cookie(product.Name + "_access")
	me, err := s.Shared().SessionPerson(ctx, shared.SessionPersonParams{TokenHash: support.Digest(token), Web: true})
	if err != nil || me.ID.String() != flow.Prove {
		c.Redirect(303, back+"session")
		return
	}
	err = s.Service.SignedInAgain(ctx, id, c.Query("code"), flow, me.ID)
	var reason Refusal
	switch {
	case errors.As(err, &reason):
		c.Redirect(303, back+string(reason))
	case err == nil:
		err = s.StepUp.Prove(ctx, me.GrantID)
		if err == nil {
			c.Redirect(303, back+"done")
			return
		}
		fallthrough
	default:
		log.Printf("Signing in again with provider %s failed: %v", id, err)
		s.NoteError(ctx, "sign-in:"+id.String(), "Confirming that it is someone", err)
		c.Redirect(303, back+"failed")
	}
}
