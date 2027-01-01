package app

import (
	"context"
	"log"
)

// discussionImportRound brings in one page of earlier messages of a channel or a synced thread that waits, through
// its provider. Several kam processes can run it together.
func (s Jobs) discussionImportRound(ctx context.Context) {
	_, err := s.Discussions.Import(ctx)
	if err != nil && ctx.Err() == nil {
		log.Printf("Bringing in earlier messages of a discussion failed: %v", err)
	}
	s.saveRun(ctx, workDiscussionImport, failed("Bringing in earlier messages of a discussion", err))
}

// discussionFileRound fetches one file of a stored message that waits, through its provider, while this kam stores
// files. One a round keeps an import of many messages from asking the provider too often. Several kam processes can
// run it together.
func discussionFileRound(s Jobs) func(context.Context) {
	if s.Attachments == nil {
		return nil
	}
	return func(ctx context.Context) {
		_, err := s.Discussions.FetchFile(ctx)
		if err != nil && ctx.Err() == nil {
			log.Printf("Fetching a file of a discussion failed: %v", err)
		}
		s.saveRun(ctx, workDiscussionFiles, failed("Fetching a file of a discussion", err))
	}
}

// discussionUpkeepRound removes messages older than their channel keeps them, and reads each channel and its members
// from its provider again.
func (s Jobs) discussionUpkeepRound(ctx context.Context) {
	err := s.Discussions.Upkeep(ctx)
	if err != nil && ctx.Err() == nil {
		log.Printf("The upkeep of discussions failed: %v", err)
	}
	s.saveRun(ctx, workDiscussionUpkeep, failed("Reading channels and their members again", err))
}
