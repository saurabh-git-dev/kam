// Package pilot is Pilot: its chats, summaries, suggestions and settings, and the service that answers questions and
// suggests changes with the access of the person who asks.
package pilot

import (
	"kam/internal/core/base"
	"kam/internal/core/pilot/queries"
)

type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Service Service
}

func NewHandlers(b base.Controller, pilot Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Service: pilot}
}
