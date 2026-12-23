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

// card is the address that replaces the card whose button was clicked, kept in the form it opens to draw the card again
// after saving. Slack takes it for 30 minutes and 5 times. It is empty for any other message.
func (p InteractionPayload) card() string {
	if len(p.Actions) != 1 || !strings.HasPrefix(p.Actions[0].BlockID, cardBlock) || !p.replaceable() || len(p.ResponseURL) > responseURLLimit {
		return ""
	}
	return p.ResponseURL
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
func (h Hub) redrawCard(ctx context.Context, account slackAccount, card, search, activity string) {
	destination := CardResponseURL(card, account.TeamID)
	if destination == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	text, blocks, err := h.freshCard(ctx, account, search, activity)
	if err == nil {
		message := privateCard(text, blocks)
		message["replace_original"] = true
		err = ReplaceCard(ctx, kit.Client, destination, message)
	}
	// The address in a failed call lets anyone write to the card, so it stays out of the log.
	if failed, ok := errors.AsType[*url.Error](err); ok {
		err = failed.Err
	}
	if err != nil {
		log.Printf("Could not redraw the Slack card of %s: %v", search, err)
	}
}
