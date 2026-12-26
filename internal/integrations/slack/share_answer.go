package slack

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"kam/internal/contracts/icon"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// An answer of Pilot that only the asker sees in a channel can be shared there for everyone, naming who shared it.
// Where to share it is their call, as with thread updates. The shared post has no link to their own chat in kam.

const shareAction = "pilot_share"

type shareValue struct {
	Chat    uuid.UUID `json:"c"`
	Channel string    `json:"h"`
	Thread  string    `json:"r,omitempty"`
}

func shareButton(chat uuid.UUID, here threadPlace) support.H {
	raw, _ := json.Marshal(shareValue{Chat: chat, Channel: here.Channel, Thread: here.Thread}) // Plain fields always marshal.
	return support.H{"type": "actions", "elements": []support.H{Button(shareAction, string(raw), "Share in channel")}}
}

func (h handlers) shareAnswer(c *gin.Context, ctx context.Context, actor slackAccount, payload InteractionPayload) {
	var value shareValue
	back := CardResponseURL(payload.ResponseURL, actor.TeamID)
	if json.Unmarshal([]byte(payload.Actions[0].Value), &value) != nil || !ChannelID.MatchString(value.Channel) || value.Thread != "" && !MessageTS.MatchString(value.Thread) || back == nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	text := icon.Done.Mark("Shared in the channel.")
	err := h.postShared(ctx, actor, value)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		text = icon.Problem.Mark("That answer is no longer yours to share.")
	case err != nil:
		log.Printf("A Pilot answer could not be shared in Slack: %v", err)
		text = icon.Problem.Mark("It could not be shared. Add the " + product.Name + " app to this channel, or try again shortly.")
	}
	if err := ReplaceCard(ctx, kit.Client, back, support.H{"response_type": "ephemeral", "replace_original": false, "text": text}); err != nil {
		log.Printf("The answer to sharing could not be sent: %v", err)
	}
	c.Status(http.StatusOK)
}

func (h handlers) postShared(ctx context.Context, actor slackAccount, value shareValue) error {
	person, err := h.actor(ctx, nil, actor.TeamID, actor.SlackUserID)
	if err != nil {
		return err
	}
	answer, err := h.core.Assistant().LastAnswer(ctx, person, value.Chat)
	if err != nil {
		return err
	}
	token, err := PilotChat{Hub: h.Hub}.botToken(ctx)
	if err != nil {
		return err
	}
	answer = wikiLinks.ReplaceAllString(answer, "]("+h.plug.Origin+"/wiki?page=$1)")
	if utf8.RuneCountInString(answer) > slackAnswerLimit {
		answer = support.Cut(answer, slackAnswerLimit)
		if end := strings.LastIndexByte(answer, '\n'); end > len(answer)/2 {
			answer = answer[:end] + "\n\n…"
		}
	}
	blocks := []support.H{{"type": "context", "elements": []support.H{{"type": "mrkdwn", "text": "Pilot's answer, shared by <@" + actor.SlackUserID + ">"}}}}
	if elements := kit.Markdown(answer); len(elements) > 0 {
		blocks = append(blocks, kit.RichBlock(elements...))
	}
	message := support.H{"channel": value.Channel, "text": support.Cut(answer, 300), "blocks": blocks, "unfurl_links": false, "unfurl_media": false}
	if value.Thread != "" {
		message["thread_ts"] = value.Thread
	}
	return kit.Call(ctx, kit.Client, token, http.MethodPost, "chat.postMessage", message, nil)
}
