package app

import (
	"context"
	"log"

	"kam/internal/core/app"
	"kam/internal/core/notifications"
)

// reminderRound tells the people assigned when work is due soon or overdue.
// Each reminder is sent once, also with several kam processes. It never calls a model.
func (s Jobs) reminderRound(ctx context.Context) {
	_, err := notifications.SendReminders(ctx, s.DB)
	if err != nil && ctx.Err() == nil {
		log.Printf("Reminders could not be sent: %v", err)
	}
	s.saveRun(ctx, workReminders, failed("Sending reminders", err))
}

// personalReminderRound runs the reminders people set for themselves whose time has come.
func (s Jobs) personalReminderRound(ctx context.Context) {
	people, err := s.Reminders.RunDue(ctx)
	if err != nil && ctx.Err() == nil {
		log.Printf("Personal reminders could not run: %v", err)
	}
	for _, person := range people {
		s.Announce(ctx, app.PersonChannel(person))
	}
	if err != nil {
		s.saveRun(ctx, workPersonal, failed("Running personal reminders", err))
		return
	}
	err = s.Reminders.Deliver(ctx)
	if err != nil && ctx.Err() == nil {
		log.Printf("Personal reminders could not be sent: %v", err)
	}
	s.saveRun(ctx, workPersonal, failed("Sending personal reminders", err))
}
