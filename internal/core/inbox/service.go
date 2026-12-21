package inbox

import (
	"context"

	"kam/internal/core/app"
	"kam/internal/core/inbox/queries"
)

type Entry = queries.ListInboxRow

type ListParams = queries.ListInboxParams

type Service struct {
	app     *app.App
	queries *queries.Queries
}

func NewService(a *app.App) Service {
	return Service{app: a, queries: queries.New(a.DB)}
}

// List reads entries of an inbox; db is a transaction the caller is in, or nil for none.
func (s Service) List(ctx context.Context, db queries.DBTX, params ListParams) ([]Entry, error) {
	q := s.queries
	if db != nil {
		q = queries.New(db)
	}
	return q.ListInbox(ctx, params)
}

func (s Service) Fill(ctx context.Context) error {
	people, err := s.queries.WaitingRecipients(ctx)
	if err != nil || len(people) == 0 {
		return err
	}
	if _, err := s.queries.FillInbox(ctx); err != nil {
		return err
	}
	for _, person := range people {
		s.app.Announce(ctx, app.PersonChannel(person))
	}
	return nil
}
