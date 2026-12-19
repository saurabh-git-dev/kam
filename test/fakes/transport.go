// Package fakes has fakes that tests of several packages use.
package fakes

import (
	"net/http"
)

type RegistrationTransport func(*http.Request) (*http.Response, error)

func (f RegistrationTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type PushTransport func(*http.Request) (*http.Response, error)

func (f PushTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
