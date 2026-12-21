// Package inbox is the inbox of the person who is signed in and their own work.
package inbox

import (
	"kam/internal/core/base"
	"kam/internal/core/inbox/queries"
)

type Handlers struct {
	base.Controller
	Queries *queries.Queries
}

func NewHandlers(b base.Controller) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB)}
}
