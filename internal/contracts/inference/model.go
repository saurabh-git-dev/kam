// Package inference is what Pilot needs from an AI model, and nothing else: Pilot builds the turn, a provider under
// internal/integrations answers it. A provider sees only what Pilot sends; it gets no job, no webhook and no data of
// kam (the plan's §4.3c). This package imports neither Pilot nor a provider.
package inference

import (
	"context"
	"encoding/json"
	"net/http"

	"kam/internal/contracts/extension"
)

type Model interface {
	// Chat asks for the next reply of a conversation and passes its text on as it arrives. A reply that ended early
	// still returns its text and its usage.
	Chat(ctx context.Context, s Settings, turn Turn) (Reply, error)
	// Complete asks one question. A declined or cut-off answer still returns its usage.
	Complete(ctx context.Context, s Settings, request Request) (Answer, error)
	// Check confirms that a key works and can use the model. It uses no tokens.
	Check(ctx context.Context, s Settings) error
	Models(ctx context.Context, s Settings) ([]ModelInfo, error)
	// Defaults are the models the provider ships with, which fill its registry the first time.
	Defaults() []ModelInfo
}

var Models = extension.Point[Model]{Name: "inference"}

// TEMPORARY (claude renamed to anthropic, Dec 2026): remove once every kam has started on a version with this rename.
// Renamed is served by a provider that kam knew by other kinds before. When kam starts, what it stored under those
// kinds moves to the provider's own: its models, its accounts with their keys, and their usage.
type Renamed interface {
	Formerly() []string
}

func Lookup(kind string) (Model, bool) {
	for _, one := range Models.All() {
		if one.Kind == kind {
			return one.Impl, true
		}
	}
	return nil, false
}

type Settings struct {
	HTTP *http.Client
	Key  string
	// Model is set by an admin, for providers that let them choose.
	Model string
}

type Turn struct {
	Rules   string
	History []Message
	Tools   []Tool
	Offers  []Offer
	Web     Web
	// Last means that the model must answer without more lookups.
	Last bool
	// Effort is how long a model that can think may do so: medium, or high for research.
	Effort string
	// MaxTokens is the most a reply may use, thinking included.
	MaxTokens int64
	// Said hears the text of the reply as it arrives.
	Said func(string)
	// Thinks hears when the model starts to think and when it stops. Not every provider says so.
	Thinks func(bool)
	// Thought hears a short summary of what the model thinks, as it arrives. Without it, no summary is asked for.
	Thought func(string)
	// Looked hears what a model looked up itself, such as on the web, and whether it is still at it.
	Looked func(step Step, running bool)
}

type Tool struct {
	Name, Description string
	Properties        any
	Required          []string
}

// Offer is a tool of another service. Its description already says where it comes from.
type Offer struct {
	Name, Description string
	Schema            json.RawMessage
}

// Web says which websites a model may read itself. Only providers that read the web on their side do.
type Web struct {
	On bool
	// Sites limits it to these names and everything below them. None means any website.
	Sites []string
}
