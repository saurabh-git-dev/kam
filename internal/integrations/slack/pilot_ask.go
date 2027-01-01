package slack

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/contracts/kit/icon"
	"kam/internal/contracts/points/pilot"
	"kam/internal/contracts/provider"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/google/uuid"
)

// `/pilot ask`, a mention the rules could not read and a choice pressed are answered by Pilot in Slack. The same
// question and answer are a session in kam, which core keeps: Pilot AI answers in core, and the bot shows the answer in
// Slack.

var Entities = strings.NewReplacer("&lt;", "<", "&gt;", ">", "&amp;", "&")

// slackAnswerLimit keeps one message well below what Slack accepts. The rest is in kam.
const slackAnswerLimit = 8000

// Surface is Slack as a place where people talk with Pilot: the answer goes under the message that asked.
var Surface = pilot.Surface{Label: "Slack", Post: postAnswer, Source: askSource, Mark: markAsked, File: openPilotFile,
	Shows: pilot.Shows{Buttons: true, Update: true, Private: true, Reacts: true, TextLimit: slackAnswerLimit, Markup: "markdown"}}

// askOrigin is where a message to Pilot was written in Slack, which kam keeps with the message: the answer goes there.
type askOrigin struct {
	// Reply is the address Slack gave a command or a button, of the team it came from. Replace says the answer takes
	// the place of what is shown there, rather than coming below it.
	Reply   string `json:"reply,omitempty"`
	Team    string `json:"team,omitempty"`
	Replace bool   `json:"replace,omitempty"`
	// A mention or a direct message to the bot.
	Channel string `json:"channel,omitempty"`
	Thread  string `json:"thread,omitempty"`
	Member  string `json:"member,omitempty"` // The person who asked.
	Message string `json:"message,omitempty"`
	Direct  bool   `json:"direct,omitempty"`
	// Working is the bot's message in a direct message that becomes the answer, and Watching says the bot's mark, 👀
	// or ⏳, is on the person's message.
	Working  string `json:"working,omitempty"`
	Watching bool   `json:"watching,omitempty"`
	// Private says that the person who asked is the only one who sees the answer among others.
	Private bool `json:"private,omitempty"`
	// Fallback is the rules' own buttons, shown with the reason when Pilot can't answer.
	Fallback []support.H `json:"fallback,omitempty"`
}

// askSource names the Slack message that a question came from, with a link to it when Slack has one.
func askSource(origin json.RawMessage) (string, string) {
	var from askOrigin
	if json.Unmarshal(origin, &from) != nil || from.Channel == "" || from.Message == "" {
		return "Slack", ""
	}
	label := "Slack, a message"
	if from.Direct {
		label = "Slack, a direct message"
	}
	return label, ThreadSource{Channel: from.Channel, Thread: cmp.Or(from.Thread, from.Message)}.Link(from.Message)
}

// threadPlace is where Slack posts a reminder for everyone there, as kam keeps it: the channel, the thread when
// there is one, and the Slack members the question named, so the post can mention them. It is the place of a session.
type threadPlace struct {
	Channel string            `json:"channel"`
	Name    string            `json:"name,omitempty"` // The channel's name, without #.
	Thread  string            `json:"thread,omitempty"`
	People  map[string]string `json:"people,omitempty"` // Name → member.
}

// askedAt is where in Slack a message to Pilot belongs. Key names the session's place: a thread, or a direct message
// with the bot, which goes on. Here is where a reminder asked for there can be posted for everyone, or nil where the
// bot can't post. Session goes on in one, such as with a choice pressed.
type askedAt struct {
	Key     string
	Ongoing bool
	Here    *threadPlace
	Session uuid.UUID
	// Private says only few read the place: a direct message, or a channel only its members read.
	Private bool
}

// threadKey names a thread of a channel, which a top-level message starts.
func threadKey(channel, thread string) string { return channel + "/" + thread }

// topKey names one person's conversation at the top of a channel. It sits under the channel, beside its threads.
func topKey(channel, member string) string { return channel + "/top-" + member }

// ask hands a message to Pilot, with the files that came with it.
func (h Service) ask(ctx context.Context, person pilot.Asker, text string, files []pilot.File, from askOrigin, at askedAt) (func(context.Context), error) {
	here := at.Here
	message := pilot.Message{Asker: person, Text: text, Surface: Kind, Session: at.Session, PlaceKey: at.Key, Ongoing: at.Ongoing,
		Shared: !from.Direct, OnlyAsker: from.Private, Private: at.Private, Files: files}
	var err error
	if message.Origin, err = json.Marshal(from); err != nil {
		return nil, err
	}
	if here != nil {
		if message.Place, err = json.Marshal(here); err != nil {
			return nil, err
		}
	}
	return h.pilot.Service().Ask(ctx, message)
}

