package app

import (
	"context"
	"log"

	"kam/internal/core/notifications"
	"kam/internal/core/projects"
)

func (s Jobs) notificationCleanup(ctx context.Context) {
	err := notifications.ExpireNotifications(ctx, s.DB)
	if err == nil {
		err = projects.ForgetSeenChanges(ctx, s.DB)
	}
	if err != nil {
		log.Print("Notification cleanup failed")
		s.note(ctx, workInbox, failed("Removing old notifications", err))
	}
}

func (s Jobs) notificationRound(ctx context.Context) {
	_, err := s.Inbox.Fill(ctx)
	if err != nil {
		log.Print("Inbox update failed")
	}
	s.note(ctx, workInbox, failed("Filling the inbox", err))
	if s.Email == nil {
		return
	}
	var problem *failure
	for range 20 {
		sent, err := s.Notifications.SendEmailDelivery(ctx)
		if err != nil {
			log.Print("Email notification delivery failed")
			problem = failed("Sending an email", err)
			break
		}
		if !sent {
			break
		}
	}
	s.note(ctx, workEmail, problem)
}
