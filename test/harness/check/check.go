//go:build e2e

// Package check is what the checkers share: one request and its answer, and the interface each checker meets. The
// checkers themselves are in the packages below it, one per standard.
package check

import "net/http"

// Exchange is one request and its answer.
type Exchange struct {
	Method, Path  string
	RequestHeader http.Header
	Request       []byte
	RequestType   string
	Status        int
	Header        http.Header
	Body          []byte
}

// Checker looks at an answer and says what in it breaks its standard.
type Checker interface {
	Check(Exchange) []string
}
