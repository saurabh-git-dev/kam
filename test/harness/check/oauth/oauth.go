//go:build e2e

// Package oauth holds kam's OAuth answers to their standards:
//   - RFC 6749 §5.1 and §5.2: token answers and error answers of the token endpoint;
//   - RFC 7009 §2.2: revocation;
//   - RFC 6750 §3: a refused bearer token says so in WWW-Authenticate;
//   - RFC 8414 §2 and §3: authorization server metadata;
//   - RFC 9728 §2 and §3: protected resource metadata;
//   - RFC 9207 §2: the iss parameter on the way back to the app (see Redirect).
package oauth

import (
	"encoding/json"
	"fmt"
	"mime"
	"net/url"
	"slices"
	"strings"

	"kam/internal/platform/product"
	"kam/test/harness/check"
)

// Paths of kam's authorization server.
const (
	TokenPath     = "/api/oauth/token"
	RevokePath    = "/api/oauth/revoke"
	ServerMeta    = "/.well-known/oauth-authorization-server"
	ResourceMeta  = "/.well-known/oauth-protected-resource"
	authorization = "Authorization"
)

// tokenErrors are the codes the token endpoint may answer: RFC 6749 §5.2, RFC 8707 §2 (invalid_target) and RFC 7009
// §2.2.1 (unsupported_token_type, for revocation). server_error is not in §5.2; it is allowed with 500, as OAuth 2.1
// does, because a client must be able to read a failure of the server too.
var tokenErrors = []string{"invalid_request", "invalid_client", "invalid_grant", "unauthorized_client",
	"unsupported_grant_type", "invalid_scope", "invalid_target", "unsupported_token_type", "server_error"}

// Checker needs the origin, which is the issuer and the base of every resource.
type Checker struct{ Origin string }

func (c Checker) Check(e check.Exchange) []string {
	path, _, _ := strings.Cut(e.Path, "?")
	switch {
	case path == TokenPath || path == RevokePath:
		return c.endpoint(path, e)
	case path == ServerMeta && e.Status == 200:
		return c.serverMeta(e)
	case strings.HasPrefix(path, ResourceMeta) && e.Status == 200:
		return c.resourceMeta(path, e)
	case e.Status == 401 && strings.HasPrefix(strings.ToLower(e.RequestHeader.Get(authorization)), "bearer "):
		// RFC 6750 §3: "If the protected resource request included an access token and failed authentication, the
		// resource server SHOULD include the error attribute". The challenge itself is a MUST.
		if !strings.HasPrefix(strings.ToLower(e.Header.Get("WWW-Authenticate")), "bearer") {
			return []string{"a refused bearer token must be answered with a Bearer challenge in WWW-Authenticate (RFC 6750 §3)"}
		}
	}
	return nil
}

