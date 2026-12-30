package slack

import (
	"context"
	"log"
	"time"

	"kam/internal/contracts/provider"
)

const workSlack = "slack"

// Jobs fetches the files people keep from Slack, while this kam stores files. Several kam processes can run it
// together.
func (Provider) Jobs(p *provider.Plug) []provider.Job {
	return []provider.Job{{Name: "slack files", Every: 5 * time.Second, Round: func(ctx context.Context) {
		if p.Host.Files != nil && p.Host.Files.StoresFiles() {
			NewService(p).fileRound(ctx)
		}
	}}}
}

func (h Service) fileRound(ctx context.Context) {
	var problem error
	for ctx.Err() == nil {
		found, err := h.FetchFile(ctx)
		if err != nil && ctx.Err() == nil {
			log.Printf("Fetching a Slack file failed: %v", err)
			problem = err
		}
		if !found {
			break
		}
	}
	h.plug.Worked(ctx, workSlack, "Fetching a file", problem)
}
