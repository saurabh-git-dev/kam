package gemini

import (
	"encoding/json"
	"testing"

	"kam/internal/contracts/points/ai"
)

func sent(t *testing.T, history []ai.Message, web bool) string {
	t.Helper()
	got, err := contents(history, web)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// A chat that Claude began goes on here: its thinking and own blocks stay behind, its lookups become notes, its call
// gets the signature Google names for a call Gemini did not write, and the results follow the call in one entry.
func TestContentsOfAnotherProvidersChat(t *testing.T) {
	claude := &ai.Own{Provider: "anthropic", Data: json.RawMessage(`{"signature":"s"}`)}
	history := []ai.Message{
		{Role: "user", Content: ai.Pack(ai.TextBlock("<context>today</context>"), ai.TextBlock("Hi"))},
		{Role: "assistant", Content: ai.Pack(ai.Block{Kind: ai.KindThought, Text: "Hmm", Own: claude},
			ai.Block{Kind: ai.KindSearch, ID: "srvtoolu_1", Query: "kam", Own: claude}, ai.Block{Kind: ai.KindOpaque, Own: claude},
			ai.TextBlock("Found it."), ai.TextBlock(" "),
			ai.Block{Kind: ai.KindCall, ID: "toolu_1", Name: "read_file", Input: json.RawMessage(`{"id":"f"}`)},
			ai.Block{Kind: ai.KindCall, ID: "toolu_2", Name: "get_item"})},
		{Role: "user", Content: ai.Pack(ai.Block{Kind: ai.KindResult, ID: "toolu_1", Text: "A shot",
			Attached: []ai.Block{{Kind: ai.KindImage, MediaType: "image/png", Data: []byte("p")}, {Kind: ai.KindImage, MediaType: "image/gif", Data: []byte("g")},
				{Kind: ai.KindFile, MediaType: "application/pdf", Title: "a.pdf", Data: []byte("d")}}})},
		{Role: "user", Content: ai.Pack(ai.Block{Kind: ai.KindResult, ID: "toolu_2", Text: "No such item", Failed: true}, ai.Block{Kind: ai.KindResult, ID: "gone", Text: "Old"})},
	}
	want := `[{"role":"user","parts":[{"text":"\u003ccontext\u003etoday\u003c/context\u003e"},{"text":"Hi"}]},` +
		`{"role":"model","parts":[{"text":"(Searched the web for “kam”)"},{"text":"Found it."},` +
		`{"functionCall":{"args":{"id":"f"},"id":"toolu_1","name":"read_file"},"thoughtSignature":"skip_thought_signature_validator"},` +
		`{"functionCall":{"args":{},"id":"toolu_2","name":"get_item"}}]},` +
		`{"role":"user","parts":[{"functionResponse":{"id":"toolu_1","name":"read_file","parts":[{"inlineData":{"data":"cA==","displayName":"toolu_1-file-1","mimeType":"image/png"}},` +
		`{"inlineData":{"data":"ZA==","displayName":"toolu_1-file-3","mimeType":"application/pdf"}}],` +
		`"response":{"file_1":{"$ref":"toolu_1-file-1"},"file_3":{"$ref":"toolu_1-file-3"},"result":"A shot\n[A file was here that this model can't read. Tell the person.]"}}},` +
		`{"functionResponse":{"id":"toolu_2","name":"get_item","response":{"error":"No such item"}}},{"text":"Old"}]}]`
	if got := sent(t, history, true); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// What Gemini wrote goes back as it came: signatures on the parts that had them, and its web lookups whole while the
// web is on. Without the web they are notes, because a request without web tools may not hold them.
func TestContentsOfGeminisOwnReply(t *testing.T) {
	search := json.RawMessage(`{"thoughtSignature":"s1","toolCall":{"toolType":"GOOGLE_SEARCH_WEB","args":{"queries":["kam"]},"id":"t1"}}`)
	found := json.RawMessage(`{"thoughtSignature":"s2","toolResponse":{"toolType":"GOOGLE_SEARCH_WEB","response":{"search_suggestions":"x"},"id":"t1"}}`)
	mine := func(raw string) *ai.Own { return &ai.Own{Provider: kind, Data: json.RawMessage(raw)} }
	history := []ai.Message{
		{Role: "user", Content: ai.Pack(ai.TextBlock("Hi"))},
		{Role: "assistant", Content: ai.Pack(ai.Block{Kind: ai.KindThought, Text: "A summary"},
			ai.Block{Kind: ai.KindSearch, ID: "t1", Query: "kam", Own: mine(string(search))}, ai.Block{Kind: ai.KindOpaque, Own: mine(string(found))},
			ai.Block{Kind: ai.KindPage, ID: "t2", URL: "https://a.example", Own: mine(`{"toolCall":{"toolType":"URL_CONTEXT","args":{"urls":["https://a.example","https://b.example"]},"id":"t2"}}`)},
			ai.Block{Kind: ai.KindPage, ID: "t2-2", URL: "https://b.example", Own: mine(`{}`)},
			ai.Block{Kind: ai.KindText, Text: "Done.", Own: mine(`{"thoughtSignature":"s3"}`)},
			ai.Block{Kind: ai.KindCall, ID: "c1", Name: "get_item", Input: json.RawMessage(`{"key":"A-1"}`), Own: mine(`{"thoughtSignature":"s4"}`)},
			ai.Block{Kind: ai.KindOpaque, Own: mine(`{"text":"","thoughtSignature":"s5"}`)})},
	}
	on := `[{"role":"user","parts":[{"text":"Hi"}]},{"role":"model","parts":[` + string(search) + `,` + string(found) + `,` +
		`{"toolCall":{"toolType":"URL_CONTEXT","args":{"urls":["https://a.example","https://b.example"]},"id":"t2"}},` +
		`{"text":"Done.","thoughtSignature":"s3"},{"functionCall":{"args":{"key":"A-1"},"id":"c1","name":"get_item"},"thoughtSignature":"s4"},{"text":"","thoughtSignature":"s5"}]}]`
	if got := sent(t, history, true); got != on {
		t.Errorf("with the web\ngot  %s\nwant %s", got, on)
	}
	off := `[{"role":"user","parts":[{"text":"Hi"}]},{"role":"model","parts":[{"text":"(Searched the web for “kam”)"},{"text":"(Read https://a.example)"},{"text":"(Read https://b.example)"},` +
		`{"text":"Done.","thoughtSignature":"s3"},{"functionCall":{"args":{"key":"A-1"},"id":"c1","name":"get_item"},"thoughtSignature":"s4"},{"text":"","thoughtSignature":"s5"}]}]`
	if got := sent(t, history, false); got != off {
		t.Errorf("without the web\ngot  %s\nwant %s", got, off)
	}
}
