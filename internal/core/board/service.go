package board

import (
	"kam/internal/core/app"
	"kam/internal/core/board/queries"
)

// Service is the board's rules, for its handlers and for whoever else shows a board.
type Service struct {
	*app.App
	Queries *queries.Queries
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB)}
}
