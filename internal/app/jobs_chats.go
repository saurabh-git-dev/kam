package app

import (
	"context"
	"log"

	"kam/internal/core/accounts"
	"kam/internal/core/pilot"
)

// chatCleanup deletes chats that nobody used for 90 days, and sign-ins that ended.
func (s Jobs) chatCleanup(ctx context.Context) {
	var problem *failure
	for ctx.Err() == nil {
		count, err := pilot.DiscardOldChats(ctx, s.DB)
		if err != nil && ctx.Err() == nil {
			log.Printf("Old chats could not be deleted: %v", err)
			problem = failed("Deleting old Pilot chats", err)
		}
		if err != nil || count == 0 {
			break
		}
	}
	if err := pilot.DiscardUnclearMessages(ctx, s.DB); err != nil && ctx.Err() == nil {
		log.Printf("Old Slack messages could not be deleted: %v", err)
		problem = failed("Deleting old Slack messages", err)
	}
	if err := accounts.DiscardSignInLeftovers(ctx, s.DB); err != nil && ctx.Err() == nil {
		log.Printf("Old sign-ins could not be deleted: %v", err)
		problem = failed("Deleting old sign-ins", err)
	}
	if err := s.Shared().DiscardOldIntegrationErrors(ctx); err != nil && ctx.Err() == nil {
		log.Printf("Old errors of integrations could not be deleted: %v", err)
		problem = failed("Deleting old integration errors", err)
	}
	s.note(ctx, workCleanup, problem)
}
