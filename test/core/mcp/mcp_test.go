//go:build e2e

// Package mcp tests kam's MCP server as an agent would use it: connected over OAuth for one person, answering
// JSON-RPC over Streamable HTTP, and showing that person only what they may see. The checker in
// test/harness/check/mcp holds every answer to JSON-RPC 2.0 and MCP 2025-11-25.
package mcp

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"kam/test/harness"
	checkmcp "kam/test/harness/check/mcp"
	checkoauth "kam/test/harness/check/oauth"
)

const redirect = "http://127.0.0.1:9/callback"

func connect(t *testing.T, env *harness.Env, person *harness.Client, rights []string) string {
	t.Helper()
	var made struct {
		ID string `json:"id"`
	}
	person.Post(t, "/api/own-apps", map[string]any{"name": "E2E agent", "redirects": []string{redirect}, "rights": rights}).Want(201).JSON(&made)
	raw := make([]byte, 48)
	_, _ = rand.Read(raw)
	verifier := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(verifier))
	query := url.Values{"response_type": {"code"}, "client_id": {made.ID}, "redirect_uri": {redirect}, "state": {"mcp"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(sum[:])}, "code_challenge_method": {"S256"}, "resource": {env.URL + checkmcp.Path}, "scope": {"read"}}
	if len(rights) > 1 {
		query.Set("scope", "read write")
	}
	person.Get(t, "/api/oauth/request?"+query.Encode()).Want(200)
	var answer struct {
		Redirect string `json:"redirect"`
	}
	person.Post(t, "/api/oauth/approve", map[string]any{"query": query.Encode(), "allow": true, "rights": rights}).Want(200).JSON(&answer)
	back, problems := checkoauth.Redirect(answer.Redirect, redirect, "mcp", env.URL)
	for _, problem := range problems {
		t.Error(problem)
	}
	var token struct {
		Access string `json:"access_token"`
	}
	app := env.NewClient("agent")
	app.Post(t, checkoauth.TokenPath, url.Values{"grant_type": {"authorization_code"}, "code": {back.Get("code")}, "redirect_uri": {redirect},
		"client_id": {made.ID}, "code_verifier": {verifier}, "resource": {env.URL + checkmcp.Path}}).Want(200).JSON(&token)
	return token.Access
}

var streamable = http.Header{"Accept": {"application/json, text/event-stream"}, "Mcp-Protocol-Version": {"2025-11-25"}}

func call(t *testing.T, agent *harness.Client, body string) *harness.Response {
	t.Helper()
	return agent.Send(t, "POST", checkmcp.Path, "application/json", []byte(body), streamable)
}

type tool struct {
	Name        string          `json:"name"`
	Annotations map[string]bool `json:"annotations"`
}

