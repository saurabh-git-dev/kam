package slack

import (
	"context"
	"log"
	"time"

	"kam/internal/contracts/provider"
)

const (
	workSlack       = "slack"
	workSlackOwners = "slack account owners"
)

// Jobs fetches the files people keep from Slack, while this kam stores files, and tells core whose each linked Slack
// account is. Several kam processes can run them together.
func (Provider) Jobs(p *provider.Plug) []provider.Job {
	return []provider.Job{{Name: "slack files", Every: 5 * time.Second, Round: func(ctx context.Context) {
		if p.Host.Files != nil && p.Host.Files.StoresFiles() {
			NewService(p).fileRound(ctx)
		}
	}}, {Name: "slack account owners", First: 20 * time.Second, Every: time.Hour, Round: NewService(p).accountOwnerRound}}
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
