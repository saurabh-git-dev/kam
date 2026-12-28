package assistant

import (
	"context"
	"encoding/json"
)

// greetBack lets Pilot answer a message that is only a greeting, thanks or praise with a reaction on it, which the
// place picks, instead of words.
var greetBack = Tool{Name: "greet_back", Description: "Only where the context says the place reacts to greetings. When the person's message is only a greeting, a goodbye, thanks or praise, with nothing to answer, look up or do, answer it with a reaction on their message: call this and write no text.",
	Properties: map[string]any{"kind": choice("What the message is: night is a good night, bye is a goodbye or see you later", "thanks", "hello", "morning", "afternoon", "evening", "night", "bye", "praise")},
	Required:   []string{"kind"}, run: greet}

func greet(_ context.Context, _ Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Kind string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	if who.Greet == nil || who.Shared || who.Scheduled {
		return "This place can't react. Answer in one short sentence.", nil
	}
	who.Greet(input.Kind)
	return "The person sees a reaction on their message. Write no text.", nil
}
