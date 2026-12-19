package slack

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"

	kit "kam/internal/libs/slack"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/jackc/pgx/v5"
)

// AccountPrompt asks someone whose Slack account is not linked to connect it, in tx when there is one.
func (h Hub) AccountPrompt(ctx context.Context, tx pgx.Tx, account slackAccount, requested bool) (string, []support.H, error) {
	_, err := h.actor(ctx, tx, account.TeamID, account.SlackUserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return h.slackConnectMessage(account)
	}
	if err != nil {
		return "", nil, err
	}
	if requested {
		return "Your Slack account is already connected to " + product.Name + ".", nil, nil
	}
	return "", nil, nil
}

func (h Hub) slackConnectMessage(account slackAccount) (string, []support.H, error) {
	grant, err := json.Marshal(slackConnectGrant{Team: account.TeamID, User: account.SlackUserID, ExpiresAt: time.Now().Add(15 * time.Minute).Unix()})
	if err != nil {
		return "", nil, err
	}
	sealed := h.seal(string(grant), ConnectScope)
	link := h.plug.Origin + "/connect/slack#slack-connect=" + base64.RawURLEncoding.EncodeToString(sealed)
	text := "Connect your " + product.Name + " account to use Pilot."
	return text, []support.H{
		{"type": "section", "text": kit.Plain(text)},
		{"type": "section", "text": support.H{"type": "mrkdwn", "text": "<" + link + "|Connect " + product.Name + " account>"},
			"accessory": support.H{"type": "button", "action_id": "pilot_connect", "text": kit.Plain("Connect"), "url": link}},
	}, nil
}
