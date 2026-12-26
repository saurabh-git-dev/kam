package slack

import (
	"context"
	"encoding/json"
	"log"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"kam/internal/contracts/assistant"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
)

// `/pilot ask` answers in Slack, where only the person who asked sees it. The same question and answer are a private
// chat in kam, which core keeps: Pilot AI answers in core, and the bot shows the answer in Slack.

var Entities = strings.NewReplacer("&lt;", "<", "&gt;", ">", "&amp;", "&")

// slackAnswerLimit keeps one message well below what Slack accepts. The rest is in kam.
const slackAnswerLimit = 8000

// Question prepares an answer. Slack waits three seconds at most, so writing it happens later.
func (h Hub) Question(ctx context.Context, person assistant.Asker, back *url.URL, here *threadPlace, text string) (func(context.Context), error) {
	to := answerTo{Private: true, Here: here, Send: func(ctx context.Context, message support.H, _ bool) error {
		return ReplaceCard(ctx, kit.Client, back, message)
	}}
	return h.QuestionTo(ctx, person, to, text)
}

// answerTo is where an answer of Pilot AI goes. Private says it is seen only by the person who asked, among others,
// so the answer says so; a direct message needs no such note. Send learns whether Pilot failed to answer.
type answerTo struct {
	Private bool
	Send    func(ctx context.Context, message support.H, failed bool) error
	// Here is where a reminder asked for in the question can be posted for everyone, or nil where the bot can't post.
	Here *threadPlace
	// Chat goes on in one of the person's chats with Pilot, such as with the choice they pressed. Zero starts one.
	Chat uuid.UUID
}

// threadPlace is where Slack posts a reminder for everyone there, as kam keeps it: the channel, the thread when
// there is one, and the Slack members the question named, so the post can mention them.
type threadPlace struct {
	Channel string            `json:"channel"`
	Name    string            `json:"name,omitempty"` // The channel's name, without #.
	Thread  string            `json:"thread,omitempty"`
	People  map[string]string `json:"people,omitempty"` // Name → member.
}

func (h Hub) QuestionTo(ctx context.Context, person assistant.Asker, to answerTo, text string) (func(context.Context), error) {
	question := assistant.Question{Asker: person, Text: text, Chat: to.Chat, Where: assistant.Surface{Kind: Kind, Name: "Slack"}}
	if to.Here != nil {
		place, err := json.Marshal(to.Here)
		if err != nil {
			return nil, err
		}
		question.Where.Place = place
	}
	return h.core.Assistant().Ask(ctx, question, func(ctx context.Context, answer assistant.Answer) {
		link := h.plug.Origin + "/pilot?chat=" + answer.Chat.String()
		message := support.H{"response_type": "ephemeral", "unfurl_links": false, "unfurl_media": false}
		if answer.Failed {
			message["text"] = answer.Text
		} else {
			blocks := slackAnswer(h.plug.Origin, text, answer.Text, link, to.Private)
			if strings.HasPrefix(h.interactionURL(), "https://") {
				blocks = append(blocks, reminderButtons(answer.Actions, to.Here, time.Now())...)
				blocks = append(blocks, choiceButtons(answer.Chat, answer.Choices, to.Here, time.Now())...)
				// An answer that set a reminder only confirms it, which tells the channel nothing, nor does a question.
				if to.Private && to.Here != nil && len(answer.Actions) == 0 && len(answer.Choices) == 0 {
					blocks = append(blocks, shareButton(answer.Chat, *to.Here, time.Now()))
				}
			}
			message["text"], message["blocks"] = support.Cut(answer.Text, 300), blocks
		}
		if err := to.Send(ctx, message, answer.Failed); err != nil {
			log.Printf("An answer could not be sent to Slack (chat %s)", answer.Chat)
			h.plug.Note(ctx, "Sending an answer", err)
		}
	})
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
