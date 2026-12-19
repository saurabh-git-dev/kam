package codehosts

import (
	"kam/internal/core/base"
	"kam/internal/core/codehosts/queries"
)

// Handlers answer the routes of code hosts.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Service Service
}

func NewHandlers(b base.Controller, service Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Service: service}
}
