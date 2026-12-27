// Package email is email as a channel: always a bundle of at least 15 minutes, sent to the person's address.
package email

import (
	"context"
	"fmt"
	"strings"
	"time"

	"kam/internal/contracts/notify"
	"kam/internal/contracts/provider"
	"kam/internal/core/notifications/channels/say"
	"kam/internal/platform/email"
	"kam/internal/platform/product"

	"github.com/google/uuid"
)

const Kind = "email"

// Mail is what email asks of core: whether this kam sends email, the person's address while they are active, and
// sending.
type Mail interface {
	EmailReady(ctx context.Context) (bool, error)
	// Address is "" for someone no longer active.
	Address(ctx context.Context, person uuid.UUID) (string, error)
	SendEmail(ctx context.Context, m email.Message) error
}

// attempts is how often an email is tried before it is dropped.
const attempts = 5

var Channel = notify.Channel{Name: "Email", Words: []string{"mail"},
	// A note is mailed as plain text, with a link to it.
	Can: []notify.Capability{notify.Notes},
	Timing: notify.Timing{LeastMinutes: 15, Bundle: notify.All, Expire: 24 * time.Hour,
		Digests: []string{notify.EveryDay, notify.EveryWeek, notify.EveryMonth}},
	Defaults: []notify.Rule{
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
	Send: func(p *provider.Plug) func(context.Context, notify.Batch) notify.Outcome {
		return sender{provider.CoreOf[Mail](p), p.Origin}.send
	},
	SendNote: func(p *provider.Plug) func(context.Context, uuid.UUID, notify.Note) notify.Outcome {
		return sender{provider.CoreOf[Mail](p), p.Origin}.note
	},
}

// note mails a note as it was written, with a link to it.
func (s sender) note(ctx context.Context, person uuid.UUID, note notify.Note) notify.Outcome {
	to, err := s.mail.Address(ctx, person)
	if err == nil && to == "" {
		return notify.Failed(nil)
	}
	if err == nil {
		err = s.mail.SendEmail(ctx, email.Message{To: to, Subject: say.Cut(note.Title, 120), Text: note.Markdown + "\n\n" + s.origin + note.Path})
	}
	return s.outcome(err, note.Attempts)
}

func (s sender) outcome(err error, tried int32) notify.Outcome {
	switch {
	case err == nil:
		return notify.Sent()
	case tried < attempts:
		return notify.Later(0, err)
	}
	return notify.Failed(err)
}

type sender struct {
	mail   Mail
	origin string
}

func (s sender) send(ctx context.Context, batch notify.Batch) notify.Outcome {
	to, err := s.mail.Address(ctx, batch.Person)
	if err == nil && to == "" {
		return notify.Failed(nil)
	}
	if err == nil {
		err = s.mail.SendEmail(ctx, email.Message{To: to, Subject: subject(batch.Notices), Text: body(batch.Notices, s.origin)})
	}
	return s.outcome(err, batch.Attempts)
}

// shown is how many updates an email lists; the inbox has the rest.
const shown = 5

func subject(notices []notify.Notice) string {
	if len(notices) == 1 {
		return say.Cut(say.What(notices[0]), 120)
	}
	return fmt.Sprintf("%d updates in %s", len(notices), product.Name)
}

// body lists what happened, one line each with the item's key and title, never what a comment says.
func body(notices []notify.Notice, origin string) string {
	var lines []string
	for _, n := range notices[:min(shown, len(notices))] {
		lines = append(lines, "- "+say.Line(n))
	}
	inbox := origin + "/inbox"
	if more := len(notices) - shown; more > 0 {
		lines = append(lines, "", fmt.Sprintf("To see the other %d updates, open your inbox:", more), inbox)
	} else {
		lines = append(lines, "", "Open your "+product.Name+" inbox:", inbox)
	}
	return strings.Join(lines, "\n")
}
