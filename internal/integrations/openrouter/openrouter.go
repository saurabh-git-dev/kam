// Package openrouter answers Pilot with OpenRouter, which passes the Chat Completions format on to many companies.
package openrouter

import (
	"encoding/json"
	"slices"

	"kam/internal/contracts/inference"
	"kam/internal/contracts/provider"
	"kam/internal/libs/openaicompat"
)

const kind = "openrouter"

// Provider is OpenRouter on the inference extension point.
type Provider struct{ openaicompat.Adapter }

func New() Provider {
	return Provider{openaicompat.Adapter{
		Address: "https://openrouter.ai/api/v1",
		// Its list is open to everyone, so only this shows whether the key works.
		KeyCheck: "/key",
		Usable: func(can []string, input, output float64) bool {
			// Pilot looks everything up with tools. Some choose a model themselves, and then say a price below zero.
			return slices.Contains(can, "tools") && input >= 0 && output >= 0
		},
		Limit: func(body map[string]any, limit int64) {
			body["max_tokens"], body["usage"] = limit, map[string]any{"include": true}
			// Only companies behind it that do not keep or train on what they get.
			body["provider"] = map[string]any{"data_collection": "deny", "require_parameters": true}
		},
		Cost: cost,
	}}
}

// cost is what OpenRouter charged, in dollars. It reports no split into input and output.
func cost(usage json.RawMessage) *inference.Cost {
	var got struct{ Cost *float64 }
	if json.Unmarshal(usage, &got) != nil || got.Cost == nil {
		return nil
	}
	return &inference.Cost{Total: *got.Cost}
}

func (Provider) Kind() string { return kind }

func (Provider) About() provider.About {
	return provider.About{Name: "OpenRouter", Point: inference.Models.Name}
}

func (p Provider) Register(*provider.Plug) error {
	inference.Models.Implement(kind, p)
	return nil
}
