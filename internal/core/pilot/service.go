package pilot

import (
	"context"
	"time"

	"kam/internal/core/accounts"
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
}

func NewService(a *app.App) Service {
	return Service{App: a, Queries: queries.New(a.DB), CodeHosts: codehosts.NewService(a)}
}

// Today is now in the person's own time zone, the day their overdue work is counted on.
func (s Service) Today(ctx context.Context, person uuid.UUID) time.Time {
	zone, _ := accounts.MyTimeZone(ctx, s.DB, person)
	return assistant.InZone(time.Now(), zone)
}
