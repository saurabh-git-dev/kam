package assistant

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	maxChoices     = 4
	maxChoiceRunes = 60
)

// offerChoices lets Pilot ask the person to choose, with buttons in place of typing. A pressed one is their reply.
var offerChoices = Tool{Name: "offer_choices", Description: "Offer the person a few short answers to the question you end your answer with, shown as buttons; one pressed comes back as their reply. Use it when you need them to choose before you can go on, such as another channel when the one they asked for can't reach them. Each choice says in a few words what happens, such as: Send it to my inbox only. Then end your answer with the question in one sentence and wait.",
	Properties: map[string]any{"choices": texts("2 to 4 short answers, up to 60 characters each, the one you'd suggest first")},
	Required:   []string{"choices"}, run: offer}

func offer(_ context.Context, _ Tools, who Caller, raw json.RawMessage) (string, error) {
	var input struct{ Choices []string }
	if err := decode(raw, &input); err != nil {
		return "", err
	}
	choices, err := Choices(input.Choices)
	switch {
	case err != nil:
		return "", err
	case who.Shared || who.Scheduled:
		return "", inputError("Nobody can press buttons here. Ask in words.")
	}
	if who.Offer != nil {
		who.Offer(choices)
	}
	return "The person sees them as buttons under your answer. End it with your question and wait for their reply.", nil
}

// Choices are the choices Pilot offered, cleaned, or why they can't be shown.
func Choices(given []string) ([]string, error) {
	out := []string{}
	for _, one := range given {
		one = strings.Join(strings.Fields(one), " ")
		if one == "" || slices.Contains(out, one) {
			continue
		}
		if utf8.RuneCountInString(one) > maxChoiceRunes {
			return nil, inputError("A choice is up to 60 characters.")
		}
		out = append(out, one)
	}
	if len(out) < 2 || len(out) > maxChoices {
		return nil, inputError("Offer 2 to 4 different choices.")
	}
	return out, nil
}
