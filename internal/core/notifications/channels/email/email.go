// Package email is email as a channel: always a bundle of at least 15 minutes, sent to the person's address.
package email

import (
	"context"
	"fmt"
	"time"

	"kam/internal/contracts/notify"
	"kam/internal/contracts/provider"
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

var Channel = notify.Channel{Name: "Email",
	Timing: notify.Timing{LeastMinutes: 15, Bundle: notify.All, Expire: 24 * time.Hour},
	Defaults: []notify.Rule{
		{EveryMinutes: 60, Events: []string{"mention watched", "mention unwatched", "assignment", "unblocked", "comment", "state", "due date", "priority"}, Relations: []string{"assigned"}},
		{EveryMinutes: 15, Events: []string{"reminder"}},
	},
	Ready: func(p *provider.Plug) func(context.Context) (bool, error) { return provider.CoreOf[Mail](p).EmailReady },
	Send: func(p *provider.Plug) func(context.Context, notify.Batch) notify.Outcome {
		return sender{provider.CoreOf[Mail](p), p.Origin}.send
	},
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
		err = s.mail.SendEmail(ctx, email.Message{To: to, Subject: "New activity in " + product.Name,
			Text: summary(batch.Notices) + "\n\nOpen your " + product.Name + " inbox:\n" + s.origin + "/inbox"})
	}
	switch {
	case err == nil:
		return notify.Sent()
	case batch.Attempts < attempts:
		return notify.Later(0, err)
	}
	return notify.Failed(err)
}

// summary counts the updates. Private item details stay behind the signed-in inbox, also when a message is forwarded.
func summary(notices []notify.Notice) string {
	items := map[uuid.UUID]bool{}
	for _, n := range notices {
		items[n.ItemID] = true
	}
	switch {
	case len(notices) == 1:
		return "You have a new work item notification."
	case len(items) == 1:
		return fmt.Sprintf("%d updates on one work item.", len(notices))
	}
	return fmt.Sprintf("%d updates on %d work items.", len(notices), len(items))
}
