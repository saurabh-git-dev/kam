// Package files keeps attachments in storage, and does the work on stored files that runs in the background. It has
// no routes: items and the wiki answer for their files. Its rules are in service*.go and its SQL in queries/.
package files

import (
	"context"

	"kam/internal/core/app"
	"kam/internal/core/files/queries"

	"github.com/google/uuid"
)

type Service struct {
	*app.App
	Queries *queries.Queries
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB)}
}

// NoteMissing says that a stored file could not be found, so Settings can list it.
func (s Service) NoteMissing(ctx context.Context, id uuid.UUID) error {
	return s.Queries.NoteMissingFile(ctx, id)
}

// Back says that a file once missing was found again.
func (s Service) Back(ctx context.Context, id uuid.UUID) error {
	return s.Queries.FileIsBack(ctx, id)
}

// Discarded says that a discarded file is gone from storage.
func (s Service) Discarded(ctx context.Context, id uuid.UUID) error {
	return s.Queries.FinishDiscardedFile(ctx, id)
}
