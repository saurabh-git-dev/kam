package openai

import (
	"encoding/json"
	"testing"

	"kam/internal/contracts/points/ai"
)

// A chat that Claude began goes on here: its thinking and own blocks stay behind, its lookups become notes, and a
// result shows its files beside its text. A result without files is only its text.
func TestItemsOfAnotherProvidersChat(t *testing.T) {
	claude := &ai.Own{Provider: "anthropic", Data: json.RawMessage(`{"signature":"s"}`)}
	history := []ai.Message{
		{Role: "user", Content: ai.Pack(ai.TextBlock("<context>today</context>"), ai.TextBlock("Hi"))},
		{Role: "assistant", Content: ai.Pack(ai.Block{Kind: ai.KindThought, Text: "Hmm", Own: claude},
			ai.Block{Kind: ai.KindSearch, ID: "srvtoolu_1", Query: "kam", Own: claude}, ai.Block{Kind: ai.KindOpaque, Own: claude},
			ai.TextBlock("Found"), ai.TextBlock(" it."),
			ai.Block{Kind: ai.KindCall, ID: "toolu_1", Name: "read_file", Input: json.RawMessage(`{"id":"f"}`)})},
		{Role: "user", Content: ai.Pack(ai.Block{Kind: ai.KindResult, ID: "toolu_1", Text: "A shot", Failed: true,
			Attached: []ai.Block{{Kind: ai.KindImage, MediaType: "image/png", Title: "a.png", Data: []byte("p")}, {Kind: ai.KindFile, MediaType: "application/pdf", Title: "a.pdf", Data: []byte("d")},
				{Kind: ai.KindOffice, MediaType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document", Title: "a.docx", Data: []byte("w")}}},
			ai.Block{Kind: ai.KindResult, ID: "toolu_2", Text: "Plain"})},
		{Role: "assistant", Content: ai.Pack(ai.Block{Kind: ai.KindPage, ID: "ws_1", URL: "https://a.example"}, ai.TextBlock("Read."))},
	}
	got, err := items(history)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(got)
	want := `[{"content":"\u003ccontext\u003etoday\u003c/context\u003e\n\nHi","role":"user"},{"content":"(Searched the web for “kam”)\n\nFound it.","role":"assistant"},` +
		`{"arguments":"{\"id\":\"f\"}","call_id":"toolu_1","name":"read_file","type":"function_call"},` +
		`{"call_id":"toolu_1","output":[{"text":"A shot","type":"input_text"},{"image_url":"data:image/png;base64,cA==","type":"input_image"},` +
		`{"file_data":"data:application/pdf;base64,ZA==","filename":"a.pdf","type":"input_file"},` +
		`{"file_data":"data:application/vnd.openxmlformats-officedocument.wordprocessingml.document;base64,dw==","filename":"a.docx","type":"input_file"}],"type":"function_call_output"},` +
		`{"call_id":"toolu_2","output":"Plain","type":"function_call_output"},` +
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
	if got.Kind != ai.KindSearch || got.Query != "kam" || got.Failed || len(got.Found) != 2 || got.Found[0].Title != "A" || got.Found[1].Title != "B" || got.Own != nil {
		t.Errorf("search: %+v", got)
	}
	page := webCall{ID: "ws_2", Status: "failed"}
	page.Action.Type, page.Action.URL = "open_page", "https://a.example/p"
	if got := page.block(nil); got.Kind != ai.KindPage || got.URL != "https://a.example/p" || !got.Failed {
		t.Errorf("page: %+v", got)
	}
	if step := (webCall{ID: "ws_3"}).step(false); step.Text != "Searching the web" || step.Failed {
		t.Errorf("running: %+v", step)
	}
}
