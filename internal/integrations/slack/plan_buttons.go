package slack

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"slices"
	"strconv"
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

// What an answer changes in kam is a part of its message. Each step names what it is about and what it does there.
// The steps that wait for the person are checkboxes, ticked, with one Apply and one Dismiss for the ticked ones; when
// none waits, Undo takes back the step done, or Undo all every step done, the last first. A press redraws the
// message in place.

const planAction = "pilot_plan"

// planShown is the most steps a plan shows; the rest are in kam. Slack takes no more checkboxes in one block.
const planShown = 10

// optionLimit is the most text Slack takes in a checkbox's label, and in the line under it.
const optionLimit = 75

type planValue struct {
	Session uuid.UUID `json:"s"`
	Step    uuid.UUID `json:"a"`
	Until   int64     `json:"u"`
	// All are the steps Undo all takes back, in that order.
	All []uuid.UUID `json:"all,omitempty"`
}

var stepMarks = map[string]string{"waiting": "◌", "applied": "✅", "dismissed": "✕", "cancelled": "✕", "failed": icon.Problem.Emoji, "undone": "↩️", "expired": "✕"}

// planMessage is the plan of an answer alone, for a message drawn before its parts were one.
func planMessage(base string, session uuid.UUID, decided assistant.Decided, pressed uuid.UUID, buttons bool, now time.Time) []support.H {
	return append(planBlocks(base, session, decided, pressed, buttons, now),
		support.H{"type": "context", "elements": []support.H{{"type": "mrkdwn", "text": "<" + base + "/pilot?chat=" + session.String() + "|Open in " + product.Name + ">"}}})
}

// planBlocks are the steps of an answer's plan, with a note under them when the press on a step did nothing. Without
// buttons, where Slack can't send their presses, the open steps are plain lines. The buttons that follow up on what
// was done, such as Move to Todo, come in the same row as Undo.
func planBlocks(base string, session uuid.UUID, decided assistant.Decided, pressed uuid.UUID, buttons bool, now time.Time, follow ...support.H) []support.H {
	until := lasts(now, answerLife)
	value := func(step uuid.UUID, all []uuid.UUID) string {
		raw, _ := json.Marshal(planValue{Session: session, Step: step, Until: until, All: all}) // Plain fields always marshal.
		return string(raw)
	}
	var open uuid.UUID
	var done []uuid.UUID
	waits := 0
	for _, step := range decided.Plan {
		switch {
		case step.State == "open" && open == uuid.Nil:
			open, waits = step.ID, btoi(!step.Offered)
		case step.State == "open":
			waits += btoi(!step.Offered)
		case step.State == "applied":
			done = append([]uuid.UUID{step.ID}, done...)
		}
	}
	var blocks []support.H
	if waits == 1 {
		blocks = append(blocks, pilotText("*1 change to confirm*"))
	} else if waits > 1 {
		blocks = append(blocks, pilotText("*"+strconv.Itoa(waits)+" changes to confirm*"))
	}
	var options, ticks []support.H
	// Steps that wait one after another are one group of checkboxes, so the plan keeps its order. What Pilot only
	// offers starts unticked.
	flush := func() {
		if len(options) > 0 {
			group := support.H{"type": "checkboxes", "action_id": planAction + ":pick", "options": options}
			if len(ticks) > 0 {
				group["initial_options"] = ticks
			}
			blocks = append(blocks, support.H{"type": "actions", "elements": []support.H{group}})
		}
		options, ticks = nil, nil
	}
	for i, step := range decided.Plan {
		if i == planShown {
			flush()
			blocks = append(blocks, kit.Note("And more steps, in "+product.Name+"."))
			break
		}
		line := wikiLinks.ReplaceAllString(step.Line, "]("+base+"/wiki?page=$1)")
		if step.State == "open" && buttons {
			label := step.Line
			if step.Offered {
				label = "Also: " + label
			}
			option := support.H{"text": support.H{"type": "plain_text", "text": support.Cut(label, optionLimit)}, "value": step.ID.String()}
			if details := strings.TrimSpace(step.Details + " " + step.Note); details != "" {
				option["description"] = support.H{"type": "plain_text", "text": support.Cut(details, optionLimit)}
			}
			options = append(options, option)
			if !step.Offered {
				ticks = append(ticks, option)
			}
			continue
		}
		flush()
		line = strings.TrimSpace(cmp.Or(stepMarks[step.State], "○") + " " + line)
		blocks = append(blocks, kit.RichBlock(kit.Markdown(line)...))
		if details := strings.TrimSpace(step.Details + " " + step.Note); details != "" {
			blocks = append(blocks, kit.Note(details))
		}
	}
	flush()
	switch {
	case !buttons:
	case open != uuid.Nil || len(done) > 0 || len(follow) > 0:
		var elements []support.H
		if open != uuid.Nil {
			elements = append(elements, Button(planAction+":apply", value(open, nil), "Apply"), Button(planAction+":dismiss", value(open, nil), "Dismiss"))
		}
		if len(done) == 1 {
			elements = append(elements, Button(planAction+":undo", value(done[0], nil), "Undo"))
		} else if len(done) > 1 {
			elements = append(elements, Button(planAction+":undo_all", value(done[0], done), "Undo all"))
		}
		elements = append(elements, follow...)
		blocks = append(blocks, support.H{"type": "actions", "elements": elements})
	}
	if decided.Problem != "" {
		blocks = append(blocks, kit.Note(icon.Problem.Mark(decided.Problem)))
	}
	offer := map[string]support.H{"undo_anyway": Button(planAction+":undo_anyway", value(pressed, nil), "Undo anyway"),
		"show_current": Button(planAction+":refresh", value(pressed, nil), "Show current values")}[decided.Offer]
	switch {
	case decided.Offer == "ask_again":
		blocks = append(blocks, kit.Note("Ask Pilot again to go on from here."))
	case buttons && offer != nil && pressed != uuid.Nil:
		blocks = append(blocks, support.H{"type": "actions", "elements": []support.H{offer}})
	}
	return blocks
}

