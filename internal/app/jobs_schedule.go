package app

import (
	"context"
	"time"
)

// Entry is one piece of background work: what it is called, how long after the start it first runs, and how long it
// waits after each round.
type Entry struct {
	Name  string
	First time.Duration
	Every time.Duration
	// Round makes the function for one round, once at the start. Nil means the work is off in this kam.
	Round func(s Jobs) func(context.Context)
}

// Schedule is all background work. `kam jobs` lists it.
var Schedule = []Entry{
	{Name: "inbox and email", First: 5 * time.Second, Every: 5 * time.Second, Round: func(s Jobs) func(context.Context) { return s.notificationRound }},
	{Name: "notification cleanup", First: time.Minute, Every: time.Minute, Round: func(s Jobs) func(context.Context) { return s.notificationCleanup }},
	{Name: "web push", First: 3 * time.Second, Every: 3 * time.Second, Round: pushRound},
	{Name: "webhooks", First: 2 * time.Second, Every: 2 * time.Second, Round: func(s Jobs) func(context.Context) { return s.webhookRound }},
	{Name: "webhook cleanup", First: time.Hour, Every: time.Hour, Round: func(s Jobs) func(context.Context) { return s.webhookCleanup }},
	{Name: "attachment work", Every: 5 * time.Second, Round: attachmentRound},
	{Name: "chat cleanup", Every: time.Hour, Round: func(s Jobs) func(context.Context) { return s.chatCleanup }},
	{Name: "reminders", Every: 5 * time.Minute, Round: func(s Jobs) func(context.Context) { return s.reminderRound }},
	{Name: "backups", Every: 30 * time.Second, Round: func(s Jobs) func(context.Context) { return s.backUpRound }},
	{Name: "code-host hooks", First: 30 * time.Second, Every: time.Hour, Round: codeHostRound},
}

// run does one entry's rounds until the context ends.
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
		round(ctx)
		wait = entry.Every
	}
}
