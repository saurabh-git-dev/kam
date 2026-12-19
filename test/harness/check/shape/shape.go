//go:build e2e

// Package shape holds answers to the conventions every kam address follows: a list is an object {items, next},
// never a bare array, so it can grow pages; something made answers 201 with a Location; 204 has no body.
package shape

import (
	"bytes"
	"fmt"
	"strings"

	"kam/test/harness/check"
)

type Checker struct{}

func (Checker) Check(e check.Exchange) []string {
	if !strings.HasPrefix(e.Path, "/api/") {
		return nil
	}
	var problems []string
	switch {
	case e.Status == 204 && len(e.Body) > 0:
		problems = append(problems, fmt.Sprintf("204 must have no body, but has %d bytes", len(e.Body)))
	case e.Status == 201 && e.Header.Get("Location") == "":
		problems = append(problems, "201 must say where to read what was made, in Location")
	}
	if e.Status < 300 && strings.HasPrefix(e.Header.Get("Content-Type"), "application/json") && bytes.HasPrefix(bytes.TrimSpace(e.Body), []byte("[")) {
		problems = append(problems, "a list must be an object {items, next}, not a bare array")
	}
	return problems
}
