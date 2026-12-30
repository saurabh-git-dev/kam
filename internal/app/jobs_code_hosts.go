package app

import (
	"context"
	"log"

	"kam/internal/core/codehosts"
)

// codeHostRound forgets the IDs of old deliveries of the code hosts, and what no item links to any more.
func codeHostRound(s Jobs) func(context.Context) {
	return func(ctx context.Context) {
		if err := codehosts.DeleteOldCodeHostDeliveries(ctx, s.DB); err != nil && ctx.Err() == nil {
			log.Printf("Old code host deliveries could not be removed: %v", err)
		}
		if _, err := codehosts.SweepCodeObjects(ctx, s.DB); err != nil && ctx.Err() == nil {
			log.Printf("Code host objects that nothing links to could not be removed: %v", err)
		}
	}
}
