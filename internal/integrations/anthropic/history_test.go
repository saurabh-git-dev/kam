package anthropic

import (
	"encoding/json"
	"reflect"
	"testing"

	"kam/internal/contracts/points/inference"
)

// Claude's own blocks go back as they came and where they were, whatever kam reads of them. Each result of a web
// lookup stays a block of its own, because two searches at once come back as both calls, then both results.
func TestClaudesBlocksGoBackAsTheyCame(t *testing.T) {
	sent := []string{
		`{"signature":"sig","thinking":"Which item?","type":"thinking"}`,
		`{"citations":[{"type":"web_search_result_location","url":"https://a.example","encrypted_index":"e"}],"text":"Cited","type":"text"}`,
		`{"caller":{"type":"direct"},"id":"toolu_1","input":{"key":"TST-1"},"name":"get_item","type":"tool_use"}`,
		`{"id":"srvtoolu_1","input":{"query":"kam"},"name":"web_search","type":"server_tool_use"}`,
		`{"id":"srvtoolu_2","input":{"url":"https://a.example/b"},"name":"web_fetch","type":"server_tool_use"}`,
		`{"content":[{"type":"web_search_result","url":"https://a.example","title":"A","encrypted_content":"x"}],"tool_use_id":"srvtoolu_1","type":"web_search_tool_result"}`,
		`{"content":{"type":"web_fetch_result","url":"https://a.example/b","content":{"type":"document","title":"B"}},"tool_use_id":"srvtoolu_2","type":"web_fetch_tool_result"}`,
		`{"type":"fallback","from":"one","to":"two"}`,
	}
	raws := make([]json.RawMessage, len(sent))
	for i, one := range sent {
		raws[i] = json.RawMessage(one)
	}
	blocks, err := fromClaude(raws)
	if err != nil {
		t.Fatal(err)
	}
	kinds := []string{}
	for _, b := range blocks {
		kinds = append(kinds, b.Kind)
	}
	if want := []string{"thought", "text", "call", "search", "page", "opaque", "opaque", "opaque"}; !reflect.DeepEqual(kinds, want) {
		t.Fatalf("kinds %v, want %v", kinds, want)
	}
	if b := blocks[3]; b.Query != "kam" || len(b.Found) != 1 || b.Found[0].Title != "A" || b.Failed || b.Pending {
		t.Errorf("search: %+v", b)
	}
	if b := blocks[4]; b.URL != "https://a.example/b" || b.Title != "B" || b.Failed {
		t.Errorf("page: %+v", b)
	}
	back, err := toClaude(inference.Pack(blocks...))
	if err != nil {
		t.Fatal(err)
	}
	if !sameJSON(t, back, raws) {
		t.Errorf("went back as\n%s", inference.Pack(blocks...))
	}
}

// Thinking and lookups of another provider stay behind, except as a note of what a lookup did.
func TestOthersBlocksStayBehind(t *testing.T) {
	other := &inference.Own{Provider: "other", Data: json.RawMessage(`{"signature":"theirs"}`)}
	blocks := []inference.Block{
		{Kind: inference.KindThought, Text: "Hmm", Own: other},
		{Kind: inference.KindText, Text: "Hi", Own: other},
		{Kind: inference.KindSearch, ID: "ws_1", Query: "q"},
		{Kind: inference.KindPage, ID: "ws_2", URL: "https://a.example"},
		{Kind: inference.KindOpaque, Own: other},
		{Kind: inference.KindCall, ID: "call_1", Name: "get_item", Input: json.RawMessage(`{"key":"TST-1"}`)},
	}
	back, err := toClaude(inference.Pack(blocks...))
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"type":"text","text":"Hi"},{"type":"text","text":"(Searched the web for “q”)"},{"type":"text","text":"(Read https://a.example)"},{"type":"tool_use","id":"call_1","name":"get_item","input":{"key":"TST-1"}}]`
	if got := string(encode(back)); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestResults(t *testing.T) {
	blocks := []inference.Block{
		{Kind: inference.KindResult, ID: "t1", Text: "Done"},
		{Kind: inference.KindResult, ID: "t2", Failed: true},
		{Kind: inference.KindResult, ID: "t3", Text: "A shot", Attached: []inference.Block{{Kind: inference.KindImage, MediaType: "image/png", Data: []byte("p")}, {Kind: inference.KindFile, Title: "a.pdf", MediaType: "application/pdf", Data: []byte("d")}}},
	}
	back, err := toClaude(inference.Pack(blocks...))
	if err != nil {
		t.Fatal(err)
	}
	want := `[{"type":"tool_result","tool_use_id":"t1","content":"Done"},{"type":"tool_result","tool_use_id":"t2","is_error":true},` +
		`{"content":[{"text":"A shot","type":"text"},{"source":{"data":"cA==","media_type":"image/png","type":"base64"},"type":"image"},{"source":{"data":"ZA==","media_type":"application/pdf","type":"base64"},"title":"a.pdf","type":"document"}],"is_error":false,"tool_use_id":"t3","type":"tool_result"}]`
	if got := string(encode(back)); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// A lookup that has no answer yet is pending, and goes back without one.
func TestPendingLookup(t *testing.T) {
	asked := json.RawMessage(`{"id":"srvtoolu_9","input":{"query":"q"},"name":"web_search","type":"server_tool_use"}`)
	blocks, err := fromClaude([]json.RawMessage{asked})
	if err != nil || len(blocks) != 1 || !blocks[0].Pending {
		t.Fatalf("%+v, %v", blocks, err)
	}
	back, _ := toClaude(inference.Pack(blocks...))
	if !sameJSON(t, back, []json.RawMessage{asked}) {
		t.Errorf("got %s", encode(back))
	}
}

func sameJSON(t *testing.T, got, want []json.RawMessage) bool {
	t.Helper()
	var a, b any
	if json.Unmarshal(encode(got), &a) != nil || json.Unmarshal(encode(want), &b) != nil {
		t.Fatal("not JSON")
	}
	return reflect.DeepEqual(a, b)
}

// An answer that is only its steps ends without text, which Claude would refuse when it reads the chat again.
func TestEmptyTextStaysBehind(t *testing.T) {
	back, err := toClaude(inference.Pack(inference.Block{Kind: inference.KindText, Text: " \n"}))
	if err != nil {
		t.Fatal(err)
	}
	if len(back) != 0 {
		t.Errorf("got %s, want no blocks", encode(back))
	}
}
