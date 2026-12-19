// Package board is a project's board: its states, labels, fields, views, templates, cycles and modules. Its routes
// are in routes.go, their handlers in handlers_*.go, its rules in service*.go and its SQL in board.sql.
package board

import (
	"kam/internal/core/base"
	"kam/internal/core/board/queries"
)

// Handlers answer the board's routes.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Service Service
}

func NewHandlers(b base.Controller, board Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Service: board}
}