func (c Checker) endpoint(path string, e check.Exchange) []string {
	var problems []string
	kind, _, _ := mime.ParseMediaType(e.Header.Get("Content-Type"))
	if e.Status >= 400 && kind == "application/problem+json" {
		// The web app's own renewal is refused as a problem, which no OAuth client ever sees; every other error is OAuth's.
		if e.Status == 403 {
			return nil
		}
		return []string{"an OAuth error must be application/json with error and error_description, not a problem (RFC 6749 §5.2)"}
	}
	var body map[string]any
	if len(e.Body) > 0 {
		if kind != "application/json" {
			problems = append(problems, fmt.Sprintf("content type %q, want application/json (RFC 6749 §5.1, §5.2)", kind))
		}
		if err := json.Unmarshal(e.Body, &body); err != nil {
			return append(problems, "the body is not a JSON object: "+err.Error())
		}
	}
	if path == TokenPath && e.Status == 200 {
		// §5.1: "The authorization server MUST include the HTTP Cache-Control response header field with a value of
		// no-store in any response containing tokens". Pragma: no-cache is left out, as OAuth 2.1 leaves it out.
		if !slices.Contains(strings.Split(strings.ReplaceAll(e.Header.Get("Cache-Control"), " ", ""), ","), "no-store") {
			problems = append(problems, "a token answer must have Cache-Control: no-store (RFC 6749 §5.1)")
		}
		if t, _ := body["token_type"].(string); !strings.EqualFold(t, "bearer") {
			problems = append(problems, fmt.Sprintf("token_type %v, want Bearer (RFC 6749 §5.1, RFC 6750 §6.1.1)", body["token_type"]))
		}
		if v, ok := body["expires_in"]; ok {
			if n, isNumber := v.(float64); !isNumber || n <= 0 {
				problems = append(problems, "expires_in must be a positive number of seconds (RFC 6749 §5.1)")
			}
		}
		for _, name := range []string{"access_token", "refresh_token", "scope"} {
			if v, ok := body[name]; ok {
				if text, isString := v.(string); !isString || text == "" {
					problems = append(problems, name+" must be a non-empty string (RFC 6749 §5.1)")
				}
			}
		}
	}
	if e.Status >= 400 {
		problems = append(problems, tokenError(body)...)
		// §5.2: invalid_client after the client sent Authorization "MUST respond with an HTTP 401 ... and MUST include
		// the WWW-Authenticate response header field matching the authentication scheme used by the client".
		if body["error"] == "invalid_client" && e.RequestHeader.Get(authorization) != "" {
			scheme, _, _ := strings.Cut(e.RequestHeader.Get(authorization), " ")
			if e.Status != 401 || !strings.HasPrefix(strings.ToLower(e.Header.Get("WWW-Authenticate")), strings.ToLower(scheme)) {
				problems = append(problems, "invalid_client after the app sent Authorization must be 401 with a "+scheme+" challenge (RFC 6749 §5.2)")
			}
		}
		if e.Status != 400 && e.Status != 401 && !(e.Status == 500 && body["error"] == "server_error") {
			problems = append(problems, fmt.Sprintf("an OAuth error must be 400 or 401, not %d (RFC 6749 §5.2)", e.Status))
		}
	}
	return problems
}

// tokenError checks an error body of RFC 6749 §5.2.
func tokenError(body map[string]any) []string {
	var problems []string
	code, ok := body["error"].(string)
	if !ok {
		return []string{"an OAuth error must have error (RFC 6749 §5.2)"}
	}
	if !slices.Contains(tokenErrors, code) {
		problems = append(problems, fmt.Sprintf("error %q is not one RFC 6749 §5.2 (or 7009, 8707) allows here", code))
	}
	if about, ok := body["error_description"]; ok {
		text, isString := about.(string)
		if !isString || !printable(text) {
			problems = append(problems, fmt.Sprintf("error_description %q may only hold printable ASCII except \" and \\ (RFC 6749 §5.2)", about))
		}
	}
	if uri, ok := body["error_uri"].(string); ok {
		if u, err := url.Parse(uri); err != nil || !u.IsAbs() {
			problems = append(problems, "error_uri must be an absolute URI (RFC 6749 §5.2)")
		}
	}
	return problems
}

// printable is %x20-21 / %x23-5B / %x5D-7E, the characters RFC 6749 §5.2 allows in error_description.
func printable(text string) bool {
	for _, r := range text {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			return false
		}
	}
	return true
}

