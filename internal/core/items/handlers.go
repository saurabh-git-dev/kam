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

	"github.com/google/uuid"
)

// Handlers answer the routes of work items.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
	Files   files.Service
	Service Service
	Bots    Bots
}

// Bots hear of comments that mention them. The bots area does; items can't import it, because Pilot, one of the bots,
// uses items' rules.
type Bots interface {
	Mentioned(ctx context.Context, person app.Person, project string, item uuid.UUID, comment int64, text string)
}

func NewHandlers(b base.Controller, files files.Service, service Service, bots Bots) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Files: files, Service: service, Bots: bots}
}
