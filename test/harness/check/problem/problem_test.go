//go:build e2e

package problem

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"kam/test/harness/check"
)

// The examples of RFC 6901 §5 and §6, as a string and as a URI fragment.
func TestParse(t *testing.T) {
	for _, one := range []struct {
		pointer string
		want    []string
	}{
		{"", nil}, {"#", nil},
		{"/foo", []string{"foo"}}, {"#/foo", []string{"foo"}},
		{"/foo/0", []string{"foo", "0"}},
		{"/", []string{""}},
		{"/a~1b", []string{"a/b"}}, {"#/a~1b", []string{"a/b"}},
		{"/m~0n", []string{"m~n"}}, {"#/m~0n", []string{"m~n"}},
		{"#/c%25d", []string{"c%d"}}, {"#/%20", []string{" "}},
	} {
		got, err := Parse(one.pointer)
		if err != nil || !slices.Equal(got, one.want) {
			t.Errorf("%q: %q, %v; want %q", one.pointer, got, err, one.want)
		}
	}
	for _, bad := range []string{"foo", "#foo", "/a~2b", "/a~"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("%q must not parse", bad)
		}
	}
}

func TestChecker(t *testing.T) {
	problem := func(status int, body, request string) check.Exchange {
		return check.Exchange{Method: "POST", Path: "/api/v1/projects", Status: status, Request: []byte(request), RequestType: "application/json",
			Header: http.Header{"Content-Type": {"application/problem+json"}, "X-Request-Id": {"r1"}}, Body: []byte(body)}
	}
	for _, one := range []struct {
		name  string
		e     check.Exchange
		wrong string
	}{
		{"a good one", problem(422, `{"type":"https://a.test/p","title":"Bad","status":422,"code":"validation_failed","requestId":"r1","errors":[{"pointer":"#/key","detail":"Too long"}]}`, `{"key":"ABCDEFGH"}`), ""},
		{"a missing field is fine to point at", problem(422, `{"status":422,"code":"validation_failed","errors":[{"pointer":"#/name","detail":"Required"}]}`, `{"key":"A"}`), ""},
		{"status differs", problem(422, `{"status":400}`, `{}`), "RFC 9457 §3.1.2"},
		{"status as a string", problem(422, `{"status":"422"}`, `{}`), "RFC 9457 §3.1.2"},
		{"not an object", problem(422, `[1]`, `{}`), "JSON object"},
		{"request id differs", problem(422, `{"status":422,"requestId":"other"}`, `{}`), "X-Request-Id"},
		{"no wrong fields", problem(422, `{"status":422,"code":"validation_failed"}`, `{}`), "which fields"},
		{"a bad pointer", problem(422, `{"status":422,"code":"validation_failed","errors":[{"pointer":"key","detail":"x"}]}`, `{}`), "must start with /"},
		{"a pointer outside the body", problem(422, `{"status":422,"code":"validation_failed","errors":[{"pointer":"#/a/b","detail":"x"}]}`, `{"key":"A"}`), "outside the request body"},
		{"a problem for a success", problem(200, `{"status":200}`, `{}`), "not an error"},
	} {
		t.Run(one.name, func(t *testing.T) {
			got := strings.Join(Checker{}.Check(one.e), "\n")
			if one.wrong == "" && got != "" {
				t.Errorf("want no problem, got:\n%s", got)
			}
			if one.wrong != "" && !strings.Contains(got, one.wrong) {
				t.Errorf("want a problem with %q, got:\n%s", one.wrong, got)
			}
		})
	}
}
