package inbox

import (
	"context"

	"kam/internal/core/app"
	"kam/internal/core/inbox/queries"
)

type Entry = queries.ListInboxRow

type ListParams = queries.ListInboxParams

type Service struct {
	app *app.App
}

func NewService(a *app.App) Service {
	return Service{app: a}
}

// List reads entries of an inbox; db is a transaction the caller is in, or nil for none.
func (s Service) List(ctx context.Context, db queries.DBTX, params ListParams) ([]Entry, error) {
	if db == nil {
		db = s.app.DB
	}
	return ListInbox(ctx, db, params)
}
