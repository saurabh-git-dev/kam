package slack

import (
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"kam/internal/contracts/host"
	"kam/internal/contracts/kit/icon"
	"kam/internal/contracts/points/pilot"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h handlers) slackAsk(c *gin.Context, ctx context.Context, actor slackAccount, command, responseURL, channel, text string) {
	text = strings.TrimSpace(Entities.Replace(text))
	back := CardResponseURL(responseURL, actor.TeamID)
	switch {
	case text == "":
		slackEphemeral(c, "Write your question for Pilot AI after `"+command+" ask`, such as `"+command+" ask what is blocked this week?`")
		return
	case utf8.RuneCountInString(text) > host.TextLimit || strings.ContainsRune(text, 0):
		slackEphemeral(c, "This question is too long.")
		return
	case back == nil:
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	person, err := h.asker(ctx, actor.TeamID, actor.SlackUserID)
	if err == nil && !person.MayAsk {
		slackEphemeral(c, "Your role in "+product.Name+" does not include Pilot AI. Ask an admin for it.")
		return
	}
	var ask func(context.Context)
	if err == nil {
		ask, err = h.ask(ctx, person, text, nil, askOrigin{Reply: back.String(), Team: actor.TeamID, Private: true}, h.commandAt(ctx, channel))
	}
	if refusal, ok := errors.AsType[pilot.Refusal](err); ok {
		slackEphemeral(c, refusal.Message)
		return
	}
	if err != nil {
		log.Printf("Pilot AI could not start an answer in Slack: %v", err)
		slackEphemeral(c, product.Name+" is unavailable. Try again shortly.")
		return
	}
	slackEphemeral(c, "Pilot AI is looking into it. Only you will see the answer, and it appears here.")
	go ask(context.WithoutCancel(ctx))
}

// commandAt is where `/pilot ask` belongs, as if the person had written to the bot there: in a direct message with
// the bot it goes on in its session, and in a channel it starts one, as a message at the top does.
func (h Service) commandAt(ctx context.Context, channel string) askedAt {
	if DirectID.MatchString(channel) {
		return askedAt{Key: channel, Ongoing: true, Private: true}
	}
	// Each is its own session, under the channel, so that what the person said there a moment ago comes with it.
	return askedAt{Key: threadKey(channel, "ask-"+uuid.NewString()), Here: h.channelPlace(ctx, channel), Private: h.privateChannel(ctx, channel)}
}

// privateChannel says whether only a channel's members read it. One Slack can't tell of counts as private.
func (h Service) privateChannel(ctx context.Context, channel string) bool {
	if !ChannelID.MatchString(channel) {
		return true
	}
	token, err := Bot{Service: h}.botToken(ctx)
	if err != nil {
		return true
	}
	info, err := channelInfo(ctx, token, channel)
	return err != nil || info.IsPrivate
}

// channelPlace is the channel `/pilot ask` was used in, where a reminder asked for "here" posts: the command has no
// thread. A conversation the bot is not in, such as a direct message between people, has none: the bot can't post there.
func (h Service) channelPlace(ctx context.Context, channel string) *threadPlace {
	if !ChannelID.MatchString(channel) {
		return nil
	}
	token, err := Bot{Service: h}.botToken(ctx)
	if err != nil {
		return nil
	}
	info, err := channelInfo(ctx, token, channel)
	if err != nil || !info.IsMember {
		return nil
	}
	return &threadPlace{Channel: channel, Name: info.Name}
}

type slackChannel struct {
	Name      string `json:"name"`
	IsMember  bool   `json:"is_member"`
	IsPrivate bool   `json:"is_private"`
}

func channelInfo(ctx context.Context, token, channel string) (slackChannel, error) {
	var info struct {
		Channel slackChannel `json:"channel"`
	}
	err := kit.Call(ctx, kit.Client, token, http.MethodGet, "conversations.info?channel="+url.QueryEscape(channel), nil, &info)
	return info.Channel, err
}

// botPlace is where a mention the rules could not read was sent, and where Pilot AI's answer goes: the same
// thread, seen only by the person who asked, or the direct message.
type botPlace struct {
	Channel, Thread string
	Member          string // The person who asked.
	Message         string // Their message, which carries the bot's working reaction.
	Direct          bool
	People          map[string]string // The Slack members the message named, by name.
	Files           []pilot.File      // The files sent with their message.
	working         string            // In a direct message, the bot's message that becomes the answer.
}

// askPilotAI answers a mention the rules could not read. While Pilot works, 👀 is on the person's message, ⏳ while it
// waits for an earlier answer there, and ✅ or ⚠️ when it is done. A direct message also says it is looking into it,
// and that message becomes the answer; one that waits posts nothing. When Pilot can't start, the rules answer after
// all, under the reason; when it fails later, their buttons come with it.
func (h Service) askPilotAI(ctx context.Context, actor slackAccount, token string, at botPlace, fallback botReply, byRules func(context.Context) (botReply, error)) {
	person, err := h.asker(ctx, actor.TeamID, actor.SlackUserID)
	if err != nil || !person.MayAsk {
		if fallback.Text == "" {
			return
		}
		if err := at.post(ctx, token, fallback.Text, fallback.Blocks); err != nil {
			log.Printf("The Slack bot could not send its answer: %v", err)
		}
		return
	}
	from := askOrigin{Channel: at.Channel, Thread: at.Thread, Member: at.Member, Message: at.Message, Direct: at.Direct, Private: !at.Direct}
	if len(fallback.Blocks) > 1 {
		from.Fallback = fallback.Blocks[1:]
	}
	place := at.asked(ctx, token)
	// A message that comes while Pilot answers an earlier one there waits for it: ⏳ says so from the start, and
	// nothing is posted for it.
	waits := h.answering(ctx, person, fallback.Ask, place)
	if waits {
		from.Watching = at.react(ctx, token, "hourglass_flowing_sand", true) == nil
	} else {
		from.Watching = at.react(ctx, token, "eyes", true) == nil
		if at.Direct {
			at.working, err = at.postMessage(ctx, token, icon.Looking.Mark("Looking into it…"), nil)
			from.Working = at.working
		} else if !from.Watching {
			err = at.post(ctx, token, icon.Looking.Mark("Pilot is looking into this…"), nil)
		}
		if err != nil {
			log.Printf("The Slack bot could not say Pilot AI is working: %v", err)
		}
	}
	ask, err := h.ask(ctx, person, fallback.Ask, at.Files, from, place)
	if err != nil {
		if waits {
			_ = at.react(ctx, token, "hourglass_flowing_sand", false)
		}
		refusal, refused := errors.AsType[pilot.Refusal](err)
		if !refused {
			log.Printf("Pilot AI could not start an answer to a Slack mention: %v", err)
			refusal.Message = product.Name + " is unavailable. Try again shortly."
		}
		// Pilot never started, so nothing was done: the rules read the message, and their answer follows the reason.
		message := support.H{"text": refusal.Message}
		if reply, err := byRules(ctx); err != nil {
			log.Printf("The Slack bot's rules could not answer after Pilot AI: %v", err)
		} else if reply.Text != "" {
			from.Fallback = nil
			message["blocks"] = append([]support.H{textSection(reply.Text)}, reply.Blocks...)
			if len(reply.Blocks) > 0 {
				message["blocks"] = reply.Blocks
			}
		}
		if err := at.answer(ctx, token, message, true, from); err != nil {
			log.Printf("The Slack bot could not say why Pilot AI did not answer: %v", err)
		}
		return
	}
	go ask(context.WithoutCancel(ctx))
}

// answer posts Pilot's answer, or why there is none with the rules' own buttons, and marks the person's message done.
func (at botPlace) answer(ctx context.Context, token string, message support.H, failed bool, from askOrigin) error {
	text, _ := message["text"].(string)
	blocks, _ := message["blocks"].([]support.H)
	if failed {
		blocks = append(append([]support.H{textSection(icon.Problem.Mark(text))}, from.Fallback...), blocks...)
	}
	err := at.post(ctx, token, text, blocks)
	// The reactions only show progress: the answer is sent either way, so a reaction Slack refuses is left as it is.
	if from.Watching {
		_ = at.react(ctx, token, "eyes", false)
	}
	mark := "white_check_mark"
	if failed {
		mark = "warning"
	}
	_ = at.react(ctx, token, mark, true)
	return err
}

// asked is where a mention belongs. In a thread it is the thread's own conversation. At the top of a channel, the
// person's mentions there are one conversation that goes on, keyed by the channel and the person; the answer and a
// reminder asked for "here" go in the thread the message starts. A direct message is one conversation that goes on,
// with no place to post for everyone.
func (at botPlace) asked(ctx context.Context, token string) askedAt {
	if at.Direct {
		return at.session()
	}
	thread, among := at.Thread, at.session()
	if thread == "" {
		thread = at.Message
	}
	// The name only says where it goes; without it the place still works, and counts as private.
	info, err := channelInfo(ctx, token, at.Channel)
	return askedAt{Key: among.Key, Ongoing: among.Ongoing, Here: &threadPlace{Channel: at.Channel, Name: info.Name, Thread: thread, People: at.People},
		Private: err != nil || info.IsPrivate}
}

// session is the place's key among the person's sessions with Pilot, and whether it is one that goes on.
func (at botPlace) session() askedAt {
	switch {
	case at.Direct:
		return askedAt{Key: at.Channel, Ongoing: true, Private: true}
	case at.Thread == "":
		return askedAt{Key: topKey(at.Channel, at.Member), Ongoing: true}
	}
	return askedAt{Key: threadKey(at.Channel, at.Thread)}
}

// post sends a message to the place: in a direct message the one that said Pilot is looking into it becomes it.
func (at botPlace) post(ctx context.Context, token, text string, blocks []support.H) error {
	if at.Direct {
		if !MessageTS.MatchString(at.working) {
			_, err := at.postMessage(ctx, token, text, blocks)
			return err
		}
		message := at.message(text, blocks)
		message["ts"] = at.working
		err := kit.Call(ctx, kit.Client, token, http.MethodPost, "chat.update", message, nil)
		// The message that said Pilot was looking into it is gone when the question waited: the answer is a new one.
		if answer, ok := errors.AsType[kit.APIError](err); ok && answer == "message_not_found" {
			_, err = at.postMessage(ctx, token, text, blocks)
		}
		return err
	}
	message := at.message(text, blocks)
	message["user"] = at.Member
	return kit.Call(ctx, kit.Client, token, http.MethodPost, "chat.postEphemeral", message, nil)
}

func (at botPlace) postMessage(ctx context.Context, token, text string, blocks []support.H) (string, error) {
	var sent struct {
		TS string `json:"ts"`
	}
	err := kit.Call(ctx, kit.Client, token, http.MethodPost, "chat.postMessage", at.message(text, blocks), &sent)
	return sent.TS, err
}

func (at botPlace) message(text string, blocks []support.H) support.H {
	message := support.H{"channel": at.Channel, "text": support.Cut(text, 3000), "unfurl_links": false, "unfurl_media": false}
	if len(blocks) > 0 {
		message["blocks"] = blocks
	}
	if MessageTS.MatchString(at.Thread) {
		message["thread_ts"] = at.Thread
	}
	return message
}

// react puts the bot's reaction on the person's message, or takes it off. An answer that leaves nothing to do is fine.
func (at botPlace) react(ctx context.Context, token, name string, add bool) error {
	method := "reactions.add"
	if !add {
		method = "reactions.remove"
	}
	err := kit.Call(ctx, kit.Client, token, http.MethodPost, method, support.H{"channel": at.Channel, "timestamp": at.Message, "name": name}, nil)
	if answer, ok := errors.AsType[kit.APIError](err); ok && (answer == "already_reacted" || answer == "no_reaction") {
		return nil
	}
	return err
}
