// Package accounts is people's accounts: signing in and out, two-step and passkeys, passwords, the first setup and
// restore, the person's own settings, and the OAuth server that sessions and apps sign in through (its rules in
// oauth/).
package accounts

import (
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/accounts/queries"
	"kam/internal/core/backups"
	"kam/internal/core/base"
)

type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Service Service
	OAuth   oauth.Service
	Backups backups.Service
}

func NewHandlers(b base.Controller, service Service, oauth oauth.Service, backups backups.Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Service: service, OAuth: oauth, Backups: backups}
}
