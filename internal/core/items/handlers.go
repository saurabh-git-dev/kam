// Package items is the work items of a project: their details, comments, attachments, links, relations and moves, and
// search across them. Its routes are in routes.go, their handlers in handlers_*.go, its rules in service*.go and its
// SQL in items.sql.
package items

import (
	"context"

	"kam/internal/core/app"
	"kam/internal/core/base"
	"kam/internal/core/files"
	"kam/internal/core/items/queries"
)

// Handlers answer the routes of work items.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Files   files.Service
	Service Service
	Pilot   Pilot
}

// Pilot answers a comment that mentions it. The pilot area does; items can't import it, because Pilot uses items'
// rules.
type Pilot interface {
	AskPilot(ctx context.Context, person app.Person, scope queries.ItemDetailsParams, comment int64, text string)
}

func NewHandlers(b base.Controller, files files.Service, service Service, pilot Pilot) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Files: files, Service: service, Pilot: pilot}
}
