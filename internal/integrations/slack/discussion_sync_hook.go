package slack

import (
	"context"
	"encoding/json"
	"log"
	"net/http"

	"kam/internal/contracts/host"
	kit "kam/internal/libs/slack"

	"github.com/gin-gonic/gin"
)

// channelEvent is a message of a channel, a change of one, or someone joining or leaving a channel.
type channelEvent struct {
	slackMessage
	Type            string        `json:"type"`
	Channel         string        `json:"channel"`
	DeletedTS       string        `json:"deleted_ts"`
	Message         *slackMessage `json:"message"`
	PreviousMessage *slackMessage `json:"previous_message"`
}

// ofChannel says whether an event is about the messages or members of a public or private channel, which only the
// sync of discussions reads. A direct message and a mention are the bot's.
func ofChannel(kind, channelType string) bool {
	return kind == "message" && (channelType == "channel" || channelType == "group") || kind == "member_joined_channel" || kind == "member_left_channel"
}

// channelChange is what an event of a channel asks core to do: store a message, or delete one.
type channelChange struct {
	save   *slackMessage
	delete string
	// thread is the thread the message is in, by which core says whether it is synced.
	thread string
}

// change reads what a message event changes. It is empty for Slack's own notices and anything else kam does not store.
func (event channelEvent) change() channelChange {
	switch event.Subtype {
	case "message_deleted":
		if event.PreviousMessage == nil || !MessageTS.MatchString(event.DeletedTS) {
			return channelChange{}
		}
		return channelChange{delete: event.DeletedTS, thread: event.PreviousMessage.thread()}
	case "message_changed":
		if event.Message == nil {
			return channelChange{}
		}
		// Slack leaves a deleted message that has replies in place, as a notice of its own.
		if event.Message.Subtype == "tombstone" && MessageTS.MatchString(event.Message.TS) {
			return channelChange{delete: event.Message.TS, thread: event.Message.thread()}
		}
		if !event.Message.written() {
			return channelChange{}
		}
		return channelChange{save: event.Message, thread: event.Message.thread()}
	}
	if !event.written() {
		return channelChange{}
	}
	return channelChange{save: &event.slackMessage, thread: event.thread()}
}

// channelEvent stores what an event says of a channel: a message of a synced channel or thread, new, edited or
// deleted, and who joined or left. Anything that is not synced is answered at once. No model runs for it.
func (h handlers) channelEvent(c *gin.Context, ctx context.Context, body []byte) {
	var envelope struct {
		Event channelEvent `json:"event"`
	}
	if json.Unmarshal(body, &envelope) != nil || !ChannelID.MatchString(envelope.Event.Channel) {
		c.Status(http.StatusOK)
		return
	}
	event := envelope.Event
	connection, err := h.store.GetSlackWorkspaceConnection(ctx)
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	token, err := h.open(connection.SealedToken, TokenScope)
	if err != nil {
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	reader := workspaceReader{team: connection.TeamID, bot: connection.BotID, token: string(token)}
	var work func(host.DiscussionsInTx) error
	if event.Type == "message" {
		work, err = h.messageWork(ctx, reader, event)
	} else if kit.MemberID.MatchString(event.User) {
		// Slack is asked for the member's name before the unit of work, not in it.
		member := reader.person(ctx, event.User)
		work = func(discussions host.DiscussionsInTx) error {
			if event.Type == "member_left_channel" {
				return discussions.RemoveMember(ctx, event.Channel, member)
			}
			return discussions.AddMember(ctx, event.Channel, member)
		}
	}
	if err == nil && work != nil {
		err = h.plug.Host.InTx(ctx, func(unit host.Tx) error { return work(unit.Discussions()) })
	}
	if err != nil {
		log.Printf("A Slack event of a channel could not be stored: %v", err)
		// Slack sends it again.
		h.web.Problem(c, http.StatusServiceUnavailable, "")
		return
	}
	c.Status(http.StatusOK)
}

// messageWork is what to store of a message event, or nil when its channel or thread is not synced.
func (h handlers) messageWork(ctx context.Context, reader workspaceReader, event channelEvent) (func(host.DiscussionsInTx) error, error) {
	change := event.change()
	if change.thread == "" {
		return nil, nil
	}
	synced, err := h.threads.Synced(ctx, event.Channel, change.thread)
	if err != nil || !synced {
		return nil, err
	}
	if change.save == nil {
		return func(discussions host.DiscussionsInTx) error {
			return discussions.DeleteMessage(ctx, event.Channel, change.delete)
		}, nil
	}
	message := reader.message(ctx, *change.save)
	return func(discussions host.DiscussionsInTx) error {
		return discussions.SaveMessages(ctx, event.Channel, []host.DiscussionMessage{message})
	}, nil
}
