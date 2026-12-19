package app

import (
	"context"
	"log"

	"kam/internal/core/notifications"
)

func pushRound(s Jobs) func(context.Context) {
	client := s.Notifications.PushClient()
	return func(ctx context.Context) {
		due, err := notifications.DuePush(ctx, s.DB)
		if err != nil {
			log.Print("Push queue check failed")
			s.note(ctx, workPush, failed("Reading the push queue", err))
			return
		}
		var problem *failure
		for _, group := range due {
			if err := s.Notifications.PushBatch(ctx, client, group); err != nil {
				log.Print("Push delivery failed")
				problem = failed("Sending a web push", err)
			}
		}
		s.note(ctx, workPush, problem)
	}
}
