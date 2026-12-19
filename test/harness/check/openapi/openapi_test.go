//go:build e2e

package openapi

import (
	"net/http"
	"strings"
	"testing"

	"kam/test/harness/check"
)

func answer(method, path string, status int, kind, body string) check.Exchange {
	return check.Exchange{Method: method, Path: path, Status: status, Header: http.Header{"Content-Type": {kind}}, Body: []byte(body)}
}

func TestChecker(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	const problem = `{"code":"not_found","instance":"/x","requestId":"r","status":404,"title":"Not found","type":"http://a.test/docs/problems/not-found"}`
	for _, one := range []struct {
		name  string
		e     check.Exchange
		wrong string // part of the expected problem, or "" for none
	}{
		{"a page of projects", answer("GET", "/api/v1/projects", 200, "application/json", `{"items":[],"next":""}`), ""},
		{"a page without next", answer("GET", "/api/v1/projects", 200, "application/json", `{"items":[]}`), "next is required"},
		{"a field nobody described", answer("GET", "/api/v1/projects", 200, "application/json", `{"items":[],"next":"","more":1}`), "#/more: is not described"},
		{"a wrong type", answer("GET", "/api/v1/projects", 200, "application/json", `{"items":{},"next":""}`), "#/items: is object, want array"},
		{"a status nobody declared", answer("GET", "/api/v1/projects", 202, "application/json", `{}`), "202 is not declared"},
		{"an error as a problem", answer("GET", "/api/v1/projects", 404, "application/problem+json", problem), ""},
		{"an error as plain JSON", answer("GET", "/api/v1/projects", 404, "application/json", `{"error":"no"}`), "content type"},
		{"an address nobody declared", answer("GET", "/api/v1/nothing-here", 200, "application/json", `{}`), "no operation"},
		{"a filled-in path parameter", answer("GET", "/api/v1/projects/ABC/members", 404, "application/problem+json", problem), ""},
		{"a page of the web app", answer("GET", "/projects/ABC", 200, "text/html", `<html>`), ""},
		{"no body declared, but one sent", answer("GET", "/api/health", 204, "", `x`), "declares no body"},
	} {
		t.Run(one.name, func(t *testing.T) {
			got := strings.Join(c.Check(one.e), "\n")
			if one.wrong == "" && got != "" {
				t.Errorf("want no problem, got:\n%s", got)
			}
			if one.wrong != "" && !strings.Contains(got, one.wrong) {
				t.Errorf("want a problem with %q, got:\n%s", one.wrong, got)
			}
		})
	}
}

func TestFormats(t *testing.T) {
	c := &Checker{}
	for _, one := range []struct {
		format, value string
		ok            bool
	}{
		{"uuid", "0616ef16-081a-4a78-9c21-785648a30aea", true}, {"uuid", "0616ef16", false},
		{"date", "2026-12-16", true}, {"date", "16.12.2026", false},
		{"date-time", "2026-12-16T09:17:00Z", true}, {"date-time", "2026-12-16 09:17", false},
		{"uri", "https://a.test/x", true}, {"uri", "/relative", false},
	} {
		got := c.validate(map[string]any{"type": "string", "format": one.format}, one.value, "#")
		if (len(got) == 0) != one.ok {
			t.Errorf("%s %q: %v", one.format, one.value, got)
		}
	}
	if got := c.validate(map[string]any{"type": "string", "pattern": "x"}, "x", "#"); len(got) == 0 {
		t.Error("an unknown keyword must fail, not pass by being ignored")
	}
	if got := c.validate(map[string]any{"type": []any{"string", "null"}}, nil, "#"); len(got) > 0 {
		t.Errorf("null where null is allowed: %v", got)
	}
	if got := c.validate(map[string]any{"type": "number"}, float64(3), "#"); len(got) > 0 {
		t.Errorf("an integer is a number: %v", got)
	}
}
