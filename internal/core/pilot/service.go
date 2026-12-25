package pilot

import (
	"context"
	"kam/internal/core/reminders"
	"time"

	"kam/internal/core/accounts"
	"kam/internal/core/ai"
	"kam/internal/core/app"
	"kam/internal/core/codehosts"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
)

type Service struct {
	*app.App
	Queries   *queries.Queries
	CodeHosts codehosts.Service
	AI        ai.Service
	// Reminders is the person's own reminders, which Pilot's tools change at once.
	Reminders *reminders.Service
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB), CodeHosts: codehosts.NewService(a), AI: ai.NewService(a)}
}

func (s Service) Today(ctx context.Context, person uuid.UUID) time.Time {
	zone, _ := accounts.MyTimeZone(ctx, s.DB, person)
	return assistant.InZone(time.Now(), zone)
}
