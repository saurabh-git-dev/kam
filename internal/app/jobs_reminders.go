package app

import (
	"context"
	"log"

	"kam/internal/core/notifications"
)

// reminderRound tells the people assigned when work is due soon or overdue.
// Each reminder is sent once, also with several kam processes. It never calls a model.
func (s Jobs) reminderRound(ctx context.Context) {
	_, err := notifications.SendReminders(ctx, s.DB)
	if err != nil && ctx.Err() == nil {
		log.Printf("Reminders could not be sent: %v", err)
	}
	s.note(ctx, workReminders, failed("Sending reminders", err))
}
