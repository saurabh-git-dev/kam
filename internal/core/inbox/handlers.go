// Package inbox is the inbox of the person who is signed in and their own work. Its routes are in routes.go, their
// handlers in handlers_*.go and its SQL in inbox.sql.
package inbox

import (
	"kam/internal/core/base"
	"kam/internal/core/inbox/queries"
)

// Handlers answer the inbox's routes.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
}

func NewHandlers(b base.Controller) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB)}
}
