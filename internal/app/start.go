// Package app starts kam: the shared core/app, its background work and its routes. kam serve and the e2e harness both
// start it here, so the harness tests what runs in production.
package app

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"kam/internal/integrations/all"

	"kam/internal/core"
	"kam/internal/core/accounts"
	"kam/internal/core/ai"
	"kam/internal/core/app"
	"kam/internal/core/notifications"
	"kam/internal/core/services"
	"kam/internal/platform/config"
	"kam/internal/platform/email"
	"kam/internal/platform/objectstore"

	"github.com/jackc/pgx/v5/pgxpool"
)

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
	secretKey, err := app.NewSecretKey(settings.SecretKey)
	if err != nil {
		return nil, err
	}
	sender, err := email.New(settings.Email)
	if err != nil {
		return nil, err
	}
	kam := app.App{
		DB:                           db,
		Email:                        sender,
		Attachments:                  attachments,
		IntegrationCipher:            secretKey,
		Origin:                       settings.Origin,
		TrustedProxies:               settings.TrustedProxies,
		DevRelayURL:                  settings.GitHub.RelayURL,
		SlackSignInCallbackOrigin:    settings.Slack.CallbackOrigin,
		SlackCommandRelayEnabled:     settings.Slack.CommandRelay,
		SlackInteractionRelayEnabled: settings.Slack.InteractionRelay,
		ReleasesAPI:                  settings.ReleasesAPI,
		ReleaseCheckOff:              settings.ReleaseCheckOff,
		PolicyReportOnly:             settings.ContentPolicy == config.ReportOnly,
	}
	if err := all.Register(); err != nil {
		return nil, err
	}
	// Before anything is sealed with a key that may be the wrong one.
	if err := services.New(&kam).CheckSecretKey(startup); err != nil {
		return nil, err
	}
	if err := accounts.NewService(&kam).PrepareInstance(ctx); err != nil {
		return nil, err
	}
	if err := notifications.NewService(&kam).SyncChannels(ctx); err != nil {
		return nil, err
	}
	// TEMPORARY (claude renamed to anthropic, Dec 2026): remove once every kam has started on a version with this rename.
	if err := ai.NewService(&kam).AdoptFormerKinds(ctx); err != nil {
		return nil, err
	}
	if err := ai.NewService(&kam).FillRegistry(ctx); err != nil {
		return nil, err
	}
	// The jobs get a copy of kam, and they tell open screens too, so the live updates come first.
	kam.StartLiveUpdates(ctx)
	startJobs(ctx, kam)
	return core.Handler(kam), nil
}
