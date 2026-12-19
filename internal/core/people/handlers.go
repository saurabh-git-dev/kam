// Package people is the people of this kam, their roles, and the accounts that people marked. Its routes are in
// routes.go, their handlers in handlers_*.go and its SQL in people.sql.
package people

import (
	"kam/internal/core/accounts"
	"kam/internal/core/base"
	"kam/internal/core/chat"
	"kam/internal/core/people/queries"
)

// Handlers answer the routes of people and roles.
type Handlers struct {
	base.Controller
	Queries  *queries.Queries
	Accounts accounts.Service
	Chat     chat.Service
}

func NewHandlers(b base.Controller, accounts accounts.Service, chat chat.Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Accounts: accounts, Chat: chat}
}
