package slack

import (
	"context"
	"log"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"kam/internal/contracts/assistant"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"
)

// `/pilot ask` answers in Slack, where only the person who asked sees it. The same question and answer are a private
// chat in kam, which core keeps: Pilot AI answers in core, and the bot shows the answer in Slack.

var Entities = strings.NewReplacer("&lt;", "<", "&gt;", ">", "&amp;", "&")

// PilotCategory is what Pilot's answers in Slack are listed under among the person's chats in kam. Each answer is
// its own chat.
const PilotCategory = "Slack"

// slackAnswerLimit keeps one message well below what Slack accepts. The rest is in kam.
const slackAnswerLimit = 8000

// Question prepares an answer. Slack waits three seconds at most, so writing it happens later.
func (h Hub) Question(ctx context.Context, person assistant.Asker, back *url.URL, text string) (func(context.Context), error) {
	return h.QuestionTo(ctx, person, func(ctx context.Context, message support.H) error { return ReplaceCard(ctx, kit.Client, back, message) }, text)
}

func (h Hub) QuestionTo(ctx context.Context, person assistant.Asker, send func(context.Context, support.H) error, text string) (func(context.Context), error) {
	question := assistant.Question{Asker: person, Text: text, Where: assistant.Surface{Kind: Kind, Name: "Slack"}, Category: PilotCategory}
	return h.core.Assistant().Ask(ctx, question, func(ctx context.Context, answer assistant.Answer) {
		link := h.plug.Origin + "/pilot?chat=" + answer.Chat.String()
		message := support.H{"response_type": "ephemeral", "unfurl_links": false, "unfurl_media": false}
		if answer.Failed {
			message["text"] = answer.Text
		} else {
			message["text"], message["blocks"] = support.Cut(answer.Text, 300), slackAnswer(h.plug.Origin, text, answer.Text, link)
		}
		if err := send(ctx, message); err != nil {
			log.Printf("An answer could not be sent to Slack (chat %s)", answer.Chat)
			h.plug.Note(ctx, "Sending an answer", err)
		}
	})
}

var wikiLinks = regexp.MustCompile(`\]\(wiki:([0-9a-f-]{36})\)`)

func slackAnswer(base, question, text, link string) []support.H {
	text = wikiLinks.ReplaceAllString(text, "]("+base+"/wiki?page=$1)")
	note := "Only you can see this. <" + link + "|Open in " + product.Name + "> to go on from here."
	if utf8.RuneCountInString(text) > slackAnswerLimit {
		text = support.Cut(text, slackAnswerLimit)
		// Stopping between lines keeps formatting marks in pairs.
		if end := strings.LastIndexByte(text, '\n'); end > len(text)/2 {
			text = text[:end] + "\n\n…"
		}
		note = "This is shortened. <" + link + "|Read the rest in " + product.Name + ">. Only you can see this."
	}
	blocks := []support.H{{"type": "context", "elements": []support.H{kit.Plain("You asked: " + support.Cut(strings.Join(strings.Fields(question), " "), 200))}}}
	if elements := kit.Markdown(text); len(elements) > 0 {
		blocks = append(blocks, kit.RichBlock(elements...))
	}
	return append(blocks, support.H{"type": "context", "elements": []support.H{{"type": "mrkdwn", "text": note}}})
}
