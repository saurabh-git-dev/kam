package slack

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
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

// What an answer changes in kam comes as its own message under it: one line a step, and the controls of one step at a
// time: Apply and Dismiss on the first that waits for the person, or else Undo on the last one done. A press redraws
// that message in place.

const planAction = "pilot_plan"

// planShown is the most steps a plan shows; the rest are in kam.
const planShown = 10

type planValue struct {
	Session uuid.UUID `json:"s"`
	Step    uuid.UUID `json:"a"`
	Until   int64     `json:"u"`
}

var stepMarks = map[string]string{"open": "○", "waiting": "◌", "applied": "✓", "dismissed": "✕", "cancelled": "✕", "failed": icon.Problem.Emoji, "undone": "↺", "expired": "✕"}

// planMessage is the plan of an answer, with a note under it when the press on a step did nothing. Buttons come only
// where Slack can send their presses.
func planMessage(base string, session uuid.UUID, decided assistant.Decided, pressed uuid.UUID, buttons bool, now time.Time) []support.H {
	link := base + "/pilot?chat=" + session.String()
	blocks := []support.H{{"type": "context", "elements": []support.H{{"type": "mrkdwn", "text": "Pilot's plan. <" + link + "|Open in " + product.Name + "> for every detail."}}}}
	until := lasts(now, answerLife)
	controlled := -1
	for i, step := range decided.Plan {
		if step.State == "open" {
			controlled = i
			break
		}
		if step.State == "applied" {
			controlled = i
		}
	}
	for i, step := range decided.Plan {
		if i == planShown {
			blocks = append(blocks, kit.Note("And more steps, in "+product.Name+"."))
			break
		}
		line := stepMarks[step.State] + " " + wikiLinks.ReplaceAllString(step.Line, "]("+base+"/wiki?page=$1)")
		if step.Direct && step.State == "applied" {
			line += " · done by Pilot"
		}
		blocks = append(blocks, kit.RichBlock(kit.Markdown(line)...))
		if step.Note != "" {
			blocks = append(blocks, kit.Note(step.Note))
		}
		raw, _ := json.Marshal(planValue{Session: session, Step: step.ID, Until: until}) // Plain fields always marshal.
		var elements []support.H
		switch step.State {
		case "open":
			elements = []support.H{Button(planAction+":apply", string(raw), "Apply"), Button(planAction+":dismiss", string(raw), "Dismiss")}
		case "applied":
			elements = []support.H{Button(planAction+":undo", string(raw), "Undo")}
		}
		if buttons && i == controlled {
			blocks = append(blocks, support.H{"type": "actions", "elements": elements})
		}
	}
	if decided.Problem != "" {
		blocks = append(blocks, kit.Note(icon.Problem.Mark(decided.Problem)))
	}
	raw, _ := json.Marshal(planValue{Session: session, Step: pressed, Until: until})
	offer := map[string]support.H{"undo_anyway": Button(planAction+":undo_anyway", string(raw), "Undo anyway"),
		"show_current": Button(planAction+":refresh", string(raw), "Show current values")}[decided.Offer]
	switch {
	case decided.Offer == "ask_again":
		blocks = append(blocks, kit.Note("Ask Pilot again to go on from here."))
	case buttons && offer != nil && pressed != uuid.Nil:
		blocks = append(blocks, support.H{"type": "actions", "elements": []support.H{offer}})
	}
	return blocks
}

func (h handlers) pressPlan(c *gin.Context, ctx context.Context, actor slackAccount, payload InteractionPayload) {
	var value planValue
	back := CardResponseURL(payload.ResponseURL, actor.TeamID)
	press := strings.TrimPrefix(payload.Actions[0].ID, planAction+":")
	if json.Unmarshal([]byte(payload.Actions[0].Value), &value) != nil || value.Session == uuid.Nil || value.Step == uuid.Nil || back == nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	c.Status(http.StatusOK)
	reply := func(message support.H) {
		if err := ReplaceCard(ctx, kit.Client, back, message); err != nil {
			log.Printf("Pilot's plan could not be changed in Slack: %v", err)
		}
	}
	if expired(value.Until, time.Now()) {
		reply(expiredButtons(payload))
		return
	}
	person, err := h.actor(ctx, nil, actor.TeamID, actor.SlackUserID)
	var decided assistant.Decided
	if err == nil {
		decided, err = h.core.Assistant().Decide(ctx, person, assistant.Pressed{Session: value.Session, Step: value.Step, Press: press})
	}
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		reply(withoutButtons(payload, icon.Problem.Mark("This plan is no longer there.")))
	case err != nil:
		log.Printf("A step of Pilot's plan could not be carried out from Slack: %v", err)
		reply(support.H{"response_type": "ephemeral", "replace_original": false, "text": icon.Problem.Mark(product.Name + " is unavailable. Try again shortly.")})
	default:
		reply(support.H{"replace_original": true, "text": "Pilot's plan", "blocks": planMessage(h.plug.Origin, value.Session, decided, value.Step, true, time.Now())})
	}
}
