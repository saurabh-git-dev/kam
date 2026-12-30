// Package files keeps attachments in storage, and does the work on stored files that runs in the background. It has no
// routes: items and the wiki answer for their files.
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

func (s Service) AddMissingFile(ctx context.Context, id uuid.UUID) error {
	return s.Queries.AddMissingFile(ctx, id)
}

func (s Service) Back(ctx context.Context, id uuid.UUID) error {
	return s.Queries.FileIsBack(ctx, id)
}

func (s Service) Discarded(ctx context.Context, id uuid.UUID) error {
	return s.Queries.FinishDiscardedFile(ctx, id)
}
