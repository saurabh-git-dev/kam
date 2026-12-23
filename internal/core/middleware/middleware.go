// Package middleware has the checks that run before a controller.
package middleware

import (
	"kam/internal/core/app"
	"kam/internal/core/middleware/queries"
)

type Middleware struct {
	*app.App
	Queries *queries.Queries
	policy  contentPolicy
}

func New(a *app.App) Middleware {
	return Middleware{App: a, Queries: queries.New(a.DB), policy: newContentPolicy(a)}
}
