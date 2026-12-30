package slack

import (
	"context"
	"errors"
	"math/rand/v2"

	kit "kam/internal/libs/slack"
	"kam/internal/platform/support"
)

// A message that is only a greeting or thanks gets a reaction, picked by chance from a few that fit its kind.
var greetingReactions = map[string][]string{
	"thanks":    {"raised_hands", "pray", "+1", "blush"},
	"hello":     {"wave", "slightly_smiling_face"},
	"morning":   {"sunny", "wave"},
	"afternoon": {"sun_with_face", "wave"},
	"evening":   {"city_sunset", "wave"},
	"night":     {"crescent_moon", "sleeping"},
	"bye":       {"wave", "v"},
	"praise":    {"tada", "+1"},
}

// greetingReaction is a reaction for a kind of greeting, or "" for none.
func greetingReaction(kind string) string {
	names := greetingReactions[kind]
	if len(names) == 0 {
		return ""
	}
	return names[rand.IntN(len(names))]
}

// greetBack answers with a reaction alone: on the person's message, without the marks of an answer, and without the
// message that said Pilot was looking into it.
func (h Service) greetBack(ctx context.Context, from askOrigin, name string) error {
	if from.Reply != "" {
		back := CardResponseURL(from.Reply, from.Team)
		if back == nil {
			return errors.New("slack: an answer has no address to go to")
		}
		return ReplaceCard(ctx, kit.Client, back, support.H{"response_type": "ephemeral", "text": ":" + name + ":"})
	}
	token, err := Bot{Service: h}.botToken(ctx)
	if err != nil {
		return err
	}
	at := botPlace{Channel: from.Channel, Message: from.Message}
	if from.Watching {
		_ = at.react(ctx, token, "eyes", false) // The reaction below is the answer either way.
	}
	h.deleteWorkingMessage(ctx, token, from)
	return at.react(ctx, token, name, true)
}
