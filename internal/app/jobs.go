package app

import (
	"context"
	"slices"

	"kam/internal/core/app"
	"kam/internal/core/services"
)

// Jobs is the work that runs in the background, next to the web server. It uses the services of core.
type Jobs struct {
	*services.Core
	status *status
}

func newJobs(c *services.Core) Jobs {
	return Jobs{Core: c, status: newStatus()}
}

// startJobs runs every job until the context ends.
func startJobs(ctx context.Context, a app.App) {
	s := newJobs(services.New(&a))
	for _, entry := range slices.Concat(Schedule, Plugged()) {
		go s.run(ctx, entry)
	}
}
