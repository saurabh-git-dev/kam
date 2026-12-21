package slack

import (
	"context"
	"log"
	"time"

	"kam/internal/contracts/provider"
	kit "kam/internal/libs/slack"
)

const workSlack = "slack"

func (Provider) Jobs(p *provider.Plug) []provider.Job {
	return []provider.Job{{Name: "slack notifications", Every: 5 * time.Second, Round: func(ctx context.Context) {
		Bind(p).sendRound(ctx)
	}}}
}

// sendRound sends queued Slack messages. Several kam processes can run it together.
func (h Hub) sendRound(ctx context.Context) {
	var doing string
	var problem error
	for _, send := range []func(context.Context) (bool, error){h.SendNotifications, h.SendThreadPosts} {
		for {
			sent, err := send(ctx)
			if err != nil && ctx.Err() == nil {
				log.Printf("Slack notification failed: %v", err)
				if !kit.RecipientGone(err) {
					h.plug.Note(ctx, "Sending a message", err)
					doing, problem = "Sending a Slack message", err
				}
			}
			if !sent || ctx.Err() != nil {
				break
			}
		}
	}
	h.plug.Worked(ctx, workSlack, doing, problem)
}
