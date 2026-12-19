package app

import (
	"context"
	"log"

	"kam/internal/contracts/chat"
)

// attachmentRound fetches files from chat services, such as Slack, and clears out deleted ones. Several kam
// processes can run it together.
func attachmentRound(s Jobs) func(context.Context) {
	if s.Attachments == nil {
		return nil
	}
	var works []func(context.Context) (bool, error)
	for _, family := range chat.Families.All() {
		if fetch := family.Impl.FetchFile; fetch != nil {
			works = append(works, fetch(s.Chat.Plug(family.Kind)))
		}
	}
	works = append(works, s.Files.DiscardDrafts, s.Files.ClearDiscardedFile)
	return func(ctx context.Context) {
		var problem *failure
		for _, work := range works {
			for ctx.Err() == nil {
				found, err := work(ctx)
				if err != nil && ctx.Err() == nil {
					log.Printf("Attachment work failed: %v", err)
					problem = failed("Fetching or removing files", err)
				}
				if !found {
					break
				}
			}
		}
		s.note(ctx, workFiles, problem)
	}
}
