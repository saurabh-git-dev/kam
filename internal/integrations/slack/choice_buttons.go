package slack

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"kam/internal/contracts/assistant"
	"kam/internal/contracts/icon"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// When Pilot asks the person to choose, its answer carries the choices as buttons. One pressed is their reply in the
// same chat: the answer becomes what they chose while Pilot works, then Pilot's next answer, in place.

const choiceAction = "pilot_choice"

// choiceLife is how long the choices work. Slack replaces a message only the person sees for 30 minutes after a press.
const choiceLife = 30 * time.Minute

type choiceValue struct {
	Chat   uuid.UUID    `json:"c"`
	Choice string       `json:"t"`
	Place  *threadPlace `json:"p,omitempty"`
	Until  int64        `json:"u"`
}

// choiceButtons are the choices Pilot offered, each a button that carries the chat, where it was asked without the
// names of the question, and when it stops working.
func choiceButtons(chat uuid.UUID, choices []string, here *threadPlace, now time.Time) []support.H {
	if len(choices) == 0 {
		return nil
	}
	var at *threadPlace
	if here != nil {
		at = &threadPlace{Channel: here.Channel, Name: here.Name, Thread: here.Thread}
	}
	until := now.Add(choiceLife).Unix()
	elements := make([]support.H, len(choices))
	for i, choice := range choices {
		raw, _ := json.Marshal(choiceValue{Chat: chat, Choice: choice, Place: at, Until: until}) // Plain fields always marshal.
		elements[i] = Button(choiceAction+":"+string(rune('0'+i)), string(raw), choice)
	}
	return []support.H{{"type": "actions", "elements": elements}}
}

func (h handlers) chooseAnswer(c *gin.Context, ctx context.Context, actor slackAccount, payload InteractionPayload) {
	var value choiceValue
	back := CardResponseURL(payload.ResponseURL, actor.TeamID)
	if json.Unmarshal([]byte(payload.Actions[0].Value), &value) != nil || back == nil || value.Chat == uuid.Nil || value.Choice == "" ||
		value.Place != nil && (!ChannelID.MatchString(value.Place.Channel) || value.Place.Thread != "" && !MessageTS.MatchString(value.Place.Thread)) {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	c.Status(http.StatusOK)
	replace := func(text string) {
		if err := ReplaceCard(ctx, kit.Client, back, support.H{"replace_original": true, "text": text}); err != nil {
			log.Printf("A Pilot answer could not be replaced in Slack: %v", err)
		}
	}
	if time.Now().Unix() > value.Until {
		replace(icon.Problem.Mark("These choices have expired. Ask Pilot again."))
		return
	}
	person, err := h.asker(ctx, actor.TeamID, actor.SlackUserID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		replace(icon.Problem.Mark("Link your Slack account to " + product.Name + " first: say `connect` to me."))
		return
	case err != nil:
		log.Printf("A Pilot choice could not find its person: %v", err)
		replace(icon.Problem.Mark(product.Name + " is unavailable. Try again shortly."))
		return
	}
	to := answerTo{Private: true, Here: value.Place, Chat: value.Chat, Send: func(ctx context.Context, message support.H, _ bool) error {
		message["replace_original"] = true
		return ReplaceCard(ctx, kit.Client, back, message)
	}}
	answer, err := h.QuestionTo(ctx, person, to, value.Choice)
	if refusal, ok := errors.AsType[assistant.Refusal](err); ok {
		replace(icon.Problem.Mark(refusal.Message))
		return
	}
	if err != nil {
		log.Printf("Pilot could not go on in Slack: %v", err)
		replace(icon.Problem.Mark(product.Name + " is unavailable. Try again shortly."))
		return
	}
	replace(icon.Looking.Mark("You chose: " + value.Choice + ". Pilot is looking into it…"))
	go answer(context.WithoutCancel(ctx))
}
