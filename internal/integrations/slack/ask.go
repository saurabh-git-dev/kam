package slack

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/contracts/assistant"
	"kam/internal/contracts/icon"
	"kam/internal/contracts/provider"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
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
var Surface = assistant.Surface{Label: "Slack", Post: postAnswer, Source: askSource,
	Shows: assistant.Shows{Buttons: true, Update: true, Private: true, TextLimit: slackAnswerLimit, Markup: "markdown"}}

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
	// Working is the bot's message in a direct message that becomes the answer, and Watching says 👀 is on the
	// person's message.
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
}

// threadKey names a thread of a channel, which a top-level message starts.
func threadKey(channel, thread string) string { return channel + "/" + thread }

// ask hands a message to Pilot.
func (h Hub) ask(ctx context.Context, person assistant.Asker, text string, from askOrigin, at askedAt) (func(context.Context), error) {
	here := at.Here
	message := assistant.Message{Asker: person, Text: text, Surface: Kind, Session: at.Session, PlaceKey: at.Key, Ongoing: at.Ongoing,
		Shared: !from.Direct, OnlyAsker: from.Private}
	var err error
	if message.Origin, err = json.Marshal(from); err != nil {
		return nil, err
	}
	if here != nil {
		if message.Place, err = json.Marshal(here); err != nil {
			return nil, err
		}
	}
	return h.core.Assistant().Ask(ctx, message)
}

func postAnswer(p *provider.Plug) func(ctx context.Context, post assistant.Post) (json.RawMessage, error) {
	return func(ctx context.Context, post assistant.Post) (json.RawMessage, error) {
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
		return nil, Bind(p).sendAnswer(ctx, from, here, post.Answer)
	}
}

// sendAnswer shows an answer where it was asked. Only the person who asked sees it there, and a link goes on in kam.
func (h Hub) sendAnswer(ctx context.Context, from askOrigin, here *threadPlace, answer assistant.Answer) error {
	link := h.plug.Origin + "/pilot?chat=" + answer.Session.String()
	message := support.H{"response_type": "ephemeral", "unfurl_links": false, "unfurl_media": false}
	// What the answer changes comes as its own message under it, so that a press redraws only the plan.
	var plan []support.H
	if len(answer.Plan) > 0 {
		plan = planMessage(h.plug.Origin, answer.Session, assistant.Decided{Plan: answer.Plan}, uuid.Nil, strings.HasPrefix(h.interactionURL(), "https://"), time.Now())
	}
	if answer.Progress {
		message["text"] = icon.Looking.Mark(answer.Text)
	} else if answer.Failed {
		message["text"] = answer.Text
		// Held, the messages wait in kam: the person runs them again or removes them.
		if answer.Held && strings.HasPrefix(h.interactionURL(), "https://") {
			message["blocks"] = []support.H{heldButtons(answer.Session, time.Now())}
		}
	} else {
		blocks := slackAnswer(h.plug.Origin, answer.Asked, answer.Text, link, from.Private)
		if strings.HasPrefix(h.interactionURL(), "https://") {
			blocks = append(blocks, reminderButtons(answer.Actions, here, time.Now())...)
			blocks = append(blocks, choiceButtons(answer.Session, answer.Choices, here, time.Now())...)
			// An answer that set a reminder only confirms it, which tells the channel nothing, nor does a question.
			if from.Private && here != nil && len(answer.Actions) == 0 && len(answer.Choices) == 0 {
				blocks = append(blocks, shareButton(answer.Session, *here, time.Now()))
			}
		}
		message["text"], message["blocks"] = support.Cut(answer.Text, 300), blocks
	}
	if from.Reply != "" {
		back := CardResponseURL(from.Reply, from.Team)
		if back == nil {
			return errors.New("slack: an answer has no address to go to")
		}
		if from.Replace && !answer.After {
			message["replace_original"] = true
		}
		if blocks, ok := message["blocks"].([]support.H); ok && answer.Failed {
			message["blocks"] = append([]support.H{pilotText(icon.Problem.Mark(answer.Text))}, blocks...)
		}
		if err := ReplaceCard(ctx, kit.Client, back, message); err != nil || len(plan) == 0 {
			return err
		}
		return ReplaceCard(ctx, kit.Client, back, support.H{"response_type": "ephemeral", "replace_original": false, "text": "Pilot's plan", "blocks": plan})
	}
	token, err := PilotChat{Hub: h}.botToken(ctx)
	if err != nil {
		return err
	}
	at := pilotPlace{Channel: from.Channel, Thread: from.Thread, Member: from.Member, Message: from.Message, Direct: from.Direct, working: from.Working}
	// What comes after the answer is a message of its own, and leaves the marks on the question as they are.
	if answer.After {
		at.working = ""
		text, _ := message["text"].(string)
		blocks, _ := message["blocks"].([]support.H)
		return at.post(ctx, token, text, blocks)
	}
	if err := at.answer(ctx, token, message, answer.Failed, from); err != nil || len(plan) == 0 {
		return err
	}
	at.working = ""
	return at.post(ctx, token, "Pilot's plan", plan)
}

var wikiLinks = regexp.MustCompile(`\]\(wiki:([0-9a-f-]{36})\)`)

func slackAnswer(base, question, text, link string, private bool) []support.H {
	text = wikiLinks.ReplaceAllString(text, "]("+base+"/wiki?page=$1)")
	note := "<" + link + "|Open in " + product.Name + "> to go on from here."
	if utf8.RuneCountInString(text) > slackAnswerLimit {
		text = support.Cut(text, slackAnswerLimit)
		// Stopping between lines keeps formatting marks in pairs.
		if end := strings.LastIndexByte(text, '\n'); end > len(text)/2 {
			text = text[:end] + "\n\n…"
		}
		note = "This is shortened. <" + link + "|Read the rest in " + product.Name + ">."
	}
	if private {
		note = "Only you can see this. " + note
	}
	blocks := []support.H{{"type": "context", "elements": []support.H{kit.Plain("You asked: " + support.Cut(strings.Join(strings.Fields(question), " "), 200))}}}
	if elements := kit.Markdown(text); len(elements) > 0 {
		blocks = append(blocks, kit.RichBlock(elements...))
	}
	return append(blocks, support.H{"type": "context", "elements": []support.H{{"type": "mrkdwn", "text": note}}})
}
