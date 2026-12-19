// Package accounts is people's accounts: signing in and out, two-step and passkeys, passwords, the first setup and
// restore, the person's own settings, and the OAuth server that sessions and apps sign in through (its rules in
// oauth/). Its routes are in routes.go, their handlers in handlers_*.go, its rules in service*.go and its SQL in
// accounts.sql.
package accounts

import (
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/accounts/queries"
	"kam/internal/core/base"
)

// Handlers answer the routes of accounts: signing in, two-step, the person's own settings, and the OAuth server that
// sessions and apps sign in through.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Service Service
	OAuth   oauth.Service
}

func NewHandlers(b base.Controller, service Service, oauth oauth.Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Service: service, OAuth: oauth}
}
