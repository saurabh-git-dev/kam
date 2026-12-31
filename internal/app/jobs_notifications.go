package app

import (
	"context"
	"errors"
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
// that core hands its notices: item changes in batches, and notes such as reminder runs one by one.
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
	var notes error
	for _, channel := range s.Notifications.Channels() {
		if channel.Impl.SendNote == nil {
			continue
		}
		err := s.Notifications.SendNotes(ctx, channel.Kind, channel.Impl)
		if err != nil && ctx.Err() == nil {
			log.Printf("Sending %s notes failed", channel.Kind)
		}
		notes = errors.Join(notes, err)
	}
	s.saveRun(ctx, workNotes, failed("Sending a note, such as a reminder", notes))
}
