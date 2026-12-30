package slack

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
)

func (h handlers) refreshSlackCard(c *gin.Context, ctx context.Context, settings queries.GetSlackCommandSettingsRow, actor slackAccount, payload InteractionPayload) {
	search := strings.TrimSpace(payload.Actions[0].Value)
	h.respondWithSlackCard(c, ctx, settings, actor, payload, search, "Refreshed")
}

func (h handlers) respondWithSlackCard(c *gin.Context, ctx context.Context, settings queries.GetSlackCommandSettingsRow, actor slackAccount, payload InteractionPayload, search, activity string) {
	channel := payload.Channel.ID
	if search == "" || len(search) > 250 || !ChannelID.MatchString(channel) && !kit.DMID.MatchString(channel) {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	text, blocks, err := h.freshCard(ctx, actor, search, activity)
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	h.deliverSlackPrivateReply(c, ctx, settings, actor, payload, text, blocks)
}

// freshCard is the card as it is now, with when and why it was drawn again.
func (h Service) freshCard(ctx context.Context, actor slackAccount, search, activity string) (string, []support.H, error) {
	text, blocks, err := h.Lookup(ctx, actor.TeamID, actor.SlackUserID, search)
	if err != nil || len(blocks) == 0 {
		return text, []support.H{}, err
	}
	now := time.Now()
	return text, append(blocks, support.H{"type": "context", "elements": []support.H{{"type": "mrkdwn", "text": fmt.Sprintf("%s <!date^%d^{time_secs}|%s>", activity, now.Unix(), now.UTC().Format("15:04:05 UTC"))}}}), nil
}

func (h handlers) deliverSlackPrivateReply(c *gin.Context, ctx context.Context, settings queries.GetSlackCommandSettingsRow, actor slackAccount, payload InteractionPayload, text string, blocks []support.H) {
	channel := payload.Channel.ID
	if !ChannelID.MatchString(channel) && !kit.DMID.MatchString(channel) {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	if blocks == nil {
		blocks = []support.H{}
	}
	message := privateCard(text, blocks)
	responseURL := CardResponseURL(payload.ResponseURL, actor.TeamID)
	if responseURL != nil && payload.replaceable() {
		message["replace_original"] = true
		if err := ReplaceCard(ctx, kit.Client, responseURL, message); err == nil {
			c.Status(http.StatusOK)
			return
		}
		delete(message, "replace_original")
	}
	// If Slack supplies no usable response URL, only the linked person receives the new card.
	token, err := h.open(settings.EncryptedToken, TokenScope)
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	message["channel"], message["user"] = channel, actor.SlackUserID
	if MessageTS.MatchString(payload.Message.ThreadTS) {
		message["thread_ts"] = payload.Message.ThreadTS
	}
	if err := kit.Call(ctx, kit.Client, string(token), http.MethodPost, "chat.postEphemeral", message, nil); err != nil {
		h.web.Problem(c, http.StatusBadGateway, "")
		return
	}
	c.Status(http.StatusOK)
}
