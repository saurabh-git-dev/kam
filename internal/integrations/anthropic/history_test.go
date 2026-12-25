package anthropic

import (
	"encoding/json"
	"testing"
)

func TestOwnWeb(t *testing.T) {
	for name, test := range map[string]struct{ in, want string }{
		"no lookup on the web": {`[{"type":"text","text":"Hi"}]`, `[{"type":"text","text":"Hi"}]`},
		"Claude's own": {`[{"type":"server_tool_use","id":"srvtoolu_1","name":"web_search","input":{"query":"q"}},{"type":"web_search_tool_result","tool_use_id":"srvtoolu_1","content":[]}]`,
			`[{"type":"server_tool_use","id":"srvtoolu_1","name":"web_search","input":{"query":"q"}},{"type":"web_search_tool_result","tool_use_id":"srvtoolu_1","content":[]}]`},
		"another provider's": {`[{"type":"server_tool_use","id":"ws_1","name":"web_search","input":{"query":"q"}},{"type":"web_search_tool_result","tool_use_id":"ws_1","content":[]},` +
			`{"type":"server_tool_use","id":"ws_2","name":"web_fetch","input":{"url":"https://a.example"}},{"type":"web_fetch_tool_result","tool_use_id":"ws_2","content":{}},{"type":"text","text":"Found."}]`,
			`[{"type":"text","text":"(Searched the web for “q”)"},{"type":"text","text":"(Read https://a.example)"},{"type":"text","text":"Found."}]`},
	} {
		got, err := ownWeb(json.RawMessage(test.in))
		if err != nil || string(got) != test.want {
			t.Errorf("%s: got %s, %v", name, got, err)
		}
	}
}
