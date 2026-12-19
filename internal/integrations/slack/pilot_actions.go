package slack

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"kam/internal/integrations/slack/queries"

	"github.com/gin-gonic/gin"
)

// pilotAction handles the buttons on Pilot's replies.
func (h handlers) pilotAction(c *gin.Context, ctx context.Context, settings queries.GetSlackCommandSettingsRow, account slackAccount, payload InteractionPayload) {
	clicked := payload.Actions[0]
	action, _, _ := strings.Cut(strings.TrimPrefix(clicked.ID, PilotActionPrefix), ":")
	// Choosing in a card's menu saves nothing. Create and Edit first read the choice from the card.
	if action == "pick" {
		c.Status(http.StatusOK)
		return
	}
	var choice PilotChoice
	if json.Unmarshal([]byte(clicked.Value), &choice) != nil || !MessageTS.MatchString(clicked.Timestamp) {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	choice.Files = ValidFiles(choice.Files)
	if action == "create" || action == "form" {
		choice.Pick(payload.State)
	}
	if choice.Discussion != nil && (action == "create" || action == "form") {
		if problem := h.AddDiscussion(ctx, settings, account, action, &choice); problem != "" {
			if action == "form" {
				h.ShortcutError(ctx, settings, payload.Trigger, DiscussionError(problem))
				c.Status(http.StatusOK)
				return
			}
			reply := PilotChat{Hub: h.Hub, Account: account}.PlainReply(problem, PilotButton("form", "Review and create", choice))
			h.deliverSlackPrivateReply(c, ctx, settings, account, payload, reply.Text, reply.Blocks)
			return
		}
	}
	// Without an item or text there is nothing to save yet, so ask for the rest in a form.
	if action == "form" || action == "comment" && (choice.Item == "" || choice.Text == "") || action == "create" && (choice.Text == "" || choice.Cut) {
		if err := h.OpenPilotForm(ctx, settings, account, payload.Trigger, action, choice); err != nil {
			h.ShortcutError(ctx, settings, payload.Trigger, err)
		}
		c.Status(http.StatusOK)
		return
	}
	reply, repeated, err := h.SavePilotClick(ctx, account, clicked.Timestamp, action, choice)
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	if repeated {
		c.Status(http.StatusOK)
		return
	}
	h.deliverSlackPrivateReply(c, ctx, settings, account, payload, reply.Text, reply.Blocks)
}
