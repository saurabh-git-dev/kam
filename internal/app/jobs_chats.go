package app

import (
	"context"
	"log"

	"kam/internal/core/accounts"
	"kam/internal/core/pilot"
)

func (s Jobs) chatCleanup(ctx context.Context) {
	var problem *failure
	for ctx.Err() == nil {
		count, err := pilot.DiscardOldSessions(ctx, s.DB)
		if err != nil && ctx.Err() == nil {
			log.Printf("Old chats could not be deleted: %v", err)
			problem = failed("Deleting old Pilot chats", err)
		}
		if err != nil || count == 0 {
			break
		}
	}
	if err := accounts.DiscardSignInLeftovers(ctx, s.DB); err != nil && ctx.Err() == nil {
		log.Printf("Old sign-ins could not be deleted: %v", err)
		problem = failed("Deleting old sign-ins", err)
	}
	if err := s.Shared().DiscardOldIntegrationErrors(ctx); err != nil && ctx.Err() == nil {
		log.Printf("Old errors of integrations could not be deleted: %v", err)
		problem = failed("Deleting old integration errors", err)
	}
	if err := s.Reminders.DiscardOld(ctx); err != nil && ctx.Err() == nil {
		log.Printf("Old reminders could not be deleted: %v", err)
		problem = failed("Deleting old reminders", err)
	}
	s.saveRun(ctx, workCleanup, problem)
}
