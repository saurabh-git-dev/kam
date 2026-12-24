// Package ai is the one way kam reaches an AI model: the registry of the models each provider offers, and later its
// accounts and what every call used. It knows nothing of projects, tools or what a task is for; Pilot decides those.
package ai

import (
	"kam/internal/core/ai/queries"
	"kam/internal/core/app"
)

type Service struct {
	*app.App
	Queries *queries.Queries
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB)}
}
