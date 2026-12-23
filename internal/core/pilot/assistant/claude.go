package assistant

import (
	"encoding/json"

	"kam/internal/contracts/inference"
)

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
	ErrModel    = inference.ErrModel
)

func pack(parts ...part) json.RawMessage { return inference.Pack(parts...) }

func Unbilled(err error) bool { return inference.Unbilled(err) }

// TooLong reports whether a request was refused because the model cannot read that much at once.
func TooLong(err error) bool { return inference.TooLong(err) }

// Reason describes a failure for the log without any of the request or response text.
func Reason(err error) string { return inference.Reason(err) }

// Failure says why a provider could not answer, or nothing when another one would not help.
func Failure(err error) string { return inference.Failure(err) }

func Explain(err error) error { return inference.Explain(err) }

func FixedModel(kind string) string {
	if model, ok := inference.Lookup(kind); ok {
		return model.Fixed()
	}
	return ""
}
