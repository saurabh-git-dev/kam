package engine

import (
	"encoding/json"

	"kam/internal/contracts/points/inference"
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
)

var (
	ErrKey      = inference.ErrKey
	ErrDeclined = inference.ErrDeclined
	ErrCutOff   = inference.ErrCutOff
	ErrNothing  = inference.ErrNothing
	ErrModel    = inference.ErrModel
)

func pack(blocks ...inference.Block) json.RawMessage { return inference.Pack(blocks...) }

// TooLong reports whether a request was refused because the model cannot read that much at once.
func TooLong(err error) bool { return inference.TooLong(err) }

// Reason describes a failure for the log without any of the request or response text.
func Reason(err error) string { return inference.Reason(err) }

// Failure says why a provider could not answer, or nothing when another one would not help.
func Failure(err error) string { return inference.Failure(err) }

func Explain(err error) error { return inference.Explain(err) }
