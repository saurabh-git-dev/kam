package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"
)

var slackResponsePath = regexp.MustCompile(`^/(actions|commands)/([A-Z0-9]+)/[A-Za-z0-9._-]+/[A-Za-z0-9._-]+$`)

func CardResponseURL(raw, team string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != "hooks.slack.com" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil
	}
	parts := slackResponsePath.FindStringSubmatch(u.EscapedPath())
	if len(parts) != 3 || parts[2] != team {
		return nil
	}
	return u
}

func ReplaceCard(ctx context.Context, client *http.Client, destination *url.URL, message support.H) error {
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, destination.String(), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return errors.New("Slack did not replace the card")
	}
	return nil
}

// The blocks with the buttons of a card of one work item, which can be drawn again. Slack doesn't send back a private
// message with a click, so the block is all that tells a card from a notification or a reply with the same buttons.
const (
	cardBlock       = "pilot_card"
	cardStatusBlock = "pilot_card_status"
)

// Slack refuses a form with more than 3,000 characters of private_metadata.
const responseURLLimit = 1000

// cardPlace is where a card is, kept in the form that its button opens to draw the card again after saving. In direct
// messages it is a message of the bot, which the bot may always edit. Anywhere else only one person sees it, and only the
// address in URL can replace it, which Slack takes for 30 minutes and 5 times.
type cardPlace struct {
	Channel string `json:"channel,omitempty"`
	TS      string `json:"ts,omitempty"`
	URL     string `json:"url,omitempty"`
}

// card is the place of the card whose button was clicked. It is empty for any other message.
func (p InteractionPayload) card() cardPlace {
	if len(p.Actions) != 1 || !strings.HasPrefix(p.Actions[0].BlockID, cardBlock) || !p.replaceable() {
		return cardPlace{}
	}
	if !p.Container.Ephemeral && MessageTS.MatchString(p.Message.TS) {
		return cardPlace{Channel: p.Channel.ID, TS: p.Message.TS}
	}
	if len(p.ResponseURL) > responseURLLimit {
		return cardPlace{}
	}
	return cardPlace{URL: p.ResponseURL}
}

// replaceable reports whether only the person who clicked sees the message.
func (p InteractionPayload) replaceable() bool {
	return p.Container.Type == "message" && (p.Container.Ephemeral || kit.DMID.MatchString(p.Channel.ID))
}

func privateCard(text string, blocks []support.H) support.H {
	return support.H{"text": text, "blocks": blocks, "unfurl_links": false, "unfurl_media": false}
}

// redrawCard shows a saved change on the card whose form it came from. The change is saved already, so a card that
// Slack no longer lets kam replace stays as it is.
func (h Hub) redrawCard(ctx context.Context, account slackAccount, card cardPlace, search, activity string) {
	posted := kit.DMID.MatchString(card.Channel) && MessageTS.MatchString(card.TS)
	destination := CardResponseURL(card.URL, account.TeamID)
	if !posted && destination == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	text, blocks, err := h.freshCard(ctx, account, search, activity)
	if err == nil {
		message := privateCard(text, blocks)
		if posted {
			err = h.updateCard(ctx, card, message)
		} else {
			message["replace_original"] = true
			err = ReplaceCard(ctx, kit.Client, destination, message)
		}
	}
	// The address in a failed call lets anyone write to the card, so it stays out of the log.
	if failed, ok := errors.AsType[*url.Error](err); ok {
		err = failed.Err
	}
	if err != nil {
		log.Printf("Could not redraw the Slack card of %s: %v", search, err)
	}
}

func (h Hub) updateCard(ctx context.Context, card cardPlace, message support.H) error {
	token, err := PilotChat{Hub: h}.botToken(ctx)
	if err != nil {
		return err
	}
	message["channel"], message["ts"] = card.Channel, card.TS
	return kit.Call(ctx, kit.Client, token, http.MethodPost, "chat.update", message, nil)
}
