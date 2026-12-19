// Package oauth gives tokens to the web app, other apps and machine accounts.
package oauth

import (
	"kam/internal/core/accounts/queries"
	"kam/internal/core/app"
)

type Service struct {
	*app.App
	Queries *queries.Queries
}

func New(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB)}
}
