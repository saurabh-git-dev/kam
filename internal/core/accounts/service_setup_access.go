package accounts

import (
	"context"
	"crypto/subtle"
	"log"
	"strings"
	"time"

	"kam/internal/core/accounts/queries"
	shared "kam/internal/core/app/queries"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/jackc/pgx/v5"
)

// setupMinutes is how long a new kam may be set up without a code after a start.
const setupMinutes = 30

// What setting up asks for.
const (
	setupClosed = "closed"
	setupOpen   = "open"
	setupCode   = "code"
	setupLocked = "locked"
)

type setupAccess struct {
	Access string
	Until  time.Time
	// Fresh is a kam that never had an account.
	Fresh bool
	code  []byte
}

// offerSetup opens a new kam for a while: whoever starts a server and opens it first is the one who sets it up. One that
// has accounts and lost its Root holds data already, so that one asks for a code that only the server's log has.
func (s Service) offerSetup(ctx context.Context) error {
	state, err := s.Queries.SetupState(ctx)
	if err != nil {
		return err
	}
	if state.Fresh {
		log.Printf("This %s is new. Open %s/setup within %d minutes: the first account made there gets the Root role.", product.Name, s.Origin, setupMinutes)
		return s.Queries.OpenSetup(ctx, setupMinutes)
	}
	// Every start makes a new code, so an old log is of no use.
	code := support.Token()
	if err := s.Queries.SetSetupCode(ctx, support.Digest(code)); err != nil {
		return err
	}
	log.Printf("Nobody can sign in with the Root role yet. Give it to an account with the command \""+product.Name+" account root EMAIL\", or make a new account at %s/setup with this setup code: %s", s.Origin, code)
	return nil
}

func (s Service) setupAccess(ctx context.Context, db queries.DBTX) (setupAccess, error) {
	settings, err := shared.New(db).InstanceSettings(ctx)
	if err != nil || settings.HasRoot {
		return setupAccess{Access: setupClosed}, err
	}
	state, err := queries.New(db).SetupState(ctx)
	if err != nil {
		return setupAccess{}, err
	}
	is := setupAccess{Access: setupLocked, Fresh: state.Fresh}
	switch {
	case state.Fresh && state.Open:
		is.Access, is.Until = setupOpen, state.SetupOpenUntil.Time
	case !state.Fresh && state.SetupCode != nil:
		is.Access, is.code = setupCode, state.SetupCode
	}
	return is, nil
}

// maySetUp refuses whoever may not set up this kam now. It locks the settings until tx ends, so two people cannot both
// become the first Root.
func (s Service) maySetUp(ctx context.Context, tx pgx.Tx, code string) (setupAccess, error) {
	if err := s.Shared().WithTx(tx).LockInstance(ctx); err != nil {
		return setupAccess{}, err
	}
	is, err := s.setupAccess(ctx, tx)
	if err != nil {
		return is, err
	}
	switch is.Access {
	case setupOpen:
		return is, nil
	case setupCode:
		if subtle.ConstantTimeCompare(support.Digest(strings.TrimSpace(code)), is.code) != 1 {
			return is, support.Kept("That setup code is not right. Use the newest one in the server log.")
		}
		return is, nil
	case setupLocked:
		return is, support.Kept("The time to set up this " + product.Name + " is over. Restart it, and setup opens again.")
	}
	return is, support.Kept("This " + product.Name + " is set up already. Sign in instead.")
}
