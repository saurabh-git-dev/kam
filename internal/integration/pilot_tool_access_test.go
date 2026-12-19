package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// toolService is another service with one tool that only reads. called runs on each call, before it answers.
func toolService(t *testing.T, called func()) *httptest.Server {
	t.Helper()
	make := func(*http.Request) *mcp.Server {
		s := mcp.NewServer(&mcp.Implementation{Name: "docs", Version: "1"}, nil)
		schema := &jsonschema.Schema{Type: "object", Properties: map[string]*jsonschema.Schema{"query": {Type: "string"}}, Required: []string{"query"}}
		s.AddTool(&mcp.Tool{Name: "search-docs", Description: "Finds pages in the docs", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, Title: "Search the docs"}, InputSchema: schema},
			func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				called()
				return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Found by search-docs"}}}, nil
			})
		return s
	}
	server := httptest.NewServer(mcp.NewStreamableHTTPHandler(make, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true}))
	t.Cleanup(server.Close)
	return server
}

// testPilotToolRoles keeps a tool of another service to some roles (ATL-234 P12): Pilot is never offered a tool that
// the person's role may not use, every call is checked again just before it runs, and every call is recorded.
func testPilotToolRoles(t *testing.T, s suggestionTest, script func(...string), sent func() []string) {
	var calls atomic.Int64
	var demote atomic.Bool
	service := toolService(t, func() {
		calls.Add(1)
		// The member loses their role while Pilot is still answering.
		if demote.CompareAndSwap(true, false) {
			if _, err := s.db.Exec(context.Background(), "UPDATE members SET role='viewer' WHERE person_id=$1", s.member); err != nil {
				t.Error(err)
			}
		}
	})
	const admin = "/integrations/ai/connections"
	var made struct{ ID string }
	if err := json.Unmarshal([]byte(s.call("owner", "POST", admin, `{"name":"Kept docs","url":"`+service.URL+`/mcp","signIn":"none"}`, 201)), &made); err != nil {
		t.Fatal(err)
	}
	docs := admin + "/" + made.ID
	s.call("owner", "POST", docs+"/load", "{}", 204)
	s.call("owner", "POST", docs+"/tool", `{"name":"search-docs","on":true}`, 204)
	s.call("owner", "POST", docs, `{"name":"Kept docs","enabled":true,"allProjects":true,"roles":["admin","member"],"people":[]}`, 204)
	const offered, search = `"name":"x_kept_docs_search_docs"`, "x_kept_docs_search_docs"

	// answer runs one answer in which the model calls the tool the given number of times. It gives every request
	// that was sent to the model.
	answer := func(who string, times int) []string {
		t.Helper()
		var made struct{ ID string }
		if err := json.Unmarshal([]byte(s.call(who, "POST", "/ai/chats", `{}`, 201)), &made); err != nil {
			t.Fatal(err)
		}
		replies := []string{}
		for range times {
			replies = append(replies, scripted("tool_use", block{"tool", search, `{"query":"limits"}`}))
		}
		script(append(replies, scripted("end_turn", block{"text", "Done.", ""}))...)
		before := len(sent())
		s.call(who, "POST", "/ai/chats/"+made.ID+"/messages", `{"text":"Look"}`, 200)
		return sent()[before:]
	}

	// Everyone who may use the service, until the tool is kept to some roles.
	s.check(s.call("owner", "GET", admin, "", 200), true, `"roles":[]`)
	s.check(answer("member", 0)[0], true, offered)
	s.call("member", "POST", docs+"/tool-roles", `{"name":"search-docs","roles":["member"]}`, 403)
	s.call("owner", "POST", docs+"/tool-roles", `{"name":"no-such-tool","roles":["member"]}`, 404)
	s.call("owner", "POST", docs+"/tool-roles", `{"name":"search-docs","roles":["root"]}`, 409)
	s.call("owner", "POST", docs+"/tool-roles", `{"name":"search-docs","roles":["nobody"]}`, 409)
	s.call("owner", "POST", docs+"/tool-roles", `{"name":"search-docs","roles":["admin"]}`, 204)
	s.check(s.call("owner", "GET", admin, "", 200), true, `"roles":["admin"]`)
	// The member is never offered it, nor anything about it.
	got := answer("member", 0)
	s.check(got[0], false, offered, "Kept docs")
	s.check(answer("owner", 0)[0], true, offered)
	// Asking for it anyway does not reach the service.
	calls.Store(0)
	answer("member", 1)
	if calls.Load() != 0 {
		t.Fatal("a tool kept from the member was called", calls.Load())
	}

	// A role removed during an answer stops its next call.
	s.call("owner", "POST", docs+"/tool-roles", `{"name":"search-docs","roles":["member","member"]}`, 204)
	s.check(s.call("owner", "GET", admin, "", 200), true, `"roles":["member"]`)
	s.check(answer("owner", 0)[0], false, offered)
	calls.Store(0)
	demote.Store(true)
	got = answer("member", 2)
	if len(got) != 3 {
		t.Fatal(len(got))
	}
	s.check(got[0], true, offered)
	s.check(got[1], true, "Found by search-docs")
	s.check(got[2], true, "may not use this tool any more")
	if calls.Load() != 1 {
		t.Fatal("the second call reached the service", calls.Load())
	}
	s.exec("UPDATE members SET role='member' WHERE person_id=$1", s.member)
	s.check(answer("member", 0)[0], true, offered)

	// Every call is recorded, allowed and refused, without what was sent or answered.
	s.call("member", "GET", "/integrations/ai/connection-calls", "", 403)
	s.call("owner", "GET", "/integrations/ai/connection-calls?connection=nope", "", 400)
	s.call("owner", "GET", "/integrations/ai/connection-calls?cursor=nope", "", 400)
	activity := s.call("owner", "GET", "/integrations/ai/connection-calls?connection="+made.ID, "", 200)
	s.check(activity, true, `"outcome":"allowed"`, `"outcome":"refused"`, `"connectionName":"Kept docs"`, `"toolTitle":"Search the docs"`, `"personName":"Jordan"`)
	s.check(activity, false, "limits", "Found by")
	if n := s.number("SELECT count(*) FROM pilot_tool_calls WHERE person_id=$1 AND connection_id=$2 AND outcome='allowed'", s.member, made.ID); n != 1 {
		t.Fatal("allowed calls", n)
	}
	if n := s.number("SELECT count(*) FROM pilot_tool_calls WHERE person_id=$1 AND connection_id=$2 AND outcome='refused'", s.member, made.ID); n != 1 {
		t.Fatal("refused calls", n)
	}
	// Opened to everyone again, and the record stays after the service is gone.
	s.call("owner", "POST", docs+"/tool-roles", `{"name":"search-docs","roles":[]}`, 204)
	s.check(s.call("owner", "GET", admin, "", 200), false, `"roles":["member"]`)
	s.call("owner", "POST", docs+"/remove", "{}", 204)
	s.check(s.call("owner", "GET", "/integrations/ai/connection-calls", "", 200), true, `"connection":null`, `"connectionName":"Kept docs"`)
	if !strings.Contains(s.call("owner", "GET", "/integrations/ai/connection-calls?connection="+made.ID, "", 200), `"items":[]`) {
		t.Fatal("calls of a removed service are still found by its id")
	}
}
