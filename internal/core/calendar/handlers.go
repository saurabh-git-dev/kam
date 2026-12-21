// Package calendar is a person's calendar feed of their work items and cycles.
package calendar

import (
	"kam/internal/core/base"
	"kam/internal/core/calendar/queries"
)

type Handlers struct {
	base.Controller
	Queries *queries.Queries
}

func NewHandlers(b base.Controller) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB)}
}
