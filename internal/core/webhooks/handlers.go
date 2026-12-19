package webhooks

import (
	"kam/internal/core/base"
	"kam/internal/core/webhooks/queries"
)

// Handlers answer the routes of outgoing webhooks.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Service Service
}

func NewHandlers(b base.Controller, service Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Service: service}
}