// ticked is the steps whose checkboxes are ticked in a plan, and whether the plan has checkboxes at all.
func ticked(state FormState) ([]uuid.UUID, bool) {
	var steps []uuid.UUID
	has := false
	for _, block := range state.Values {
		picked, ok := block[planAction+":pick"]
		has = has || ok
		for _, one := range picked.Selections {
			if id, err := uuid.Parse(one.Value); err == nil {
				steps = append(steps, id)
			}
		}
	}
	return steps, has
}

// decide carries out a press on the steps it is for, in the plan's order unless kept, and stops at the first that
// can't be done.
func (h handlers) decide(ctx context.Context, person uuid.UUID, session uuid.UUID, press string, steps []uuid.UUID, kept bool) (assistant.Decided, uuid.UUID, error) {
	var decided assistant.Decided
	var last uuid.UUID
	for len(steps) > 0 {
		last, steps = steps[0], steps[1:]
		var err error
		if decided, err = h.core.Assistant().Decide(ctx, person, assistant.Pressed{Session: session, Step: last, Press: press}); err != nil || decided.Problem != "" {
			return decided, last, err
		}
		if kept {
			continue
		}
		at := func(id uuid.UUID) int {
			return slices.IndexFunc(decided.Plan, func(step assistant.Step) bool { return step.ID == id })
		}
		slices.SortFunc(steps, func(a, b uuid.UUID) int { return cmp.Compare(at(a), at(b)) })
	}
	return decided, last, nil
}

func (h handlers) pressPlan(c *gin.Context, ctx context.Context, actor slackAccount, payload InteractionPayload) {
	var value planValue
	back := CardResponseURL(payload.ResponseURL, actor.TeamID)
	press := strings.TrimPrefix(payload.Actions[0].ID, planAction+":")
	if press == "pick" { // A tick changes nothing until Apply or Dismiss is pressed.
		c.Status(http.StatusOK)
		return
	}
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
	steps := []uuid.UUID{value.Step}
	// Undo all takes back every step done, the last first, as Undo would one by one.
	all := press == "undo_all"
	if all && len(value.All) > 0 {
		press, steps = "undo", value.All
	} else if all {
		press = "undo"
	}
	if picked, has := ticked(payload.State); has && (press == "apply" || press == "dismiss") {
		if len(picked) == 0 {
			reply(support.H{"response_type": "ephemeral", "replace_original": false, "text": "Tick at least one change first."})
			return
		}
		// The button names the first step that waits, which goes first when it is ticked.
		slices.SortStableFunc(picked, func(a, b uuid.UUID) int { return cmp.Compare(btoi(a != value.Step), btoi(b != value.Step)) })
		steps = picked
	}
	person, err := h.actor(ctx, nil, actor.TeamID, actor.SlackUserID)
	var decided assistant.Decided
	last := value.Step
	if err == nil {
		decided, last, err = h.decide(ctx, person, value.Session, press, steps, all)
	}
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		reply(withoutButtons(payload, icon.Problem.Mark("This plan is no longer there.")))
	case err != nil:
		log.Printf("A step of Pilot's plan could not be carried out from Slack: %v", err)
		reply(support.H{"response_type": "ephemeral", "replace_original": false, "text": icon.Problem.Mark(product.Name + " is unavailable. Try again shortly.")})
	default:
		whole := h.redrawn(ctx, person, payload.Actions[0].BlockID, func(v *answerView) {
			v.Answer.Plan, v.Problem, v.Offer, v.Pressed = decided.Plan, decided.Problem, decided.Offer, last
		})
		if whole != nil {
			reply(whole)
			return
		}
		reply(support.H{"replace_original": true, "text": "Pilot's plan", "blocks": planMessage(h.plug.Origin, value.Session, decided, last, true, time.Now())})
	}
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}
