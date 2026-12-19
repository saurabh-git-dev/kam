//go:build e2e

package mcp

import (
	"net/http"
	"strings"
	"testing"

	"kam/test/harness/check"
)

func post(request, answer string, status int) check.Exchange {
	return check.Exchange{Method: "POST", Path: Path, Request: []byte(request), Status: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: []byte(answer)}
}

func TestChecker(t *testing.T) {
	init := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"e2e","version":"1"}}}`
	list := `{"jsonrpc":"2.0","id":"a","method":"tools/list"}`
	call := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"x"}}`
	for _, one := range []struct {
		name  string
		e     check.Exchange
		wrong string
	}{
		{"initialize", post(init, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-11-25","capabilities":{"tools":{}},"serverInfo":{"name":"kam","version":"1"}}}`, 200), ""},
		{"initialize without tools", post(init, `{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2025-11-25","capabilities":{},"serverInfo":{"name":"kam","version":"1"}}}`, 200), "tools capability"},
		{"initialize without a version", post(init, `{"jsonrpc":"2.0","id":1,"result":{"capabilities":{"tools":{}},"serverInfo":{"name":"kam","version":"1"}}}`, 200), "protocolVersion"},
		{"another id", post(init, `{"jsonrpc":"2.0","id":2,"result":{}}`, 200), "not the request's"},
		{"the id as a string", post(init, `{"jsonrpc":"2.0","id":"1","result":{}}`, 200), "not the request's"},
		{"result and error", post(list, `{"jsonrpc":"2.0","id":"a","result":{},"error":{"code":1,"message":"x"}}`, 200), "exactly one"},
		{"no jsonrpc", post(list, `{"id":"a","result":{"tools":[]}}`, 200), `want "2.0"`},
		{"an error with a string code", post(list, `{"jsonrpc":"2.0","id":"a","error":{"code":"x","message":"y"}}`, 200), "integer code"},
		{"an unreadable request", post(`{oops`, `{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"Parse error"}}`, 400), ""},
		{"tools", post(list, `{"jsonrpc":"2.0","id":"a","result":{"tools":[{"name":"get_item","inputSchema":{"type":"object"}}]}}`, 200), ""},
		{"a tool without a schema", post(list, `{"jsonrpc":"2.0","id":"a","result":{"tools":[{"name":"get_item"}]}}`, 200), "inputSchema"},
		{"a tool with a space", post(list, `{"jsonrpc":"2.0","id":"a","result":{"tools":[{"name":"get item","inputSchema":{"type":"object"}}]}}`, 200), "1-128"},
		{"a call", post(call, `{"jsonrpc":"2.0","id":2,"result":{"content":[{"type":"text","text":"hi"}],"isError":false}}`, 200), ""},
		{"a call with an unknown content type", post(call, `{"jsonrpc":"2.0","id":2,"result":{"content":[{"type":"html","html":"<b>"}]}}`, 200), "doesn't have"},
		{"a call without text", post(call, `{"jsonrpc":"2.0","id":2,"result":{"content":[{"type":"text"}]}}`, 200), "needs text"},
		{"a notification", post(`{"jsonrpc":"2.0","method":"notifications/initialized"}`, ``, 202), ""},
		{"a notification with a body", post(`{"jsonrpc":"2.0","method":"notifications/initialized"}`, `{}`, 202), "no body"},
		{"a notification answered 200", post(`{"jsonrpc":"2.0","method":"notifications/initialized"}`, `{}`, 200), "answered 202"},
		{"GET refused", check.Exchange{Method: "GET", Path: Path, Status: 405, Header: http.Header{}}, ""},
		{"GET with JSON", check.Exchange{Method: "GET", Path: Path, Status: 200, Header: http.Header{"Content-Type": {"application/json"}}}, "stream or answer 405"},
		{"401 without metadata", check.Exchange{Method: "POST", Path: Path, Status: 401, Header: http.Header{"Www-Authenticate": {"Bearer"}}}, "resource_metadata"},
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
