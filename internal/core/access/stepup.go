package access

import (
	"context"
	"time"

	"kam/internal/core/access/queries"
	"kam/internal/core/app"

	"github.com/google/uuid"
)

// StepUpWindow is how long a sign-in or a proof counts. No feature picks its own.
const StepUpWindow = 10 * time.Minute

// StepUp decides whether a session showed recently that it is the person: by signing in, or by confirming it with a
// password, a code, a passkey or signing in again at a provider. Everything sensitive asks it, with one window.
type StepUp struct{ queries *queries.Queries }

func NewStepUp(a *app.App) StepUp { return StepUp{queries: queries.New(a.DB)} }

func (s StepUp) Recent(ctx context.Context, grant uuid.UUID) (bool, error) {
	return s.queries.GrantRecent(ctx, queries.GrantRecentParams{ID: grant, Seconds: StepUpWindow.Seconds()})
}

func (s StepUp) Prove(ctx context.Context, grant uuid.UUID) error {
	return s.queries.ProveGrant(ctx, grant)
}
