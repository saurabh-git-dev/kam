package app

import (
	"context"
	"log"

	"kam/internal/core/projects"
)

func (s Jobs) notificationCleanup(ctx context.Context) {
	err := s.Notifications.ExpireChannels(ctx)
	if err == nil {
		err = projects.DeleteOldSeenChanges(ctx, s.DB)
	}
	if err != nil {
		log.Print("Notification cleanup failed")
		s.saveRun(ctx, workInbox, failed("Removing old notifications", err))
	}
}

// notificationRound tells people of what changed and fills their inboxes, then sends what is due in each channel
// that core hands its notices.
func (s Jobs) notificationRound(ctx context.Context) {
	err := s.Notifications.DeliverQueuedChanges(ctx)
	if err != nil {
		log.Printf("Inbox update failed: %v", err)
	}
	s.saveRun(ctx, workInbox, failed("Filling the inbox", err))
	for _, channel := range s.Notifications.Channels() {
		if channel.Impl.Send == nil {
			continue
		}
		err := s.Notifications.SendChannel(ctx, channel.Kind, channel.Impl)
		if err != nil && ctx.Err() == nil {
			log.Printf("Sending %s notifications failed", channel.Kind)
		}
		s.saveRun(ctx, channel.Kind, failed("Sending a notification", err))
	}
}
