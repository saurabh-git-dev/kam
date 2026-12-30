package slack

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"kam/internal/contracts/kit/icon"
	"kam/internal/contracts/points/pilot"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// When Pilot could not answer, the messages it was asked wait in kam. Under "Not answered" the person runs them again,
// which is a new answer, or removes them.

type heldValue struct {
	Session uuid.UUID `json:"s"`
	Until   int64     `json:"u"`
}

func heldButtons(session uuid.UUID, now time.Time) support.H {
	raw, _ := json.Marshal(heldValue{Session: session, Until: lasts(now, answerLife)}) // Plain fields always marshal.
	return support.H{"type": "actions", "elements": []support.H{Button(heldAction+":again", string(raw), "Run again"),
		Button(heldAction+":remove", string(raw), "Remove")}}
}

func (h handlers) heldAnswer(c *gin.Context, ctx context.Context, actor slackAccount, payload InteractionPayload) {
	var value heldValue
	back := CardResponseURL(payload.ResponseURL, actor.TeamID)
	again := strings.HasSuffix(payload.Actions[0].ID, ":again")
	if json.Unmarshal([]byte(payload.Actions[0].Value), &value) != nil || value.Session == uuid.Nil || back == nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	c.Status(http.StatusOK)
	reply := func(message support.H) {
		if err := ReplaceCard(ctx, kit.Client, back, message); err != nil {
			log.Printf("A held Pilot answer could not be changed in Slack: %v", err)
		}
	}
	if expired(value.Until, time.Now()) {
		reply(expiredButtons(payload))
		return
	}
	person, err := h.actor(ctx, actor.TeamID, actor.SlackUserID)
	var run func(context.Context)
	if err == nil && again {
		run, err = h.pilot.Service().RunAgain(ctx, person, value.Session)
	} else if err == nil {
		err = h.pilot.Service().RemoveHeldMessages(ctx, person, value.Session)
	}
	refusal, refused := errors.AsType[pilot.Refusal](err)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		reply(withoutButtons(payload, icon.Problem.Mark("Nothing waits for Pilot there any more.")))
	case refused:
		reply(support.H{"response_type": "ephemeral", "replace_original": false, "text": icon.Problem.Mark(refusal.Message)})
	case err != nil:
		log.Printf("A held Pilot answer could not be run again or removed: %v", err)
		reply(support.H{"response_type": "ephemeral", "replace_original": false, "text": icon.Problem.Mark(product.Name + " is unavailable. Try again shortly.")})
	case again:
		reply(withoutButtons(payload, icon.Looking.Mark("Pilot is looking into it again…")))
		go run(context.WithoutCancel(ctx))
	default:
		reply(withoutButtons(payload, icon.Done.Mark("Removed. Pilot will not answer it.")))
	}
}
