// Package board is a project's board: its states, labels, fields, views, templates, cycles and modules.
package board

import (
	"kam/internal/core/base"
	"kam/internal/core/board/queries"
)

type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Service Service
}

func NewHandlers(b base.Controller, board Service) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Service: board}
}
