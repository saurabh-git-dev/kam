// Package wiki is the wiki: its pages, their versions and drafts, and the files on them. Its routes are in routes.go,
// their handlers in handlers_*.go and its SQL in wiki.sql.
package wiki

import (
	"kam/internal/core/base"
	"kam/internal/core/wiki/queries"
)

// Handlers answer the wiki's routes.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
}

func NewHandlers(b base.Controller) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB)}
}
