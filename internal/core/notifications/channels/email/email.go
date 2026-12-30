// Package email is email as a channel: always a bundle of at least 15 minutes, sent to the person's address.
package email

import (
	"context"
	"time"

	"kam/internal/contracts/points/notification"
	"kam/internal/contracts/provider"
	"kam/internal/platform/email"

	"github.com/google/uuid"
)

const Kind = "email"

// Mail is what email asks of core: whether this kam sends email, the person's address while they are active, and
// sending.
type Mail interface {
	EmailReady(ctx context.Context) (bool, error)
	// Address is "" for someone no longer active.
	Address(ctx context.Context, person uuid.UUID) (string, error)
	SendLetter(ctx context.Context, to string, letter email.Letter) error
	// Brand is the name this kam goes by.
	Brand(ctx context.Context) string
}

// attempts is how often an email is tried before it is dropped.
const attempts = 5

var Channel = notification.Channel{Name: "Email", Words: []string{"mail"}, DefaultReminders: true,
	Can: []notification.Capability{notification.Notes},
	Timing: notification.Timing{LeastMinutes: 15, Bundle: notification.All, Expire: 24 * time.Hour,
		Digests: []string{notification.EveryDay, notification.EveryWeek, notification.EveryMonth}},
	Defaults: []notification.Rule{
		{Minutes: 60, Events: []string{"mention watched", "mention unwatched", "assignment", "unblocked", "comment", "state", "due date", "priority"}, Relations: []string{"assigned"}},
		{Minutes: 15, Events: []string{"due_reminder", "overdue_reminder"}},
	},
	Ready: func(p *provider.Plug) func(context.Context) (bool, error) { return provider.CoreOf[Mail](p).EmailReady },
	Reaches: func(p *provider.Plug) func(context.Context, uuid.UUID) (string, error) {
		mail := provider.CoreOf[Mail](p)
		return func(ctx context.Context, person uuid.UUID) (string, error) {
			if to, err := mail.Address(ctx, person); to != "" || err != nil {
				return "", err
			}
			return "Your account has no email address to send to.", nil
		}
	},
	Send: func(p *provider.Plug) func(context.Context, notification.Batch) notification.Outcome {
		return sender{provider.CoreOf[Mail](p), p.Origin}.send
	},
	SendNote: func(p *provider.Plug) func(context.Context, uuid.UUID, notification.Note) notification.Outcome {
		return sender{provider.CoreOf[Mail](p), p.Origin}.note
	},
}

// note mails a reminder with when it was set and the item it is about.
func (s sender) note(ctx context.Context, person uuid.UUID, note notification.Note) notification.Outcome {
	to, err := s.mail.Address(ctx, person)
	if err == nil && to == "" {
		return notification.Failed(nil)
	}
	if err == nil {
		err = s.mail.SendLetter(ctx, to, s.noteLetter(note, time.Now()))
	}
	return s.outcome(err, note.Attempts)
}

func (s sender) outcome(err error, tried int32) notification.Outcome {
	switch {
	case err == nil:
		return notification.Sent()
	case tried < attempts:
		return notification.Later(0, err)
	}
	return notification.Failed(err)
}

type sender struct {
	mail   Mail
	origin string
}

func (s sender) send(ctx context.Context, batch notification.Batch) notification.Outcome {
	to, err := s.mail.Address(ctx, batch.Person)
	if err == nil && to == "" {
		return notification.Failed(nil)
	}
	if err == nil {
		err = s.mail.SendLetter(ctx, to, s.letter(batch, s.mail.Brand(ctx)))
	}
	return s.outcome(err, batch.Attempts)
}
