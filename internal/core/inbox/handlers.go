// Package inbox is the inbox of the person who is signed in and their own work.
package inbox

import (
	"kam/internal/core/base"
	"kam/internal/core/inbox/queries"
)

type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Inbox   Service
}

func NewHandlers(b base.Controller, inbox Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Inbox: inbox}
}
