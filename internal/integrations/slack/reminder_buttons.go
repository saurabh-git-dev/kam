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

// reminderButtons are a block of buttons for each reminder Pilot made or changed: change its time, cancel it, move it
// to one of the other two of here for everyone, here for the person alone and to them directly, and the other work
// items Pilot considered.
func reminderButtons(actions []assistant.Action, here *threadPlace) []support.H {
	var blocks []support.H
	// Every button carries where it was asked, so the answer it redraws still offers here. The names of the question
	// stay out: a button carries little, and only the thread is needed.
	var at *threadPlace
	if here != nil {
		at = &threadPlace{Channel: here.Channel, Name: here.Name, Thread: here.Thread}
	}
	for _, action := range actions {
		value := reminderValue{Reminder: action.Reminder, Place: at}
		var elements []support.H
		if action.Once {
			var options []support.H
			for _, choice := range chat.Snoozes {
				options = append(options, Option(reminderValue{Reminder: action.Reminder, Choice: choice, Place: at}.String(), snoozeWords[choice]))
			}
			elements = append(elements, support.H{"type": "static_select", "action_id": ReminderActionPrefix + "move", "placeholder": kit.Plain("Change time"), "options": options})
		}
		elements = append(elements, placeButtons(action, at)...)
		elements = append(elements, Button(ReminderActionPrefix+"cancel", value.String(), "Cancel"))
		blocks = append(blocks, support.H{"type": "actions", "elements": elements})
		if len(action.Others) == 0 {
			continue
		}
		var others []support.H
		for _, key := range action.Others {
			others = append(others, Button(ReminderActionPrefix+"item", reminderValue{Reminder: action.Reminder, Item: key, Place: at}.String(), "Use "+key))
		}
		blocks = append(blocks, kit.Note(icon.Guess.Mark("It is about "+action.Item+". Did you mean another one?")),
			support.H{"type": "actions", "elements": others})
	}
	return blocks
}

// placeButtons move a reminder to the two places it is not in now. Here is the place it was asked in, without which
// it can only go to the person directly.
func placeButtons(action assistant.Action, at *threadPlace) []support.H {
	place := func(choice, label string) support.H {
		return Button(ReminderActionPrefix+"place", reminderValue{Reminder: action.Reminder, Place: at, Choice: choice}.String(), label)
	}
	direct := place(directChoice, "To me directly")
	if at == nil {
		if action.Posted {
			return []support.H{direct}
		}
		return nil
	}
	everyone, onlyMe := place("", "Post here for everyone"), place(onlyMeChoice, "Here, only me")
	switch {
	case action.OnlyMe:
		return []support.H{everyone, direct}
	case action.Posted:
		return []support.H{onlyMe, direct}
	}
	return []support.H{everyone, onlyMe}
}

// The choices of a place button: here for the person alone, or to them directly. With neither, a button with a place
// posts it there for everyone, and one without sends it directly, as buttons made before the choices did.
const (
	onlyMeChoice = "only_me"
	directChoice = "direct"
)

// reminderAction changes a reminder from one of its buttons. Under Pilot's answer, the answer becomes the reminder as
// it is now, with the buttons that fit it, so a second press finds what the first one did; Snooze under a run, and
// anything refused, answers in a message of its own.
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
	text, card, err := h.changeReminder(ctx, actor, strings.TrimPrefix(pressed.ID, ReminderActionPrefix), value)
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
	if err == nil && card != nil {
		message = support.H{"replace_original": true, "text": text, "blocks": card}
	}
	if err := ReplaceCard(ctx, kit.Client, back, message); err != nil {
		log.Printf("The answer to a Slack reminder button could not be sent: %v", err)
	}
	c.Status(http.StatusOK)
}

// changeReminder does what the button says, and gives what changed and, for a button under Pilot's answer, the card
// that takes the answer's place.
func (h handlers) changeReminder(ctx context.Context, actor slackAccount, action string, value reminderValue) (string, []support.H, error) {
	person, err := h.actor(ctx, nil, actor.TeamID, actor.SlackUserID)
	if err != nil {
		return "", nil, err
	}
	var r chat.Reminder
	var done string
	switch action {
	case "snooze":
		_, err := h.core.SnoozeRun(ctx, person, value.Run, value.Choice)
		return icon.Reminder.Mark("Snoozed. It comes back " + strings.ToLower(snoozeWords[value.Choice][:1]) + snoozeWords[value.Choice][1:] + "."), nil, err
	case "move":
		r, err = h.core.MoveReminder(ctx, person, value.Reminder, value.Choice)
		done = "Moved to " + r.When + "."
	case "cancel":
		if r, err = h.core.CancelReminder(ctx, person, value.Reminder); err != nil {
			return "", nil, err
		}
		text := icon.Done.Mark("Cancelled “" + r.Title + "”. You can restore it on the Reminders page in " + product.Name + ".")
		return text, []support.H{{"type": "section", "text": support.H{"type": "mrkdwn", "text": slackEscape(text)}}}, nil
	case "item":
		r, err = h.core.SetReminderItem(ctx, person, value.Reminder, value.Item)
		done = "It is about " + r.Item + " now."
	case "place":
		var place json.RawMessage
		if value.Place != nil && value.Choice != directChoice && ChannelID.MatchString(value.Place.Channel) {
			if place, err = json.Marshal(value.Place); err != nil {
				return "", nil, err
			}
		}
		r, err = h.core.SetReminderPlace(ctx, person, value.Reminder, place, value.Choice == onlyMeChoice)
		done = placeWords(r)
	default:
		return "", nil, chat.ReminderRefusal{Message: "That button is no longer used."}
	}
	if err != nil {
		return "", nil, err
	}
	text := icon.Done.Mark(done)
	return text, reminderCard(r, text, value.Place), nil
}

// reminderCard is a reminder as it is now, under what just changed, with the buttons that fit it.
func reminderCard(r chat.Reminder, done string, at *threadPlace) []support.H {
	facts := r.Schedule
	if r.When != "" {
		facts += " · next " + r.When
	}
	where := "Comes to you directly: your inbox and your reminder channels."
	switch {
	case r.OnlyMe:
		where = "Shows here, only to you."
	case r.Posted:
		where = "Posted here for everyone, mentioning you."
	}
	if r.Item != "" {
		where += " About " + r.Item + "."
	}
	blocks := []support.H{
		kit.Note(done),
		{"type": "section", "text": support.H{"type": "mrkdwn", "text": icon.Reminder.Mark("*" + slackEscape(support.Cut(r.Title, 150)) + "*")}},
		kit.Note(facts),
		kit.Note(where),
	}
	action := assistant.Action{Reminder: r.ID, Once: r.Once, Posted: r.Posted, OnlyMe: r.OnlyMe, Item: r.Item}
	return append(blocks, reminderButtons([]assistant.Action{action}, at)...)
}

// placeWords say where a reminder goes now.
func placeWords(r chat.Reminder) string {
	switch {
	case r.OnlyMe:
		return "It will show here, only for you."
	case r.Posted:
		return "It will be posted here for everyone."
	}
	return "It will come to you directly."
}

// snoozeButton puts off a reminder's run that was just sent.
func snoozeButton(run int64) support.H {
	return Button(ReminderActionPrefix+"snooze", reminderValue{Run: run, Choice: "10m"}.String(), "Snooze 10 min")
}
