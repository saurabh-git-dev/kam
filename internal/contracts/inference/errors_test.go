package inference

import (
	"errors"
	"testing"
)

func TestTooLong(t *testing.T) {
	for _, err := range []error{
		&APIError{Status: 400, Text: `{"error":{"message":"prompt is too long: 210000 tokens > 200000 maximum"}}`},
		&APIError{Status: 400, Text: `{"error":{"code":"context_length_exceeded"}}`},
		&APIError{Status: 502, Text: "This endpoint's maximum context length is 32768 tokens"},
		&APIError{Status: 413},
	} {
		if !TooLong(err) {
			t.Errorf("%+v is not too long", err)
		}
	}
	for _, err := range []error{nil, ErrCutOff, errors.New("prompt is too long"), &APIError{Status: 400, Text: "bad schema"}, &APIError{Status: 429, Text: "Slow down"}} {
		if TooLong(err) {
			t.Errorf("%v is too long", err)
		}
	}
}
