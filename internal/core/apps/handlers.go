// Package apps is the apps a person made or connected to kam, and their approval. Its routes are in routes.go and
// their handlers in handlers_*.go; the rules of grants and tokens are in accounts/oauth.
package apps

import (
	"kam/internal/core/accounts/oauth"
	"kam/internal/core/apps/queries"
	"kam/internal/core/base"
)

// Handlers answer the routes of apps.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
	OAuth   oauth.Service
}

func NewHandlers(b base.Controller, oauth oauth.Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), OAuth: oauth}
}
