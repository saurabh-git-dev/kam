package app

import (
	"context"
	"log"
)

// externalConversationRound posts the changes of items into their linked conversations, through each conversation's
// provider. Several kam processes can run it together.
func (s Jobs) externalConversationRound(ctx context.Context) {
	var problem *failure
	if err := s.ExternalConversation.DropUnconnected(ctx); err != nil {
		log.Printf("Dropping posts to a service that is not connected failed: %v", err)
		problem = failed("Dropping posts to a service that is not connected", err)
	}
	for ctx.Err() == nil {
		sent, err := s.ExternalConversation.SendPosts(ctx)
		if err != nil && ctx.Err() == nil {
			log.Printf("Posting to a conversation failed: %v", err)
			problem = failed("Posting an item's changes to a conversation", err)
		}
		if !sent {
			break
		}
	}
	s.saveRun(ctx, workExternalConversation, problem)
}
