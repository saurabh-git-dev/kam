// Package settings is the settings of this kam: how people sign in, its rules and name, email, machine accounts,
// integration errors, background work, notices and whether a newer release exists.
package settings

import (
	"kam/internal/core/accounts"
	"kam/internal/core/base"
	"kam/internal/core/discussions"
	"kam/internal/core/settings/queries"
)

type Handlers struct {
	base.Controller
	Queries     *queries.Queries
	Accounts    accounts.Service
	Discussions discussions.Service
	Releases    *Releases
}

func NewHandlers(b base.Controller, accounts accounts.Service, discussion discussions.Service, releases *Releases) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Accounts: accounts, Discussions: discussion, Releases: releases}
}
