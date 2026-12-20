package files

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (s Service) ClearDiscardedFile(ctx context.Context) (bool, error) {
	id, err := s.Queries.LeaseDiscardedFile(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := s.DeleteObject(ctx, id); err != nil {
		return true, err
	}
	return true, s.Queries.FinishDiscardedFile(ctx, id)
}

// DiscardDrafts ends the links that waited too long for a save, then lets go of the files nothing links to any more,
// whose bytes ClearDiscardedFile deletes.
func (s Service) DiscardDrafts(ctx context.Context) (bool, error) {
	links, err := s.Queries.DiscardDrafts(ctx)
	if err != nil {
		return false, err
	}
	files, err := s.Queries.DiscardUnlinked(ctx)
	return links+files > 0, err
}
