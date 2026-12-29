package engine

import (
	"encoding/json"

	"kam/internal/contracts/points/ai"
)

type (
	Request   = ai.Request
	Answer    = ai.Answer
	Message   = ai.Message
	Call      = ai.Call
	Reply     = ai.Reply
	Step      = ai.Step
	ModelInfo = ai.ModelInfo
	Usage     = ai.Usage
)

var (
	ErrKey      = ai.ErrKey
	ErrDeclined = ai.ErrDeclined
	ErrCutOff   = ai.ErrCutOff
	ErrNothing  = ai.ErrNothing
	ErrModel    = ai.ErrModel
)

func pack(blocks ...ai.Block) json.RawMessage { return ai.Pack(blocks...) }

// TooLong reports whether a request was refused because the model cannot read that much at once.
func TooLong(err error) bool { return ai.TooLong(err) }

// Reason describes a failure for the log without any of the request or response text.
func Reason(err error) string { return ai.Reason(err) }

// Failure says why a provider could not answer, or nothing when another one would not help.
func Failure(err error) string { return ai.Failure(err) }

func Explain(err error) error { return ai.Explain(err) }