// answering says whether Pilot answers an earlier message at the place now, so this one will wait. As it only
// chooses the first mark, a failure reads as not.
func (h Service) answering(ctx context.Context, person pilot.Asker, text string, at askedAt) bool {
	busy, err := h.pilot.Service().Answering(ctx, pilot.Message{Asker: person, Text: text, Surface: Kind, Session: at.Session, PlaceKey: at.Key, Ongoing: at.Ongoing})
	if err != nil {
		log.Printf("The Slack bot could not tell whether Pilot answers there: %v", err)
	}
	return busy
}

func postAnswer(p *provider.Plug) func(ctx context.Context, post pilot.Post) (json.RawMessage, error) {
	return func(ctx context.Context, post pilot.Post) (json.RawMessage, error) {
		var from askOrigin
		if err := json.Unmarshal(post.Origin, &from); err != nil {
			return nil, err
		}
		var here *threadPlace
		if len(post.Place) > 0 {
			if err := json.Unmarshal(post.Place, &here); err != nil {
				return nil, err
			}
		}
		h := NewService(p)
		kept, err := h.sendAnswer(ctx, post.Person, from, here, post.Answer)
		if err == nil && len(post.Taken) > 0 && !post.Answer.After && !post.Answer.Progress {
			if token, err := (Bot{Service: h}).botToken(ctx); err == nil {
				h.answeredTogether(ctx, token, post.Taken, post.Answer.Failed)
			}
		}
		if err != nil || kept == nil || post.Answer.Number == 0 {
			return nil, err
		}
		return kept.raw(), nil
	}
}

// sendAnswer shows an answer where it was asked, as one message, and gives what kam keeps of it to draw it again.
func (h Service) sendAnswer(ctx context.Context, person uuid.UUID, from askOrigin, here *threadPlace, answer pilot.Answer) (*answerKept, error) {
	buttons := strings.HasPrefix(h.interactionURL(), "https://")
	message := support.H{"response_type": "ephemeral", "unfurl_links": false, "unfurl_media": false}
	var kept *answerKept
	if greeting := greetingReaction(answer.Greeting); greeting != "" && strings.TrimSpace(answer.Text) == "" && len(answer.Plan) == 0 && len(answer.Actions) == 0 &&
		len(answer.Items) == 0 && len(answer.Choices) == 0 && !answer.Failed && !answer.After && !answer.Progress {
		return nil, h.greetBack(ctx, from, greeting)
	}
	switch {
	case answer.Progress:
		message["text"] = icon.Looking.Mark(answer.Text)
	case answer.Failed:
		message["text"] = answer.Text
		switch {
		// The results of several sub sessions come each under a heading, which is formatted as an answer's words are.
		case answer.After:
			message["blocks"], _ = answerWords(h.plug.Origin, answer.Text)
		// Held, the messages wait in kam: the person runs them again or removes them.
		case answer.Held && buttons:
			message["blocks"] = []support.H{heldButtons(answer.Session, time.Now())}
		}
	default:
		shown := keptOf(answer, from.Private, here)
		view := answerView{Answer: answer, Kept: shown, Reminders: h.reminders(ctx, person, shown)}
		view.Cards, view.States = h.itemCards(ctx, person, shown.Items)
		view.Backlog = h.inBacklog(ctx, person, answer.Plan)
		message["text"], message["blocks"] = h.answerMessage(view, buttons, time.Now())
		kept = &shown
	}
	if from.Reply != "" {
		back := CardResponseURL(from.Reply, from.Team)
		if back == nil {
			return nil, errors.New("slack: an answer has no address to go to")
		}
		if from.Replace && !answer.After {
			message["replace_original"] = true
		}
		if blocks, ok := message["blocks"].([]support.H); ok && answer.Failed && !answer.After {
			message["blocks"] = append([]support.H{textSection(icon.Problem.Mark(answer.Text))}, blocks...)
		}
		return kept, ReplaceCard(ctx, kit.Client, back, message)
	}
	token, err := Bot{Service: h}.botToken(ctx)
	if err != nil {
		return nil, err
	}
	at := botPlace{Channel: from.Channel, Thread: from.Thread, Member: from.Member, Message: from.Message, Direct: from.Direct, working: from.Working}
	text, _ := message["text"].(string)
	blocks, _ := message["blocks"].([]support.H)
	// What comes after the answer is a message of its own, and leaves the marks on the question as they are.
	if answer.After {
		at.working = ""
		return kept, at.post(ctx, token, text, blocks)
	}
	return kept, at.answer(ctx, token, message, answer.Failed, from)
}

// reminders are the reminders an answer made, as they are now. One that can't be read is left out of the message.
func (h Service) reminders(ctx context.Context, person uuid.UUID, kept answerKept) map[uuid.UUID]host.Reminder {
	shown := map[uuid.UUID]host.Reminder{}
	for _, one := range kept.Reminders {
		r, err := h.as(person).Reminders.Reminder(ctx, one.ID)
		if err != nil {
			log.Printf("A reminder of Pilot's answer could not be read for Slack: %v", err)
			continue
		}
		shown[one.ID] = r
	}
	return shown
}
