package app

import (
	"context"
	"log"
	"runtime/debug"
	"time"
)

type Entry struct {
	Name  string
	First time.Duration
	Every time.Duration
	// Round makes the function for one round, once at the start. Nil means the work is off in this kam.
	Round func(s Jobs) func(context.Context)
}

var Schedule = []Entry{
	{Name: "inbox and notifications", First: 5 * time.Second, Every: 5 * time.Second, Round: func(s Jobs) func(context.Context) { return s.notificationRound }},
	{Name: "notification cleanup", First: time.Minute, Every: time.Minute, Round: func(s Jobs) func(context.Context) { return s.notificationCleanup }},
	{Name: "web push", First: 3 * time.Second, Every: 3 * time.Second, Round: func(s Jobs) func(context.Context) { return s.deliveryRound }},
	{Name: "webhooks", First: 2 * time.Second, Every: 2 * time.Second, Round: func(s Jobs) func(context.Context) { return s.webhookRound }},
	{Name: "webhook cleanup", First: time.Hour, Every: time.Hour, Round: func(s Jobs) func(context.Context) { return s.webhookCleanup }},
	{Name: "attachment work", Every: 5 * time.Second, Round: attachmentRound},
	{Name: "posts to discussions", Every: 5 * time.Second, Round: func(s Jobs) func(context.Context) { return s.discussionRound }},
	{Name: "discussion import", Every: 10 * time.Second, Round: func(s Jobs) func(context.Context) { return s.discussionImportRound }},
	{Name: "discussion files", First: 3 * time.Second, Every: 5 * time.Second, Round: discussionFileRound},
	{Name: "discussion upkeep", First: time.Minute, Every: time.Hour, Round: func(s Jobs) func(context.Context) { return s.discussionUpkeepRound }},
	{Name: "chat cleanup", Every: time.Hour, Round: func(s Jobs) func(context.Context) { return s.chatCleanup }},
	{Name: "reminders", Every: 5 * time.Minute, Round: func(s Jobs) func(context.Context) { return s.reminderRound }},
	{Name: "personal reminders", Every: time.Minute, Round: func(s Jobs) func(context.Context) { return s.personalReminderRound }},
	{Name: "stopped pilot answers", First: 30 * time.Second, Every: time.Minute, Round: func(s Jobs) func(context.Context) { return s.pilotRound }},
	{Name: "backups", Every: 30 * time.Second, Round: func(s Jobs) func(context.Context) { return s.backUpRound }},
	{Name: "code-host hooks", First: 30 * time.Second, Every: time.Hour, Round: codeHostRound},
}

func (s Jobs) run(ctx context.Context, entry Entry) {
	round := entry.Round(s)
	if round == nil {
		return
	}
	wait := entry.First
	for {
		if wait > 0 {
			timer := time.NewTimer(wait)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
		}
		if ctx.Err() != nil {
			return
		}
		safely(ctx, entry.Name, round)
		wait = entry.Every
	}
}

// safely runs one round, so that a panic in one job is logged and does not stop the server.
func safely(ctx context.Context, name string, round func(context.Context)) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("The %s job failed: %v\n%s", name, r, debug.Stack())
		}
	}()
	round(ctx)
}
