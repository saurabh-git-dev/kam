//go:build e2e

package shape

import (
	"net/http"
	"testing"

	"kam/test/harness/check"
)

func TestChecker(t *testing.T) {
	json := http.Header{"Content-Type": {"application/json"}}
	for _, one := range []struct {
		name  string
		e     check.Exchange
		wrong bool
	}{
		{"a page", check.Exchange{Path: "/api/v1/x", Status: 200, Header: json, Body: []byte(`{"items":[],"next":""}`)}, false},
		{"a bare array", check.Exchange{Path: "/api/v1/x", Status: 200, Header: json, Body: []byte(` [1]`)}, true},
		{"204 with a body", check.Exchange{Path: "/api/v1/x", Status: 204, Header: http.Header{}, Body: []byte(`{}`)}, true},
		{"201 without Location", check.Exchange{Path: "/api/v1/x", Status: 201, Header: json, Body: []byte(`{}`)}, true},
		{"201 with Location", check.Exchange{Path: "/api/v1/x", Status: 201, Header: http.Header{"Location": {"/api/v1/x/1"}}, Body: []byte(`{}`)}, false},
		{"the web app", check.Exchange{Path: "/x", Status: 200, Header: json, Body: []byte(`[1]`)}, false},
	} {
		if got := (Checker{}).Check(one.e); (len(got) > 0) != one.wrong {
			t.Errorf("%s: %v", one.name, got)
		}
	}
}
