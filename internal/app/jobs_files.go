package app

import (
	"context"
	"log"
)

// attachmentRound clears out deleted files and drafts nothing saved. Several kam processes can run it together.
// A provider that fetches files, such as Slack, does it in a job of its own.
func attachmentRound(s Jobs) func(context.Context) {
	if s.Attachments == nil {
		return nil
	}
	works := []func(context.Context) (bool, error){s.Files.DiscardDrafts, s.Files.ClearDiscardedFile}
	return func(ctx context.Context) {
		var problem *failure
		for _, work := range works {
			for ctx.Err() == nil {
				found, err := work(ctx)
				if err != nil && ctx.Err() == nil {
					log.Printf("Attachment work failed: %v", err)
					problem = failed("Removing files", err)
				}
				if !found {
					break
				}
			}
		}
		s.saveRun(ctx, workFiles, problem)
	}
}
