package app

import (
	"context"
	"slices"

	"kam/internal/core/app"
	"kam/internal/core/services"
)

type Jobs struct {
	*services.Core
	status *status
}

func newJobs(c *services.Core) Jobs {
	return Jobs{Core: c, status: newStatus()}
}

func startJobs(ctx context.Context, a app.App) {
	s := newJobs(services.New(&a))
	for _, entry := range slices.Concat(Schedule, Plugged()) {
		go s.run(ctx, entry)
	}
}
