package app

import (
	"context"
	"log"
)

func (s Jobs) webhookCleanup(ctx context.Context) {
	if err := s.Webhooks.DeleteOldDeliveries(ctx); err != nil {
		log.Print("Webhook cleanup failed")
		s.saveRun(ctx, workWebhooks, failed("Removing old deliveries", err))
	}
}

func (s Jobs) webhookRound(ctx context.Context) {
	err := s.Webhooks.SendWebhooks(ctx)
	if err != nil && ctx.Err() == nil {
		log.Printf("Webhooks: %v", err)
	}
	s.saveRun(ctx, workWebhooks, failed("Calling webhooks", err))
}
