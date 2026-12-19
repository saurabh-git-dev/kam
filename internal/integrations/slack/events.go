package slack

import (
	"regexp"
)

const EventsPath = "/api/webhooks/slack/events"

var FirstMention = regexp.MustCompile(`<@([UW][A-Z0-9]{3,31})(?:\|[^>]*)?>`)

var EventID = regexp.MustCompile(`^Ev[A-Z0-9]{3,40}$`)

type EventEnvelope struct {
	Type      string `json:"type"`
	TeamID    string `json:"team_id"`
	Challenge string `json:"challenge"`
	EventID   string `json:"event_id"`
	Event     struct {
		Type        string      `json:"type"`
		User        string      `json:"user"`
		Channel     string      `json:"channel"`
		ChannelType string      `json:"channel_type"`
		Subtype     string      `json:"subtype"`
		Text        string      `json:"text"`
		BotID       string      `json:"bot_id"`
		Thread      string      `json:"thread_ts"`
		TS          string      `json:"ts"`
		Files       []slackFile `json:"files"`
		// Reaction is the name of the emoji of a reaction event, on Item.
		Reaction string `json:"reaction"`
		Item     struct {
			Type    string `json:"type"`
			Channel string `json:"channel"`
			TS      string `json:"ts"`
		} `json:"item"`
	} `json:"event"`
	Authorizations []struct {
		UserID string `json:"user_id"`
		IsBot  bool   `json:"is_bot"`
	} `json:"authorizations"`
}