func tools(t *testing.T, agent *harness.Client) []tool {
	t.Helper()
	var answer struct {
		Result struct{ Tools []tool }
	}
	call(t, agent, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`).Want(200).JSON(&answer)
	return answer.Result.Tools
}

func text(t *testing.T, response *harness.Response) (string, bool) {
	t.Helper()
	var answer struct {
		Result struct {
			Content []struct{ Text string }
			IsError bool
		}
	}
	response.Want(200).JSON(&answer)
	var out strings.Builder
	for _, item := range answer.Result.Content {
		out.WriteString(item.Text)
	}
	return out.String(), answer.Result.IsError
}

func errorCode(t *testing.T, response *harness.Response) float64 {
	t.Helper()
	failure, _ := response.Map()["error"].(map[string]any)
	code, _ := failure["code"].(float64)
	return code
}

// allowMCP turns MCP on. The rules are saved whole, so it reads them first.
func allowMCP(t *testing.T, owner *harness.Client) {
	t.Helper()
	rules := owner.Get(t, "/api/settings/rules").Want(200).Map()
	save := map[string]any{"mcp": true}
	for _, name := range []string{"passwordLogin", "twoStepRequired", "rootTwoStep", "stepApp", "stepPasskey", "stepEmail", "ownApps", "calendarLinks"} {
		save[name] = rules[name]
	}
	owner.Post(t, "/api/settings/rules", save).Want(204)
}

// mayConnect gives people a role like Member that may also connect agents.
func mayConnect(t *testing.T, owner *harness.Client, people ...*harness.Client) {
	t.Helper()
	var member []string
	var roles struct {
		Items []struct {
			Kind, ID    string
			Permissions []string
		}
	}
	owner.Get(t, "/api/settings/roles").Want(200).JSON(&roles)
	for _, role := range roles.Items {
		if role.Kind == "instance" && role.ID == "member" {
			member = role.Permissions
		}
	}
	var role struct{ ID string }
	owner.Post(t, "/api/settings/roles", map[string]any{"kind": "instance", "name": "Agent user", "permissions": append(member, "apps.create", "mcp.use")}).Want(200).JSON(&role)
	for _, person := range people {
		var me struct{ ID string }
		person.Get(t, "/api/me").Want(200).JSON(&me)
		owner.Post(t, "/api/settings/people/"+me.ID+"/role", map[string]string{"role": role.ID}).Want(204)
	}
}

func TestMCP(t *testing.T) {
	env := harness.Start(t)
	people := env.Seed(t)

	allowMCP(t, people.Owner)

	// The outsider may connect agents, so the same agent can be tried as someone in no project.
	mayConnect(t, people.Owner, people.Outsider)

	anonymous := env.NewClient("anonymous")
	reader := anonymous.WithToken(connect(t, env, people.Admin, []string{"project.read"}))
	writer := anonymous.WithToken(connect(t, env, people.Admin, []string{"project.read", "items.write"}))

	t.Run("no token is a 401 that points at the resource metadata", func(t *testing.T) {
		call(t, anonymous, `{"jsonrpc":"2.0","id":1,"method":"ping"}`).Want(401)
		call(t, anonymous.WithToken("not-a-token"), `{"jsonrpc":"2.0","id":1,"method":"ping"}`).Want(401)
	})

	t.Run("initialize agrees on a version", func(t *testing.T) {
		for asked, want := range map[string]string{"2025-06-18": "2025-06-18", "2025-11-25": "2025-11-25", "1999-01-01": "2025-11-25"} {
			body := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"` + asked + `","capabilities":{},"clientInfo":{"name":"e2e","version":"1"}}}`
			var answer struct {
				Result struct{ ProtocolVersion string }
			}
			reader.Send(t, "POST", checkmcp.Path, "application/json", []byte(body), http.Header{"Accept": {"application/json, text/event-stream"}}).Want(200).JSON(&answer)
			if answer.Result.ProtocolVersion != want {
				t.Errorf("asked for %s, got %s, want %s (MCP Lifecycle, Version Negotiation)", asked, answer.Result.ProtocolVersion, want)
			}
		}
		call(t, reader, `{"jsonrpc":"2.0","method":"notifications/initialized"}`).Want(202)
	})

	t.Run("an unknown protocol version header is a 400", func(t *testing.T) {
		header := http.Header{"Accept": {"application/json, text/event-stream"}, "Mcp-Protocol-Version": {"1999-01-01"}}
		reader.Send(t, "POST", checkmcp.Path, "application/json", []byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`), header).Want(400)
	})

	t.Run("JSON-RPC errors", func(t *testing.T) {
		for body, want := range map[string]float64{
			`{oops`: -32700,
			`[{"jsonrpc":"2.0","id":1,"method":"ping"}]`:  -32600,
			`{"jsonrpc":"1.0","id":1,"method":"ping"}`:    -32600,
			`{"jsonrpc":"2.0","id":null,"method":"ping"}`: -32600,
		} {
			if got := errorCode(t, call(t, reader, body).Want(400)); got != want {
				t.Errorf("%s gives %v, want %v", body, got, want)
			}
		}
		if got := errorCode(t, call(t, reader, `{"jsonrpc":"2.0","id":"x","method":"resources/subscribe"}`).Want(200)); got != -32601 {
			t.Errorf("an unknown method gives %v, want -32601", got)
		}
		if got := errorCode(t, call(t, reader, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"no_such_tool"}}`).Want(200)); got != -32602 {
			t.Errorf("an unknown tool gives %v, want -32602 (MCP Tools, Error Handling)", got)
		}
	})

	t.Run("GET and DELETE are 405", func(t *testing.T) {
		reader.Send(t, "GET", checkmcp.Path, "", nil, http.Header{"Accept": {"text/event-stream"}}).Want(405)
		reader.Send(t, "DELETE", checkmcp.Path, "", nil, nil).Want(405)
	})

	t.Run("a read grant offers only read-only tools, and can't call a change", func(t *testing.T) {
		listed := tools(t, reader)
		if len(listed) == 0 {
			t.Fatal("a read grant lists no tools")
		}
		for _, one := range listed {
			if !one.Annotations["readOnlyHint"] {
				t.Errorf("a read grant offers %s, which changes things", one.Name)
			}
		}
		var changes []string
		for _, one := range tools(t, writer) {
			if !one.Annotations["readOnlyHint"] {
				changes = append(changes, one.Name)
			}
		}
		if len(changes) == 0 {
			t.Fatal("a grant with items.write offers no change")
		}
		if got := errorCode(t, call(t, reader, `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"`+changes[0]+`","arguments":{}}}`).Want(200)); got != -32602 {
			t.Errorf("a read grant calling %s gives %v, want -32602", changes[0], got)
		}
	})

	t.Run("tools see what the person sees", func(t *testing.T) {
		body := `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"list_projects","arguments":{}}}`
		got, failed := text(t, call(t, reader, body))
		if failed || !strings.Contains(got, harness.Project) {
			t.Errorf("the admin's agent doesn't see %s: %q", harness.Project, got)
		}
		// Someone in no project has nothing to give an agent that reads projects.
		people.Outsider.Post(t, "/api/own-apps", map[string]any{"name": "E2E agent", "redirects": []string{redirect}, "rights": []string{"project.read"}}).Want(422)
	})

	t.Run("a tool's own failure is isError, not a protocol error", func(t *testing.T) {
		body, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 6, "method": "tools/call", "params": map[string]any{"name": "get_item", "arguments": map[string]any{"key": harness.Project + "-999999"}}})
		if _, failed := text(t, call(t, reader, string(body))); !failed {
			t.Error("an item the person can't see should come back with isError true")
		}
	})
}
