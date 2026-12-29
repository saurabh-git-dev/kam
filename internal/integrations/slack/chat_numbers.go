package slack

import (
	"context"
	"kam/internal/contracts/commands"
	"regexp"
)

var slackNames = regexp.MustCompile(`<[@#!][^>\s]*>|@[UW][A-Z0-9]{4,}\b`)

// count notes how a Slack message was understood. It is part of the message's own transaction, so a retry does not count twice.
func (chat PilotChat) count(ctx context.Context, action commands.Action, message string) error {
	outcome := "understood"
	switch action {
	case commands.Ignore:
		return nil
	case commands.Unsure:
		outcome = "unsure"
	}
	return chat.pilot.CountUse(ctx, chat.tx, outcome, string(action))
}
