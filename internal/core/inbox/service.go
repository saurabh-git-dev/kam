package inbox

import (
	"context"

	"kam/internal/core/app"
	"kam/internal/core/inbox/queries"
)

// Entry is one notification in someone's inbox, as other areas read it.
type Entry = queries.ListInboxRow

// ListParams says whose inbox to read and which entries.
type ListParams = queries.ListInboxParams

// Service is what other areas read from the inbox.
type Service struct {
	queries *queries.Queries
}

func NewService(a *app.App) Service {
	return Service{queries: queries.New(a.DB)}
}

// List reads entries of an inbox; db is a transaction the caller is in, or nil for none.
func (s Service) List(ctx context.Context, db queries.DBTX, params ListParams) ([]Entry, error) {
	q := s.queries
	if db != nil {
		q = queries.New(db)
	}
	return q.ListInbox(ctx, params)
}

// Fill puts the changes people should hear about into their inboxes, for the background schedule.
func (s Service) Fill(ctx context.Context) (int32, error) {
	return s.queries.FillInbox(ctx)
}