func (c Checker) serverMeta(e check.Exchange) []string {
	var meta map[string]any
	if err := json.Unmarshal(e.Body, &meta); err != nil {
		return []string{"the metadata is not a JSON object (RFC 8414 §3.2)"}
	}
	var problems []string
	// §3.3: "The issuer value returned MUST be identical to the authorization server's issuer identifier value into
	// which the well-known URI string was inserted".
	if meta["issuer"] != c.Origin {
		problems = append(problems, fmt.Sprintf("issuer %v must be %s, where the metadata was read (RFC 8414 §3.3)", meta["issuer"], c.Origin))
	}
	for _, name := range []string{"authorization_endpoint", "token_endpoint", "revocation_endpoint"} {
		if v, ok := meta[name].(string); !ok || !strings.HasPrefix(v, c.Origin+"/") {
			problems = append(problems, fmt.Sprintf("%s %v must be an address on %s (RFC 8414 §2)", name, meta[name], c.Origin))
		}
	}
	list := func(name string) []string {
		var values []string
		items, _ := meta[name].([]any)
		for _, one := range items {
			text, _ := one.(string)
			values = append(values, text)
		}
		return values
	}
	if len(list("response_types_supported")) == 0 {
		problems = append(problems, "response_types_supported is required (RFC 8414 §2)")
	}
	if methods := list("code_challenge_methods_supported"); !slices.Contains(methods, "S256") || slices.Contains(methods, "plain") {
		problems = append(problems, fmt.Sprintf("code_challenge_methods_supported %v must offer S256 and not plain (RFC 7636 §4.2, RFC 9700 §2.1.1)", methods))
	}
	if _, ok := meta["introspection_endpoint"]; ok {
		problems = append(problems, "introspection_endpoint is listed, but "+product.Name+" offers no RFC 7662 introspection; check it before listing it")
	}
	for _, name := range []string{"token_endpoint_auth_methods_supported", "revocation_endpoint_auth_methods_supported"} {
		for _, method := range list(name) {
			if !slices.Contains([]string{"none", "client_secret_basic", "client_secret_post"}, method) {
				problems = append(problems, fmt.Sprintf("%s lists %q, which "+product.Name+" does not take", name, method))
			}
		}
	}
	return problems
}

func (c Checker) resourceMeta(path string, e check.Exchange) []string {
	var meta map[string]any
	if err := json.Unmarshal(e.Body, &meta); err != nil {
		return []string{"the metadata is not a JSON object (RFC 9728 §3.2)"}
	}
	var problems []string
	// §3.3: the resource "MUST be identical to the protected resource's resource identifier value into which the
	// well-known URI path suffix was inserted".
	if want := c.Origin + strings.TrimPrefix(path, ResourceMeta); meta["resource"] != want {
		problems = append(problems, fmt.Sprintf("resource %v must be %s (RFC 9728 §3.3)", meta["resource"], want))
	}
	servers, _ := meta["authorization_servers"].([]any)
	if !slices.Contains(servers, any(c.Origin)) {
		problems = append(problems, fmt.Sprintf("authorization_servers %v must name %s (RFC 9728 §2)", servers, c.Origin))
	}
	if methods, ok := meta["bearer_methods_supported"].([]any); ok && slices.ContainsFunc(methods, func(m any) bool { return m == "query" }) {
		problems = append(problems, "bearer tokens in the query would end up in logs (RFC 6750 §5.3, RFC 9700 §2.4.4)")
	}
	return problems
}

// Redirect checks where an approval sends the browser back to the app (RFC 6749 §4.1.2 and §4.1.2.1, RFC 9207 §2):
// the same address the app gave, its state unchanged, the issuer, and either a code or an error.
func Redirect(to, wantBase, wantState, issuer string) (url.Values, []string) {
	u, err := url.Parse(to)
	if err != nil {
		return nil, []string{"the redirect is not a URL: " + err.Error()}
	}
	var problems []string
	if got := u.Scheme + "://" + u.Host + u.Path; got != wantBase {
		problems = append(problems, fmt.Sprintf("goes back to %s, not to the redirect_uri %s (RFC 6749 §4.1.2)", got, wantBase))
	}
	if u.Fragment != "" {
		problems = append(problems, "the answer must be in the query, not the fragment (RFC 6749 §4.1.2)")
	}
	q := u.Query()
	if q.Get("state") != wantState {
		problems = append(problems, fmt.Sprintf("state %q must come back unchanged as %q (RFC 6749 §4.1.2)", q.Get("state"), wantState))
	}
	if q.Get("iss") != issuer {
		problems = append(problems, fmt.Sprintf("iss %q must be the issuer %s (RFC 9207 §2)", q.Get("iss"), issuer))
	}
	if (q.Get("code") == "") == (q.Get("error") == "") {
		problems = append(problems, "the answer must carry either code or error (RFC 6749 §4.1.2, §4.1.2.1)")
	}
	if about := q.Get("error_description"); about != "" && !printable(about) {
		problems = append(problems, "error_description may only hold printable ASCII except \" and \\ (RFC 6749 §4.1.2.1)")
	}
	return q, problems
}
