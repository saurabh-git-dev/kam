// Package app starts kam: the shared core/app, its background work and its routes. kam serve and the e2e harness
// both start it here, so the harness tests what runs in production. The background work is on the schedule in
// jobs_schedule.go; the work itself is in the areas' services.
package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"kam/internal/integrations/all"

	"kam/internal/core"
	"kam/internal/core/accounts"
	"kam/internal/core/app"
	"kam/internal/platform/config"
	"kam/internal/platform/email"
	"kam/internal/platform/objectstore"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Start builds the app, prepares the instance and starts the background work, which runs until ctx ends. The answer
// serves every request.
func Start(ctx context.Context, db *pgxpool.Pool, settings config.Config) (http.Handler, error) {
	if err := settings.CheckServer(); err != nil {
		return nil, err
	}
	startup, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := db.Ping(startup); err != nil {
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	attachments, err := objectstore.New(settings.Storage)
	if err != nil {
		return nil, err
	}
	integrationCipher, err := app.LoadIntegrationCipher(settings.DataDir)
	if err != nil {
		return nil, fmt.Errorf("initialize integration encryption: %w", err)
	}
	sender, err := email.New(settings.Email)
	if err != nil {
		return nil, err
	}
	kam := app.App{
		DB:                           db,
		Email:                        sender,
		Attachments:                  attachments,
		IntegrationCipher:            integrationCipher,
		Origin:                       settings.Origin,
		TrustedProxies:               settings.TrustedProxies,
		DevRelayURL:                  settings.GitHub.RelayURL,
		SlackSignInCallbackOrigin:    settings.Slack.CallbackOrigin,
		SlackCommandRelayEnabled:     settings.Slack.CommandRelay,
		SlackInteractionRelayEnabled: settings.Slack.InteractionRelay,
	}
	if err := all.Register(); err != nil {
		return nil, err
	}
	if err := accounts.NewService(&kam).PrepareInstance(ctx, settings.SignIn); err != nil {
		return nil, err
	}
	// The jobs get a copy of kam, and they tell open screens too, so the live updates come first.
	kam.StartLiveUpdates(ctx)
	startJobs(ctx, kam)
	return core.Handler(kam), nil
}
