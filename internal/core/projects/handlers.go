// Package projects is a project itself: creating and renaming it, its members, archive, export, its live changes and
// the list of projects. Its routes are in routes.go, their handlers in handlers_*.go and its SQL in projects.sql.
package projects

import (
	"kam/internal/core/base"
	"kam/internal/core/projects/queries"
)

// Handlers answer the routes of projects.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
}

func NewHandlers(b base.Controller) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB)}
}
