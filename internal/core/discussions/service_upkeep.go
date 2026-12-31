package discussions

import (
	"context"
	"errors"
	"time"

	"kam/internal/contracts/points/discussion"
)

// refreshFailures is how many channels in a row may fail before the hourly look leaves a provider for the next hour,
// such as when it asks kam to slow down.
const refreshFailures = 3

// Upkeep removes the messages that are older than their channel keeps them, and takes what each connected provider
// says now of its channels: name, workspace, whether it still reaches them, and their members.
func (s Service) Upkeep(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	_, problem := s.Queries.DeleteExpiredMessages(ctx)
	for _, driver := range discussion.Drivers.All() {
		connected, err := s.isConnected(ctx, driver.Kind)
		if err != nil || !connected {
			problem = errors.Join(problem, err)
			continue
		}
		channels, err := s.Queries.ListChannelsToRefresh(ctx, driver.Kind)
		if err != nil {
			problem = errors.Join(problem, err)
			continue
		}
		failures := 0
		for _, channel := range channels {
			if ctx.Err() != nil || failures >= refreshFailures {
				break
			}
			if err := s.refresh(ctx, driver.Kind, channel.ID, channel.Key, false); err != nil {
				failures++
				problem = errors.Join(problem, err)
				continue
			}
			failures = 0
		}
	}
	return problem
}
