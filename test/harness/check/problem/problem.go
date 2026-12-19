//go:build e2e

// Package problem holds error answers to RFC 9457 (Problem Details for HTTP APIs) and their field pointers to RFC 6901
// (JSON Pointer), plus what kam adds: a code, a request id that matches X-Request-Id, and a list of wrong fields
// when values are not valid.
package problem

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/url"
	"strconv"
	"strings"

	"kam/test/harness/check"
)

type Checker struct{}

func (Checker) Check(e check.Exchange) []string {
	kind, _, _ := mime.ParseMediaType(e.Header.Get("Content-Type"))
	if kind != "application/problem+json" {
		return nil
	}
	var problems []string
	if e.Status < 400 {
		problems = append(problems, fmt.Sprintf("a problem answered with %d, which is not an error", e.Status))
	}
	var body map[string]any
	if err := json.Unmarshal(e.Body, &body); err != nil {
		return append(problems, "a problem must be a JSON object (RFC 9457 §3): "+err.Error())
	}
	// §3.1.2: status is advisory, but when present it must be the status of the answer.
	if status, ok := body["status"]; ok {
		if n, isNumber := status.(float64); !isNumber || int(n) != e.Status {
			problems = append(problems, fmt.Sprintf("status %v is not the answer's %d (RFC 9457 §3.1.2)", status, e.Status))
		}
	}
	// §3.1.1 and §3.1.5: type and instance are URI references.
	for _, member := range []string{"type", "instance"} {
		if value, ok := body[member]; ok {
			text, isString := value.(string)
			if _, err := url.Parse(text); !isString || err != nil {
				problems = append(problems, fmt.Sprintf("%s %v is not a URI reference (RFC 9457 §3.1)", member, value))
			}
		}
	}
	for _, member := range []string{"title", "detail"} {
		if value, ok := body[member]; ok {
			if _, isString := value.(string); !isString {
				problems = append(problems, fmt.Sprintf("%s must be a string (RFC 9457 §3.1)", member))
			}
		}
	}
	if id, ok := body["requestId"].(string); ok && e.Header.Get("X-Request-Id") != id {
		problems = append(problems, fmt.Sprintf("requestId %q is not the X-Request-Id header %q", id, e.Header.Get("X-Request-Id")))
	}
	errors, _ := body["errors"].([]any)
	if body["code"] == "validation_failed" && len(errors) == 0 {
		problems = append(problems, "validation_failed must say which fields are wrong in errors")
	}
	var request any
	if strings.HasSuffix(e.RequestType, "json") {
		_ = json.Unmarshal(e.Request, &request)
	}
	for i, one := range errors {
		field, _ := one.(map[string]any)
		pointer, _ := field["pointer"].(string)
		tokens, err := Parse(pointer)
		if err != nil {
			problems = append(problems, fmt.Sprintf("errors/%d/pointer %q: %v", i, pointer, err))
			continue
		}
		// A missing field has no value to point at, but the object it belongs in must exist.
		if request != nil && len(tokens) > 0 && !resolves(request, tokens[:len(tokens)-1]) {
			problems = append(problems, fmt.Sprintf("errors/%d/pointer %q points outside the request body", i, pointer))
		}
	}
	return problems
}

// Parse reads a JSON Pointer, either as a string (RFC 6901 §3, "/a/b") or as a URI fragment (§6, "#/a/b").
func Parse(pointer string) ([]string, error) {
	if strings.HasPrefix(pointer, "#") {
		unescaped, err := url.PathUnescape(pointer[1:])
		if err != nil {
			return nil, fmt.Errorf("the fragment is not percent-encoded right: %w", err)
		}
		pointer = unescaped
	}
	if pointer == "" {
		return nil, nil
	}
	if !strings.HasPrefix(pointer, "/") {
		return nil, fmt.Errorf("must start with / (RFC 6901 §3)")
	}
	var tokens []string
	for _, token := range strings.Split(pointer[1:], "/") {
		for i := 0; i < len(token); i++ {
			if token[i] == '~' && (i+1 == len(token) || token[i+1] != '0' && token[i+1] != '1') {
				return nil, fmt.Errorf("~ must be followed by 0 or 1 (RFC 6901 §3)")
			}
		}
		tokens = append(tokens, strings.NewReplacer("~1", "/", "~0", "~").Replace(token))
	}
	return tokens, nil
}

func resolves(value any, tokens []string) bool {
	for _, token := range tokens {
		switch v := value.(type) {
		case map[string]any:
			next, ok := v[token]
			if !ok {
				return false
			}
			value = next
		case []any:
			i, err := strconv.Atoi(token)
			if err != nil || i < 0 || i >= len(v) {
				return false
			}
			value = v[i]
		default:
			return false
		}
	}
	return true
}
