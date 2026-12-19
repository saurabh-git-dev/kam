package slack

import (
	"context"
	"regexp"
	"strings"

	point "kam/internal/contracts/chat"
)

var slackNames = regexp.MustCompile(`<[@#!][^>\s]*>|@[UW][A-Z0-9]{4,}\b`)

// count notes how a Slack message was understood. It is part of the message's own transaction, so a retry does not count twice.
func (chat PilotChat) count(ctx context.Context, action point.Action, message string) error {
	outcome := "understood"
	switch action {
	case point.ActionIgnore:
		return nil
	case point.ActionUnsure:
		outcome = "unsure"
		// A message with something like a password in it is not kept at all: core checks.
		if err := chat.core.KeepUnclear(ctx, chat.tx, strings.TrimSpace(slackNames.ReplaceAllString(message, "@…"))); err != nil {
			return err
		}
	}
	return chat.core.CountPilot(ctx, chat.tx, []string{"slack", "request"}, []string{outcome, string(action)})
}
