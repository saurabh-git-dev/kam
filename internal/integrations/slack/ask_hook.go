package slack

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"kam/internal/contracts/assistant"
	"kam/internal/contracts/chat"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
)

func (h handlers) slackAsk(c *gin.Context, ctx context.Context, actor slackAccount, command, responseURL, text string) {
	text = strings.TrimSpace(Entities.Replace(text))
	back := CardResponseURL(responseURL, actor.TeamID)
	switch {
	case text == "":
		slackEphemeral(c, "Write your question for Pilot AI after `"+command+" ask`, such as `"+command+" ask what is blocked this week?`")
		return
	case utf8.RuneCountInString(text) > chat.TextLimit || strings.ContainsRune(text, 0):
		slackEphemeral(c, "This question is too long.")
		return
	case back == nil:
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	person, err := h.asker(ctx, actor.TeamID, actor.SlackUserID)
	if err == nil && !person.MayAsk {
		slackEphemeral(c, "Your role in "+product.Name+" does not include Pilot AI. Ask an admin for it.")
		return
	}
	var ask func(context.Context)
	if err == nil {
		ask, err = h.Question(ctx, person, back, text)
	}
	if refusal, ok := errors.AsType[assistant.Refusal](err); ok {
		slackEphemeral(c, refusal.Message)
		return
	}
	if err != nil {
		log.Printf("Pilot AI could not start an answer in Slack: %v", err)
		slackEphemeral(c, product.Name+" is unavailable. Try again shortly.")
		return
	}
	slackEphemeral(c, "Pilot AI is looking into it. Only you will see the answer, and it appears here.")
	go ask(context.WithoutCancel(ctx))
}

// askPilotAI answers a mention the rules could not read, in the place the bot's first reply went: the same thread,
// seen only by the person who asked, or the direct message. Without AI for this person nothing more is sent.
func (h Hub) askPilotAI(ctx context.Context, actor slackAccount, token, method string, first support.H, text string) {
	person, err := h.asker(ctx, actor.TeamID, actor.SlackUserID)
	if err != nil || !person.MayAsk {
		return
	}
	send := func(ctx context.Context, answer support.H) error {
		message := support.H{"channel": first["channel"], "unfurl_links": false, "unfurl_media": false, "text": answer["text"]}
		for _, key := range []string{"user", "thread_ts"} {
			if value, ok := first[key]; ok {
				message[key] = value
			}
		}
		if blocks, ok := answer["blocks"]; ok {
			message["blocks"] = blocks
		}
		return kit.Call(ctx, kit.Client, token, http.MethodPost, method, message, nil)
	}
	ask, err := h.QuestionTo(ctx, person, send, text)
	if err != nil {
		if _, ok := errors.AsType[assistant.Refusal](err); !ok {
			log.Printf("Pilot AI could not start an answer to a Slack mention: %v", err)
		}
		return
	}
	go ask(context.WithoutCancel(ctx))
}
