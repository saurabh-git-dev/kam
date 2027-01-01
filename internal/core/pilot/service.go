package pilot

import (
	"context"
	"kam/internal/core/inbox"
	"kam/internal/core/reminders"
	"time"

	"kam/internal/core/accounts"
	"kam/internal/core/ai"
	"kam/internal/core/app"
	"kam/internal/core/codehosts"
	"kam/internal/core/pilot/engine"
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
	// Inbox is the person's own inbox, which Pilot reads.
	Inbox *inbox.Service
	// Discussions are the stored messages of chat channels, which Pilot reads as the asker.
	Discussions engine.Discussions
	// Fetches are the files of messages that kam fetches now.
	Fetches *FileFetches
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB), CodeHosts: codehosts.NewService(a), AI: ai.NewService(a), Fetches: fileFetches}
}

func (s Service) Today(ctx context.Context, person uuid.UUID) time.Time {
	zone, _ := accounts.MyTimeZone(ctx, s.DB, person)
	return engine.InZone(time.Now(), zone)
}
