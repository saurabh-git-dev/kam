package assistant

import (
	"encoding/json"

	"kam/internal/contracts/inference"
)

// What Pilot sends and gets back. The model integrations in internal/integrations answer it.
type (
	Request   = inference.Request
	Answer    = inference.Answer
	Message   = inference.Message
	Call      = inference.Call
	Reply     = inference.Reply
	Step      = inference.Step
	ModelInfo = inference.ModelInfo
	Usage     = inference.Usage
	part      = inference.Part
)

var (
	ErrKey      = inference.ErrKey
	ErrDeclined = inference.ErrDeclined
	ErrCutOff   = inference.ErrCutOff
	// ErrModel means that the provider does not have the chosen model.
	ErrModel = inference.ErrModel
)

func pack(parts ...part) json.RawMessage { return inference.Pack(parts...) }

// Unbilled reports whether the API turned a request down before running it.
func Unbilled(err error) bool { return inference.Unbilled(err) }

// Reason describes a failure for the log without any of the request or response text.
func Reason(err error) string { return inference.Reason(err) }

// Failure says why a provider could not answer, or nothing when another one would not help.
func Failure(err error) string { return inference.Failure(err) }

// Explain gives the words of the provider, for people who manage AI.
func Explain(err error) error { return inference.Explain(err) }

// FixedModel is the one model of a provider that answers with only one, or empty.
func FixedModel(kind string) string {
	if model, ok := inference.Lookup(kind); ok {
		return model.Fixed()
	}
	return ""
}
