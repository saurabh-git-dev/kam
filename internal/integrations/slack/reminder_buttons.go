package slack

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"kam/internal/contracts/assistant"
	"kam/internal/contracts/chat"
	"kam/internal/contracts/icon"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// The buttons under a reminder and under Pilot's answer for a reminder it made: they change the reminder at once,
// without asking Pilot again, as the person who presses them, and only a reminder of theirs.

const ReminderActionPrefix = "reminder:"

// reminderValue is what a reminder's button carries.
type reminderValue struct {
	Reminder uuid.UUID    `json:"r,omitzero"`
	Run      int64        `json:"n,omitempty"`
	Choice   string       `json:"c,omitempty"`
	Item     string       `json:"i,omitempty"`
	Place    *threadPlace `json:"p,omitempty"`
}

func (v reminderValue) String() string {
	raw, _ := json.Marshal(v) // Plain fields always marshal.
	return string(raw)
}

var snoozeWords = map[string]string{"10m": "In 10 min", "1h": "In 1 hour", "3h": "In 3 hours", "tomorrow": "Tomorrow at 09:00"}

// reminderButtons are a block of buttons for each reminder Pilot made or changed: change its time, cancel it, post it
// here or to the person alone, and the other work items Pilot considered.
func reminderButtons(actions []assistant.Action, here *threadPlace) []support.H {
	var blocks []support.H
	for _, action := range actions {
		value := reminderValue{Reminder: action.Reminder}
		var elements []support.H
		if action.Once {
			var options []support.H
			for _, choice := range chat.Snoozes {
				options = append(options, Option(reminderValue{Reminder: action.Reminder, Choice: choice}.String(), snoozeWords[choice]))
			}
			elements = append(elements, support.H{"type": "static_select", "action_id": ReminderActionPrefix + "move", "placeholder": kit.Plain("Change time"), "options": options})
		}
		elements = append(elements, Button(ReminderActionPrefix+"cancel", value.String(), "Cancel"))
		switch {
		case action.Posted:
			elements = append(elements, Button(ReminderActionPrefix+"place", value.String(), "Only me instead"))
		case here != nil:
			// The names of the question stay out: a button carries little, and only the thread is needed.
			place := reminderValue{Reminder: action.Reminder, Place: &threadPlace{Channel: here.Channel, Name: here.Name, Thread: here.Thread}}
			elements = append(elements, Button(ReminderActionPrefix+"place", place.String(), "Post here instead"))
		}
		blocks = append(blocks, support.H{"type": "actions", "elements": elements})
		if len(action.Others) == 0 {
			continue
		}
		var others []support.H
		for _, key := range action.Others {
			others = append(others, Button(ReminderActionPrefix+"item", reminderValue{Reminder: action.Reminder, Item: key}.String(), "Use "+key))
		}
		blocks = append(blocks, kit.Note(icon.Guess.Mark("It is about "+action.Item+". Did you mean another one?")),
			support.H{"type": "actions", "elements": others})
	}
	return blocks
}

// reminderAction changes a reminder from one of its buttons, and says what changed where it was pressed.
func (h handlers) reminderAction(c *gin.Context, ctx context.Context, actor slackAccount, payload InteractionPayload) {
	pressed := payload.Actions[0]
	raw := pressed.Value
	if raw == "" {
		raw = pressed.Selected.Value
	}
	var value reminderValue
	back := CardResponseURL(payload.ResponseURL, actor.TeamID)
	if json.Unmarshal([]byte(raw), &value) != nil || back == nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	text, err := h.changeReminder(ctx, actor, strings.TrimPrefix(pressed.ID, ReminderActionPrefix), value)
	switch refusal, refused := errors.AsType[chat.ReminderRefusal](err); {
	case errors.Is(err, pgx.ErrNoRows):
		text = icon.Problem.Mark("Link your Slack account to " + product.Name + " first: say `connect` to me.")
	case errors.Is(err, chat.ErrNoReminder):
		text = icon.Problem.Mark("That reminder is not yours, or it no longer exists.")
	case refused:
		text = icon.Problem.Mark(refusal.Message)
	case err != nil:
		log.Printf("A Slack reminder button failed: %v", err)
		text = icon.Problem.Mark(product.Name + " is unavailable. Try again shortly.")
	}
	message := support.H{"response_type": "ephemeral", "replace_original": false, "text": text}
	if err := ReplaceCard(ctx, kit.Client, back, message); err != nil {
		log.Printf("The answer to a Slack reminder button could not be sent: %v", err)
	}
	c.Status(http.StatusOK)
}

func (h handlers) changeReminder(ctx context.Context, actor slackAccount, action string, value reminderValue) (string, error) {
	person, err := h.actor(ctx, nil, actor.TeamID, actor.SlackUserID)
	if err != nil {
		return "", err
	}
	var r chat.Reminder
	switch action {
	case "snooze":
		_, err := h.core.SnoozeRun(ctx, person, value.Run, value.Choice)
		return icon.Reminder.Mark("Snoozed. It comes back " + strings.ToLower(snoozeWords[value.Choice][:1]) + snoozeWords[value.Choice][1:] + "."), err
	case "move":
		if r, err = h.core.MoveReminder(ctx, person, value.Reminder, value.Choice); err == nil {
			return icon.Reminder.Mark("Moved to " + r.When + "."), nil
		}
	case "cancel":
		if r, err = h.core.CancelReminder(ctx, person, value.Reminder); err == nil {
			return icon.Done.Mark("Cancelled “" + r.Title + "”. You can restore it on the Reminders page in " + product.Name + "."), nil
		}
	case "item":
		if r, err = h.core.SetReminderItem(ctx, person, value.Reminder, value.Item); err == nil {
			return icon.Done.Mark("It is about " + r.Item + " now."), nil
		}
	case "place":
		var place json.RawMessage
		if value.Place != nil && ChannelID.MatchString(value.Place.Channel) {
			if place, err = json.Marshal(value.Place); err != nil {
				return "", err
			}
		}
		if r, err = h.core.SetReminderPlace(ctx, person, value.Reminder, place); err == nil && r.Posted {
			return icon.Done.Mark("It will be posted here for everyone."), nil
		} else if err == nil {
			return icon.Done.Mark("It will come to you alone."), nil
		}
	default:
		return "", chat.ReminderRefusal{Message: "That button is no longer used."}
	}
	return "", err
}

// snoozeButton puts off a reminder's run that was just sent.
func snoozeButton(run int64) support.H {
	return Button(ReminderActionPrefix+"snooze", reminderValue{Run: run, Choice: "10m"}.String(), "Snooze 10 min")
}
