package slack

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"kam/internal/platform/support"

	"github.com/google/uuid"
)

// redrawn is an answer's whole message after a press on one of its parts, changed by change, or nil when the pressed
// block names no answer, as in a message sent before its parts were one, or kam can't give it: the caller then
// redraws what it can.
func (h Service) redrawn(ctx context.Context, person uuid.UUID, block string, change func(*answerView)) support.H {
	session, number, ok := answerOfBlock(block)
	if !ok {
		return nil
	}
	post, err := h.pilot.Service().Shown(ctx, person, session, number)
	if err != nil {
		log.Printf("Pilot's answer could not be drawn again in Slack: %v", err)
		return nil
	}
	var kept answerKept
	if len(post.Delivered) > 0 {
		if err := json.Unmarshal(post.Delivered, &kept); err != nil {
			log.Printf("What Slack keeps of Pilot's answer could not be read: %v", err)
			return nil
		}
	}
	view := answerView{Answer: post.Answer, Kept: kept, Reminders: h.reminders(ctx, person, kept), Done: map[uuid.UUID]string{}}
	view.Cards, view.States = h.itemCards(ctx, person, kept.Items)
	change(&view)
	view.Backlog = h.inBacklog(ctx, person, view.Answer.Plan)
	text, blocks := h.answerMessage(view, true, time.Now())
	return support.H{"replace_original": true, "text": text, "blocks": blocks}
}
