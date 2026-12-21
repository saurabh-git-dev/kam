// Package apps is the apps a person made or connected to kam, and their approval.
package apps

import (
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/apps/queries"
	"kam/internal/core/base"
)

type Handlers struct {
	base.Controller
	Queries *queries.Queries
	OAuth   oauth.Service
}

func NewHandlers(b base.Controller, oauth oauth.Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), OAuth: oauth}
}
