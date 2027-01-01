package openai

import (
	"cmp"
	"encoding/base64"
	"strings"

	"kam/internal/contracts/points/ai"
)

// items turns a saved conversation into the input of the Responses API. Thinking stays behind, because nothing is
// stored at OpenAI and another provider's cannot be read here. A web lookup becomes a note of what it did: what was
// found is in the text that followed.
func items(history []ai.Message) ([]any, error) {
	var out []any
	for _, message := range history {
		blocks, err := ai.Unpack(message.Content)
		if err != nil {
			return nil, err
		}
		var text strings.Builder
		flush := func() {
			if text.Len() > 0 {
				out = append(out, map[string]any{"role": message.Role, "content": text.String()})
				text.Reset()
			}
		}
		for i, one := range blocks {
			switch one.Kind {
			case ai.KindText:
				if text.Len() > 0 && (message.Role == "user" || blocks[i-1].Kind != ai.KindText) {
					text.WriteString("\n\n")
				}
				text.WriteString(one.Text)
			case ai.KindSearch, ai.KindPage:
				if text.Len() > 0 {
					text.WriteString("\n\n")
				}
				text.WriteString(one.Note())
			case ai.KindCall:
				flush()
				out = append(out, map[string]any{"type": "function_call", "call_id": one.ID, "name": one.Name, "arguments": string(one.Input)})
			case ai.KindResult:
				flush()
				out = append(out, map[string]any{"type": "function_call_output", "call_id": one.ID, "output": output(one)})
			}
		}
		flush()
	}
	return out, nil
}

// output is what a tool answered: its text, or a list of its text and the files it shows when it has any.
func output(result ai.Block) any {
	if len(result.Attached) == 0 {
		return result.Text
	}
	parts := []any{map[string]any{"type": "input_text", "text": result.Text}}
	for _, one := range result.Attached {
		data := "data:" + one.MediaType + ";base64," + base64.StdEncoding.EncodeToString(one.Data)
		if one.Kind == ai.KindImage {
			parts = append(parts, map[string]any{"type": "input_image", "image_url": data})
		} else {
			parts = append(parts, map[string]any{"type": "input_file", "filename": one.Title, "file_data": data})
		}
	}
	return parts
}

// webCall is a web search that OpenAI ran, as it reports it when it is done.
type webCall struct {
	ID, Status string
	Action     struct {
		Type, Query, URL string
		Sources          []struct{ URL, Title string }
	}
}

func (w webCall) reads() bool { return w.Action.Type == "open_page" || w.Action.Type == "find_in_page" }

// block is the web search as kam saves it. Opening a page is reading it. The titles are those the answer gave the
// pages it cited.
func (w webCall) block(titles map[string]string) ai.Block {
	failed := w.Status != "completed"
	if w.reads() {
		return ai.Block{Kind: ai.KindPage, ID: w.ID, URL: w.Action.URL, Failed: failed}
	}
	b := ai.Block{Kind: ai.KindSearch, ID: w.ID, Query: w.Action.Query, Failed: failed}
	for _, source := range w.Action.Sources {
		b.Found = append(b.Found, ai.Found{URL: source.URL, Title: cmp.Or(source.Title, titles[source.URL])})
	}
	return b
}

// step is how the search is shown while it runs, and once it is done.
func (w webCall) step(done bool) ai.Step {
	b := w.block(nil)
	if !done {
		b.Failed = false
	}
	step := b.Step()
	// What it searches for is only known once it is done.
	if !done && w.Action.Query == "" && !w.reads() {
		step.Text = "Searching the web"
	}
	return step
}
