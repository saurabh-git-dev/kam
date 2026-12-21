// Package settings is the settings of this kam: how people sign in, its rules and name, email, machine accounts,
// integration errors, background work and notices.
package settings

import (
	"kam/internal/core/accounts"
	"kam/internal/core/base"
	"kam/internal/core/chat"
	"kam/internal/core/settings/queries"
)

type Handlers struct {
	base.Controller
	Queries  *queries.Queries
	Accounts accounts.Service
	Chat     chat.Service
}

func NewHandlers(b base.Controller, accounts accounts.Service, chat chat.Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Accounts: accounts, Chat: chat}
}
