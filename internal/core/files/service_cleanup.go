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

func (s Service) DiscardDrafts(ctx context.Context) (bool, error) {
	count, err := s.Queries.DiscardDrafts(ctx)
	return count > 0, err
}
