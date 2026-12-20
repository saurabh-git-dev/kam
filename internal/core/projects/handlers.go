// Package projects is a project itself: creating and renaming it, its members, archive, export, its live changes and
// the list of projects. Its routes are in routes.go, their handlers in handlers_*.go and its SQL in projects.sql.
package projects

import (
	"kam/internal/contracts/bot"
	"kam/internal/core/base"
	"kam/internal/core/projects/queries"
)

// Handlers answer the routes of projects.
type Handlers struct {
	base.Controller
	Queries *queries.Queries
	// Bots are the kinds of bots: those with their own role join a project like a person, and those that act for
	// whoever asks are in every project. The bots area gives them.
	Bots interface{ Kinds() []bot.Bot }
}

func NewHandlers(b base.Controller, bots interface{ Kinds() []bot.Bot }) Handlers {
	return Handlers{Controller: b, Queries: queries.New(b.DB), Bots: bots}
}

// botKeys are the keys of the bots with this access.
func (s Handlers) botKeys(access bot.Access) []string {
	return bot.Keys(s.Bots.Kinds(), func(one bot.Bot) bool { return one.Access == access })
}
