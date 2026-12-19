// Package calendar is a person's calendar feed of their work items and cycles. Its routes are in routes.go, their
// handlers in handlers_calendar.go and the feed's format in service.go.
package calendar

import (
	"kam/internal/core/base"
	"kam/internal/core/calendar/queries"
)

// Handlers answer the calendar's routes.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
}

func NewHandlers(b base.Controller) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB)}
}
