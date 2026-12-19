package accounts

import (
	"kam/internal/core/accounts/queries"
	"kam/internal/core/app"
)

type Service struct {
	*app.App
	Queries *queries.Queries
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB)}
}
