// Package wiki is the wiki: its pages, their versions and drafts, and the files on them.
package wiki

import (
	"kam/internal/core/base"
	"kam/internal/core/wiki/queries"
)

type Handlers struct {
	base.Controller
	Queries *queries.Queries
}

func NewHandlers(b base.Controller) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB)}
}
