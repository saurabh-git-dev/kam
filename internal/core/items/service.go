package items

import (
	"kam/internal/core/app"
	"kam/internal/core/items/queries"
)

type Service struct {
	*app.App
	Queries *queries.Queries
	// Sync passes reactions on to chat services; nil passes nothing.
	Sync ReactionSync
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB)}
}
