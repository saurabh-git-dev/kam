// Package people is the people of this kam, their roles, and the accounts that people marked.
package people

import (
	"kam/internal/core/accounts"
	"kam/internal/core/base"
	"kam/internal/core/people/queries"
)

type Handlers struct {
	base.Controller
	Queries  *queries.Queries
	Accounts accounts.Service
}

func NewHandlers(b base.Controller, accounts accounts.Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Accounts: accounts}
}
