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

// Model is one provider of AI models.
type Model interface {
	// Chat asks for the next reply of a conversation and passes its text on as it arrives. A reply that ended early
	// still returns its text and its usage.
	Chat(ctx context.Context, s Settings, turn Turn) (Reply, error)
	// Complete asks one question. A declined or cut-off answer still returns its usage.
	Complete(ctx context.Context, s Settings, request Request) (Answer, error)
	// Check confirms that a key works and can use the model. It uses no tokens.
	Check(ctx context.Context, s Settings) error
	// Models lists what an admin can choose from.
	Models(ctx context.Context, s Settings) ([]ModelInfo, error)
	// Fixed is the one model a provider answers with, or empty when an admin chooses it.
	Fixed() string
}

// Models is the extension point of AI models, in the order of integrations/all.
var Models = extension.Point[Model]{Name: "inference"}

// Lookup finds the provider of a kind.
func Lookup(kind string) (Model, bool) {
	for _, one := range Models.All() {
		if one.Kind == kind {
			return one.Impl, true
		}
	}
	return nil, false
}

// Settings are what an admin set for one provider.
type Settings struct {
	// HTTP is the client for the calls. Tests give one that answers itself.
	HTTP *http.Client
	Key  string
	// Model is set by an admin, for providers that let them choose.
	Model string
}

// Turn is one call of a conversation, as Pilot built it.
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
	// Looked hears what a model looked up itself, such as on the web, and whether it is still at it.
	Looked func(step Step, running bool)
}

// Tool is one of Pilot's own tools.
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
