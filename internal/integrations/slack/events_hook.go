package slack

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"kam/internal/contracts/host"
	"kam/internal/integrations/slack/queries"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

// slackSetupChallenge answers Slack's address check while an app is being created. Slack sends it before kam
// has the signing secret, so it cannot be verified; the reply only repeats the caller's own value.
func (h handlers) slackSetupChallenge(c *gin.Context, ctx context.Context) bool {
	if _, err := h.store.GetSlackCommandSettings(ctx); !errors.Is(err, pgx.ErrNoRows) {
		return false
	}
	var envelope EventEnvelope
	if json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 4<<10)).Decode(&envelope) != nil ||
		envelope.Type != "url_verification" || envelope.Challenge == "" || len(envelope.Challenge) > 255 {
		h.web.Problem(c, http.StatusUnauthorized, "")
		return true
	}
	c.JSON(http.StatusOK, support.H{"challenge": envelope.Challenge})
	return true
}

func (h handlers) Events(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2300*time.Millisecond)
	defer cancel()
	if h.slackSetupChallenge(c, ctx) {
		return
	}
	body, settings, ok := h.verifiedSlackBody(c, ctx, commandLimit)
	if !ok {
		return
	}
	var envelope EventEnvelope
	if json.Unmarshal(body, &envelope) != nil {
		h.web.Problem(c, http.StatusBadRequest, "")
		return
	}
	if envelope.Type == "url_verification" && envelope.Challenge != "" && len(envelope.Challenge) <= 255 {
		c.JSON(http.StatusOK, support.H{"challenge": envelope.Challenge})
		return
	}
	if envelope.Type != "event_callback" || envelope.TeamID != settings.TeamID || !EventID.MatchString(envelope.EventID) {
		h.web.Problem(c, http.StatusForbidden, "")
		return
	}
	event := envelope.Event
	if ofChannel(event.Type, event.ChannelType) {
		h.channelEvent(c, ctx, body)
		return
	}
	if event.BotID != "" || event.Subtype != "" && event.Subtype != "file_share" || !kit.MemberID.MatchString(event.User) {
		if event.Type == "app_mention" {
			log.Printf("The Slack bot skipped a mention %s: subtype %q, from a bot %t", envelope.EventID, event.Subtype, event.BotID != "")
		}
		c.Status(http.StatusOK)
		return
	}
	if event.Type == "reaction_added" || event.Type == "reaction_removed" {
		if event.Item.Type != "message" {
			c.Status(http.StatusOK)
			return
		}
		h.reaction(c, ctx, slackReaction{Team: settings.TeamID, Member: event.User, Name: event.Reaction,
			Channel: event.Item.Channel, Message: event.Item.TS, Added: event.Type == "reaction_added"})
		return
	}
	direct := event.Type == "message" && event.ChannelType == "im" && kit.DMID.MatchString(event.Channel)
	if !direct && (event.Type != "app_mention" || !ChannelID.MatchString(event.Channel)) || len(event.Text) > 12000 {
		if event.Type == "app_mention" {
			log.Printf("The Slack bot skipped a mention %s: channel accepted %t, %d characters", envelope.EventID, ChannelID.MatchString(event.Channel), len(event.Text))
		}
		c.Status(http.StatusOK)
		return
	}
	bot := ""
	for _, authorization := range envelope.Authorizations {
		if authorization.IsBot {
			bot = authorization.UserID
		}
	}
	if match := FirstMention.FindStringSubmatch(event.Text); bot == "" && !direct && match != nil {
		bot = match[1]
	}
	token, err := h.open(settings.SealedToken, TokenScope)
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	var chat Bot
	var at botPlace
	var reply botReply
	// The event is recorded with what it saved before anything is sent: a confirmation never describes what was not
	// stored, and a retry of an event that Slack got no answer for in time never answers the message again.
	err = h.plug.Host.InTx(ctx, func(work host.Tx) error {
		chat = h.NewBot(work, slackAccount{TeamID: settings.TeamID, SlackUserID: event.User})
		chat.Token = string(token)
		chat.Bot, chat.Until = bot, event.TS
		chat.Files = h.FileIDs(event.Files)
		if !direct {
			chat.Source = ThreadSource{Channel: event.Channel, Thread: event.Thread}
			if event.Thread == "" {
				chat.Source.Thread = event.TS
			}
		}
		at = botPlace{Channel: event.Channel, Member: event.User, Message: event.TS, Direct: direct, Files: pilotFiles(event.Files)}
		if MessageTS.MatchString(event.Thread) {
			at.Thread = event.Thread
		}
		chat.Place = at.session()
		claimed, err := chat.q().ClaimSlackItemAction(ctx, queries.ClaimSlackItemActionParams{TeamID: settings.TeamID, ViewID: envelope.EventID})
		if err != nil {
			h.web.Problem(c, http.StatusServiceUnavailable, "")
			return errAnswered
		}
		if claimed == 0 {
			c.Status(http.StatusOK)
			return errAnswered
		}
		reply, err = chat.Reply(ctx, plainText(event.Text, bot), direct)
		if err != nil {
			log.Printf("The Slack bot could not answer the message %s: %v", envelope.EventID, err)
			h.web.Problem(c, http.StatusServiceUnavailable, "")
			return errAnswered
		}
		return nil
	})
	if errors.Is(err, errAnswered) {
		return
	}
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	// The thread hears that it is synced after the person has their answer.
	defer func() { h.announceSynced(ctx, reply.Synced) }()
	if reply.Text == "" && reply.Ask == "" {
		if reply.React != "" {
			if err := at.react(ctx, string(token), reply.React, true); err != nil {
				log.Printf("The Slack bot could not react to a greeting: %v", err)
			}
		}
		c.Status(http.StatusOK)
		return
	}
	// Pilot AI answers once too, and when it can't start, the rules answer in its place, not beside it.
	if reply.Ask != "" {
		at.People = reply.People
		// The rules answer after all when Pilot can't start, in a change of their own: this one is committed.
		byRules := func(ctx context.Context) (botReply, error) {
			var answer botReply
			replied := false
			err := h.plug.Host.InTx(ctx, func(work host.Tx) error {
				rules := chat.RulesOnly()
				rules.work, rules.tx = work, work.Tx()
				var err error
				answer, err = rules.Reply(ctx, plainText(event.Text, bot), direct)
				if err != nil {
					return err
				}
				replied = true
				return nil
			})
			if err != nil && !replied {
				return botReply{}, err
			}
			if err == nil {
				h.announceSynced(ctx, answer.Synced)
			}
			return answer, err
		}
		h.askPilotAI(ctx, slackAccount{TeamID: settings.TeamID, SlackUserID: event.User}, string(token), at, reply, byRules)
		c.Status(http.StatusOK)
		return
	}
	method := "chat.postEphemeral"
	message := support.H{"channel": event.Channel, "text": support.Cut(reply.Text, 3000), "unfurl_links": false, "unfurl_media": false}
	if direct {
		method = "chat.postMessage"
	} else {
		message["user"] = event.User
	}
	if len(reply.Blocks) > 0 {
		message["blocks"] = reply.Blocks
	}
	if MessageTS.MatchString(event.Thread) {
		message["thread_ts"] = event.Thread
	}
	err = kit.Call(ctx, kit.Client, string(token), http.MethodPost, method, message, nil)
	if reply.Saved {
		if err != nil {
			log.Printf("The Slack bot saved a message but could not confirm it: %v", err)
		}
		c.Status(http.StatusOK)
		return
	}
	if err != nil {
		if code, ok := err.(kit.APIError); ok && (code == "user_not_in_channel" || code == "channel_not_found" || code == "not_in_channel" || code == "cannot_reply_to_message") {
			c.Status(http.StatusOK)
			return
		}
		log.Printf("The Slack bot could not send its answer to %s: %v", envelope.EventID, err)
		// Nothing was saved, so Slack's retry may answer instead.
		release := queries.ReleaseSlackItemActionParams{TeamID: settings.TeamID, ViewID: envelope.EventID}
		if err := h.store.ReleaseSlackItemAction(context.WithoutCancel(ctx), release); err != nil {
			log.Printf("The Slack bot could not take back the event %s: %v", envelope.EventID, err)
		}
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	c.Status(http.StatusOK)
}
