package codehosts

import (
	"kam/internal/core/base"
	"kam/internal/core/codehosts/queries"
)

type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Service Service
}

func NewHandlers(b base.Controller, service Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Service: service}
}
