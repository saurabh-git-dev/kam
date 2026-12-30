package slack

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"kam/internal/contracts/provider"
	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"
)

// A message to Pilot shows where it stands by the bot's reaction on it: ⏳ while it waits for an answer to an earlier
// one, 👀 while Pilot works on it, ✅ when it is answered and ⚠️ when it could not be. Several that waited and are
// answered together each get their own. Nothing else is posted for a message that waits.

// markAsked shows on a person's message that it waits, or that an answer took it up.
func markAsked(p *provider.Plug) func(ctx context.Context, origin json.RawMessage, mark string) error {
	return func(ctx context.Context, origin json.RawMessage, mark string) error {
		var from askOrigin
		if err := json.Unmarshal(origin, &from); err != nil {
			return err
		}
		if from.Channel == "" || !MessageTS.MatchString(from.Message) {
			return nil
		}
		h := NewService(p)
		token, err := Bot{Service: h}.botToken(ctx)
		if err != nil {
			return err
		}
		at := botPlace{Channel: from.Channel, Message: from.Message}
		if mark == "waiting" {
			// The message that said Pilot was looking into it would only say the same as ⏳.
			h.deleteWorkingMessage(ctx, token, from)
			if err := at.react(ctx, token, "eyes", false); err != nil {
				return err
			}
			return at.react(ctx, token, "hourglass_flowing_sand", true)
		}
		if err := at.react(ctx, token, "hourglass_flowing_sand", false); err != nil {
			return err
		}
		return at.react(ctx, token, "eyes", true)
	}
}

// answeredTogether marks the other messages an answer took as answered, as the one it replies under is.
func (h Service) answeredTogether(ctx context.Context, token string, taken []json.RawMessage, failed bool) {
	mark := "white_check_mark"
	if failed {
		mark = "warning"
	}
	for _, origin := range taken {
		var from askOrigin
		if json.Unmarshal(origin, &from) != nil || from.Channel == "" || !MessageTS.MatchString(from.Message) {
			continue
		}
		h.deleteWorkingMessage(ctx, token, from)
		at := botPlace{Channel: from.Channel, Message: from.Message}
		// The marks only show progress, so one Slack refuses is left as it is.
		_ = at.react(ctx, token, "eyes", false)
		_ = at.react(ctx, token, mark, true)
	}
}

// deleteWorkingMessage takes away the bot's message that said Pilot was looking into a message, in a direct message.
func (h Service) deleteWorkingMessage(ctx context.Context, token string, from askOrigin) {
	if !MessageTS.MatchString(from.Working) {
		return
	}
	err := kit.Call(ctx, kit.Client, token, http.MethodPost, "chat.delete", support.H{"channel": from.Channel, "ts": from.Working}, nil)
	if answer, ok := errors.AsType[kit.APIError](err); err != nil && (!ok || answer != "message_not_found") {
		log.Printf("The Slack bot could not take away its working message: %v", err)
	}
}
