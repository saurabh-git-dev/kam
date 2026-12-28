package slack

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// New work Pilot files by itself starts in the backlog when nothing says it was decided. Under the plan that made it,
// Move to Todo takes it on to the project's first to-do status while it is still in the backlog.

const todoAction = "pilot_todo"

type todoValue struct {
	Key   string `json:"k"`
	Until int64  `json:"u"`
}

// inBacklog are the work items a plan made that are still in a backlog status and that the person may change.
func (h Hub) inBacklog(ctx context.Context, person uuid.UUID, plan []assistant.Step) []string {
	var keys []string
	for _, step := range plan {
		if !step.Made || step.Item == "" || step.State != "applied" {
			continue
		}
		cards, _ := h.itemCards(ctx, person, []string{step.Item})
		if len(cards) == 1 && cards[0].StateGroup == "backlog" && cards[0].CanEdit {
			keys = append(keys, step.Item)
		}
	}
	return keys
}

// todoButtons move each work item that is still in the backlog on to Todo.
func todoButtons(keys []string, now time.Time) []support.H {
	if len(keys) == 0 {
		return nil
	}
	var elements []support.H
	for i, key := range keys[:min(len(keys), 5)] {
		label := "Move to Todo"
		if len(keys) > 1 {
			label = "Move " + key + " to Todo"
		}
		raw, _ := json.Marshal(todoValue{Key: key, Until: lasts(now, answerLife)}) // Plain fields always marshal.
		elements = append(elements, Button(fmt.Sprintf("%s:%d", todoAction, i), string(raw), label))
	}
	return []support.H{{"type": "actions", "elements": elements}}
}

func (h handlers) moveToTodo(c *gin.Context, ctx context.Context, actor slackAccount, payload InteractionPayload) {
	var value todoValue
	back := CardResponseURL(payload.ResponseURL, actor.TeamID)
	if json.Unmarshal([]byte(payload.Actions[0].Value), &value) != nil || back == nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	key, number := h.ParseWorkKey(value.Key)
	if key == "" {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	c.Status(http.StatusOK)
	reply := func(message support.H) {
		if err := ReplaceCard(ctx, kit.Client, back, message); err != nil {
			log.Printf("A Move to Todo could not be answered in Slack: %v", err)
		}
	}
	if expired(value.Until, time.Now()) {
		reply(expiredButtons(payload))
		return
	}
	person, err := h.actor(ctx, nil, actor.TeamID, actor.SlackUserID)
	var todo string
	if err == nil {
		todo, err = h.toTodo(ctx, actor, person, key, number, payload.Actions[0].Timestamp)
	}
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("A work item could not move to Todo from Slack: %v", err)
		}
		reply(support.H{"response_type": "ephemeral", "replace_original": false, "text": icon.Problem.Mark("You can't move " + value.Key + " now. Open it in " + product.Name + ".")})
		return
	}
	note := icon.Done.Mark(value.Key + " moved to " + todo + ".")
	if whole := h.redrawn(ctx, person, payload.Actions[0].BlockID, func(v *answerView) { v.PlanNote = note }); whole != nil {
		reply(whole)
		return
	}
	reply(withoutButtons(payload, note))
}

// toTodo moves a work item to its project's first to-do status, and names it.
func (h handlers) toTodo(ctx context.Context, actor slackAccount, person uuid.UUID, key string, number int64, at string) (string, error) {
	states, err := h.core.BoardStates(ctx, nil, person, key)
	if err != nil {
		return "", err
	}
	for _, state := range states {
		if state.Group == "unstarted" && state.CanEdit {
			return state.Name, h.SaveCardStatus(ctx, actor, key, number, state.ID, at, false)
		}
	}
	return "", pgx.ErrNoRows
}
