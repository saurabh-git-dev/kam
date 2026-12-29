package app

import (
	"context"
	"log"
)

// externalConversationRound posts the changes of items into their linked conversations, through each conversation's
// provider. Several kam processes can run it together.
func (s Jobs) externalConversationRound(ctx context.Context) {
	var problem *failure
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
	s.note(ctx, workExternalConversation, problem)
}
