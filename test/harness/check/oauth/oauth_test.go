//go:build e2e

package oauth

import (
	"net/http"
	"strings"
	"testing"

	"kam/test/harness/check"
)

const origin = "http://127.0.0.1:1"

func TestChecker(t *testing.T) {
	jsonType := http.Header{"Content-Type": {"application/json"}, "Cache-Control": {"no-store"}}
	basic := http.Header{"Authorization": {"Basic eDp5"}}
	for _, one := range []struct {
		name  string
		e     check.Exchange
		wrong string
	}{
		{"a token", check.Exchange{Path: TokenPath, Status: 200, Header: jsonType, Body: []byte(`{"access_token":"a","token_type":"Bearer","expires_in":900}`)}, ""},
		{"a token that may be cached", check.Exchange{Path: TokenPath, Status: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: []byte(`{"access_token":"a","token_type":"Bearer"}`)}, "no-store"},
		{"a token of another type", check.Exchange{Path: TokenPath, Status: 200, Header: jsonType, Body: []byte(`{"access_token":"a","token_type":"mac"}`)}, "token_type"},
		{"an error", check.Exchange{Path: TokenPath, Status: 400, Header: jsonType, Body: []byte(`{"error":"invalid_grant","error_description":"The code is not right."}`)}, ""},
		{"an unknown error", check.Exchange{Path: TokenPath, Status: 400, Header: jsonType, Body: []byte(`{"error":"nope"}`)}, "not one RFC 6749"},
		{"a curly apostrophe", check.Exchange{Path: TokenPath, Status: 400, Header: jsonType, Body: []byte(`{"error":"invalid_client","error_description":"The app’s ID"}`)}, "printable ASCII"},
		{"an error without error", check.Exchange{Path: TokenPath, Status: 400, Header: jsonType, Body: []byte(`{"message":"no"}`)}, "must have error"},
		{"an error as a problem", check.Exchange{Path: TokenPath, Status: 400, Header: http.Header{"Content-Type": {"application/problem+json"}}, Body: []byte(`{}`)}, "not a problem"},
		{"invalid_client without a challenge", check.Exchange{Path: TokenPath, Status: 401, RequestHeader: basic, Header: jsonType, Body: []byte(`{"error":"invalid_client"}`)}, "Basic challenge"},
		{"invalid_client with a challenge", check.Exchange{Path: TokenPath, Status: 401, RequestHeader: basic, Header: http.Header{"Content-Type": {"application/json"}, "Www-Authenticate": {`Basic realm="kam"`}}, Body: []byte(`{"error":"invalid_client"}`)}, ""},
		{"a refused bearer without a challenge", check.Exchange{Path: "/api/v1/projects", Status: 401, RequestHeader: http.Header{"Authorization": {"Bearer x"}}, Header: http.Header{}}, "RFC 6750"},
		{"a refused bearer with a challenge", check.Exchange{Path: "/api/v1/projects", Status: 401, RequestHeader: http.Header{"Authorization": {"Bearer x"}}, Header: http.Header{"Www-Authenticate": {`Bearer error="invalid_token"`}}}, ""},
		{"server metadata", check.Exchange{Path: ServerMeta, Status: 200, Body: []byte(`{"issuer":"` + origin + `","authorization_endpoint":"` + origin + `/a","token_endpoint":"` + origin + `/t","revocation_endpoint":"` + origin + `/r","response_types_supported":["code"],"code_challenge_methods_supported":["S256"]}`)}, ""},
		{"another issuer", check.Exchange{Path: ServerMeta, Status: 200, Body: []byte(`{"issuer":"https://else.test","response_types_supported":["code"],"code_challenge_methods_supported":["S256"]}`)}, "RFC 8414 §3.3"},
		{"plain PKCE", check.Exchange{Path: ServerMeta, Status: 200, Body: []byte(`{"issuer":"` + origin + `","authorization_endpoint":"` + origin + `/a","token_endpoint":"` + origin + `/t","revocation_endpoint":"` + origin + `/r","response_types_supported":["code"],"code_challenge_methods_supported":["S256","plain"]}`)}, "not plain"},
		{"resource metadata", check.Exchange{Path: ResourceMeta + "/mcp", Status: 200, Body: []byte(`{"resource":"` + origin + `/mcp","authorization_servers":["` + origin + `"]}`)}, ""},
		{"another resource", check.Exchange{Path: ResourceMeta + "/mcp", Status: 200, Body: []byte(`{"resource":"` + origin + `","authorization_servers":["` + origin + `"]}`)}, "RFC 9728 §3.3"},
	} {
		t.Run(one.name, func(t *testing.T) {
			got := strings.Join(Checker{Origin: origin}.Check(one.e), "\n")
			if one.wrong == "" && got != "" {
				t.Errorf("want no problem, got:\n%s", got)
			}
			if one.wrong != "" && !strings.Contains(got, one.wrong) {
				t.Errorf("want a problem with %q, got:\n%s", one.wrong, got)
			}
		})
	}
}

func TestRedirect(t *testing.T) {
	if _, problems := Redirect("http://127.0.0.1:9/cb?code=c&state=s1&iss="+origin, "http://127.0.0.1:9/cb", "s1", origin); len(problems) > 0 {
		t.Errorf("a good redirect: %v", problems)
	}
	for to, wrong := range map[string]string{
		"http://127.0.0.1:9/cb?code=c&state=other&iss=" + origin: "state",
		"http://127.0.0.1:9/cb?code=c&state=s1":                  "RFC 9207",
		"http://127.0.0.1:9/else?code=c&state=s1&iss=" + origin:  "redirect_uri",
		"http://127.0.0.1:9/cb?state=s1&iss=" + origin:           "either code or error",
	} {
		_, problems := Redirect(to, "http://127.0.0.1:9/cb", "s1", origin)
		if !strings.Contains(strings.Join(problems, "\n"), wrong) {
			t.Errorf("%s: want %q, got %v", to, wrong, problems)
		}
	}
}
