package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var (
	ErrKey      = errors.New("the API key was rejected")
	ErrDeclined = errors.New("the model declined to answer")
	ErrCutOff   = errors.New("the answer was cut off")
	ErrModel    = errors.New("the provider does not have this model")
	// ErrNothing is a reply that finished without text or a call. It is cut off to all but a caller that already has
	// what the model did in earlier replies, such as an answer that is only its changes.
	ErrNothing = fmt.Errorf("%w: the model wrote nothing", ErrCutOff)
)

// APIError is an answer of a provider that says no. Its text goes neither to people nor to the log.
type APIError struct {
	Status    int
	Text      string
	RequestID string
	Err       error
}

func (e *APIError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return "status " + strconv.Itoa(e.Status)
}

func (e *APIError) Unwrap() error { return e.Err }

// Failure says why a provider could not answer, or nothing when another one would not help: key, balance, busy,
// model or down.
func Failure(err error) string {
	status, text := 0, ""
	var refusal *APIError
	switch {
	case err == nil, errors.Is(err, ErrDeclined), errors.Is(err, ErrCutOff), errors.Is(err, context.Canceled):
		return ""
	case errors.Is(err, ErrKey):
		return "key"
	case errors.As(err, &refusal):
		status, text = refusal.Status, refusal.Text
	}
	text = strings.ToLower(text)
	switch {
	case status == 402, strings.Contains(text, "credit balance"), strings.Contains(text, "usage limits"), strings.Contains(text, "insufficient_quota"), strings.Contains(text, "insufficient credits"):
		return "balance"
	case status == 429:
		return "busy"
	case status == 404:
		return "model"
	case status == 0, status >= 500, status == 408:
		return "down"
	}
	// The request itself was refused, such as for its size.
	return ""
}

func Refused(err error) bool {
	var refusal *APIError
	return errors.As(err, &refusal)
}

// TooLong reports whether a request was refused because the model cannot read that much at once. The providers have
// no common code for it, so it goes by their words.
func TooLong(err error) bool {
	var refusal *APIError
	if !errors.As(err, &refusal) {
		return false
	}
	text := strings.ToLower(refusal.Text)
	return refusal.Status == 413 || slices.ContainsFunc([]string{"prompt is too long", "context limit", "context length", "context_length_exceeded", "context window", "input token count", "input context is too long"},
		func(words string) bool { return strings.Contains(text, words) })
}

// Explain gives the words of the provider, for people who manage AI. A refusal of the request itself can quote what
// someone wrote, so it gives only the status.
func Explain(err error) error {
	if err == nil {
		return nil
	}
	if Failure(err) == "" {
		return errors.New(Reason(err))
	}
	var refusal *APIError
	if !errors.As(err, &refusal) {
		return err
	}
	var said struct{ Error struct{ Message string } }
	if json.Unmarshal([]byte(refusal.Text), &said) != nil || said.Error.Message == "" {
		return fmt.Errorf("status %d", refusal.Status)
	}
	return fmt.Errorf("%s (status %d)", said.Error.Message, refusal.Status)
}

// Reason describes a failure for the log without any of the request or response text.
func Reason(err error) string {
	var refusal *APIError
	switch {
	case errors.As(err, &refusal) && refusal.Err != nil:
		return strings.TrimSpace(fmt.Sprintf("status %d %s %s", refusal.Status, Failure(err), refusal.RequestID))
	case errors.As(err, &refusal):
		return refusal.Error()
	case errors.Is(err, ErrKey):
		return "the key was rejected"
	case errors.Is(err, context.DeadlineExceeded):
		return "timed out"
	case errors.Is(err, ErrCutOff):
		return "cut off"
	case errors.Is(err, ErrDeclined):
		return "declined"
	}
	return "connection failed"
}
