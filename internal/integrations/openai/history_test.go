package openai

import (
	"encoding/json"
	"testing"

	"kam/internal/contracts/points/inference"
)

// A chat that Claude began goes on here: its thinking and own blocks stay behind, its lookups become notes, and a
// result's images are named in its text.
func TestItemsOfAnotherProvidersChat(t *testing.T) {
	claude := &inference.Own{Provider: "anthropic", Data: json.RawMessage(`{"signature":"s"}`)}
	history := []inference.Message{
		{Role: "user", Content: inference.Pack(inference.TextBlock("<context>today</context>"), inference.TextBlock("Hi"))},
		{Role: "assistant", Content: inference.Pack(inference.Block{Kind: inference.KindThought, Text: "Hmm", Own: claude},
			inference.Block{Kind: inference.KindSearch, ID: "srvtoolu_1", Query: "kam", Own: claude}, inference.Block{Kind: inference.KindOpaque, Own: claude},
			inference.TextBlock("Found"), inference.TextBlock(" it."),
			inference.Block{Kind: inference.KindCall, ID: "toolu_1", Name: "read_file", Input: json.RawMessage(`{"id":"f"}`)})},
		{Role: "user", Content: inference.Pack(inference.Block{Kind: inference.KindResult, ID: "toolu_1", Text: "A shot", Failed: true,
			Attached: []inference.Block{{Kind: inference.KindImage, MediaType: "image/png", Data: []byte("p")}}})},
		{Role: "assistant", Content: inference.Pack(inference.Block{Kind: inference.KindPage, ID: "ws_1", URL: "https://a.example"}, inference.TextBlock("Read."))},
	}
	got, err := items(history)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(got)
	want := `[{"content":"\u003ccontext\u003etoday\u003c/context\u003e\n\nHi","role":"user"},{"content":"(Searched the web for “kam”)\n\nFound it.","role":"assistant"},` +
		`{"arguments":"{\"id\":\"f\"}","call_id":"toolu_1","name":"read_file","type":"function_call"},` +
		`{"call_id":"toolu_1","output":"A shot\n[An image or a PDF was here, but this model can only read text. Tell the person.]","type":"function_call_output"},` +
		`{"content":"(Read https://a.example)\n\nRead.","role":"assistant"}]`
	if string(raw) != want {
		t.Errorf("got  %s\nwant %s", raw, want)
	}
}

// OpenAI's searches are saved as kam's lookups, with the titles that the answer gave the pages it cited.
func TestWebCallBlocks(t *testing.T) {
	search := webCall{ID: "ws_1", Status: "completed"}
	search.Action.Type, search.Action.Query = "search", "kam"
	search.Action.Sources = []struct{ URL, Title string }{{URL: "https://a.example"}, {URL: "https://b.example", Title: "B"}}
	got := search.block(map[string]string{"https://a.example": "A"})
	if got.Kind != inference.KindSearch || got.Query != "kam" || got.Failed || len(got.Found) != 2 || got.Found[0].Title != "A" || got.Found[1].Title != "B" || got.Own != nil {
		t.Errorf("search: %+v", got)
	}
	page := webCall{ID: "ws_2", Status: "failed"}
	page.Action.Type, page.Action.URL = "open_page", "https://a.example/p"
	if got := page.block(nil); got.Kind != inference.KindPage || got.URL != "https://a.example/p" || !got.Failed {
		t.Errorf("page: %+v", got)
	}
	if step := (webCall{ID: "ws_3"}).step(false); step.Text != "Searching the web" || step.Failed {
		t.Errorf("running: %+v", step)
	}
}
