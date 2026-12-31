// Package notifications is how people are told: their preferences, quiet hours, devices and delivery settings, and the
// delivery of alerts by web push and email.
package notifications

import (
	"kam/internal/core/app"
	"kam/internal/core/notifications/channels"
	"kam/internal/core/notifications/queries"
)

type Service struct {
	*app.App
	Queries *queries.Queries
	// noteKinds are the kinds of inbox entry besides item changes that it sends, by name.
	noteKinds map[string]NoteKind
}

// NewService sends item changes, and the entries of the note kinds that the other areas offer.
func NewService(a *app.App, kinds ...NoteKind) Service {
	channels.Register()
	byName := make(map[string]NoteKind, len(kinds))
	for _, kind := range kinds {
		byName[kind.Name()] = kind
	}
	return Service{App: a, Queries: queries.New(a.DB), noteKinds: byName}
}
