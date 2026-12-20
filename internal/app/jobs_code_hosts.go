package app

import (
	"context"
	"log"

	"kam/internal/core/codehosts"
)

// codeHostRound gives each webhook of a code host that still shares the secret of its host one of its own, soon after
// the start and then every hour while some are left, forgets the IDs of old deliveries and what no item links to any
// more. Problems are shown on the host in Settings.
func codeHostRound(s Jobs) func(context.Context) {
	service := s.CodeHosts
	return func(ctx context.Context) {
		if moved, err := service.MoveSharedHooks(ctx); err != nil && ctx.Err() == nil {
			log.Printf("Code host webhooks: %d moved, others not yet: %v", moved, err)
		}
		if err := codehosts.ForgetCodeHostDeliveries(ctx, s.DB); err != nil && ctx.Err() == nil {
			log.Printf("Old code host deliveries could not be removed: %v", err)
		}
		if _, err := codehosts.SweepCodeObjects(ctx, s.DB); err != nil && ctx.Err() == nil {
			log.Printf("Code host objects that nothing links to could not be removed: %v", err)
		}
	}
}
