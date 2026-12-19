// Package settings is the settings of this kam: how people sign in, its rules and name, email, machine accounts,
// integration errors, background work and notices. Its routes are in routes.go, their handlers in handlers_*.go and
// its SQL in settings.sql.
package settings

import (
	"kam/internal/core/accounts"
	"kam/internal/core/base"
	"kam/internal/core/settings/queries"
)

// Handlers answer the routes of this kam's settings.
type Handlers struct {
	base.Controller
	Queries  *queries.Queries
	Accounts accounts.Service
}

func NewHandlers(b base.Controller, accounts accounts.Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Accounts: accounts}
}
