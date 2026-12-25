package openai

import (
	"cmp"
	"encoding/json"
	"strings"

	"kam/internal/contracts/inference"
	"kam/internal/libs/openaicompat"
)

type block struct {
	Type, Text, ID, Name string
	Input                json.RawMessage
	ToolUseID            string `json:"tool_use_id"`
	Content              json.RawMessage
}

// items turns a saved conversation into the input of the Responses API. Reasoning stays behind, because nothing is
// stored at OpenAI and Claude's cannot be read here. A web lookup becomes a note of what it did: what was found is in
// the text that followed.
func items(history []inference.Message) ([]any, error) {
	var out []any
	for _, message := range history {
		var blocks []block
		if err := json.Unmarshal(message.Content, &blocks); err != nil {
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
			switch one.Type {
			case "text":
				if text.Len() > 0 && (message.Role == "user" || blocks[i-1].Type != "text") {
					text.WriteString("\n\n")
				}
				text.WriteString(one.Text)
			case "server_tool_use":
				web := inference.WebBlock{Type: one.Type, Name: one.Name}
				if _ = json.Unmarshal(one.Input, &web.Input); web.OnWeb() {
					if text.Len() > 0 {
						text.WriteString("\n\n")
					}
					text.WriteString(web.Note())
				}
			case "tool_use":
				flush()
				out = append(out, map[string]any{"type": "function_call", "call_id": one.ID, "name": one.Name, "arguments": string(one.Input)})
			case "tool_result":
				flush()
				result, err := openaicompat.ResultText(one.Content)
				if err != nil {
					return nil, err
				}
				out = append(out, map[string]any{"type": "function_call_output", "call_id": one.ToolUseID, "output": result})
			}
		}
		flush()
	}
	return out, nil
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

func (w webCall) asked() inference.WebBlock {
	asked := inference.WebBlock{Type: "server_tool_use", ID: w.ID, Name: inference.WebSearch}
	if w.reads() {
		asked.Name, asked.Input.URL = inference.WebFetch, w.Action.URL
	} else {
		asked.Input.Query = w.Action.Query
	}
	return asked
}

// saved writes a web search in Claude's format: what was asked and what was found, as Pilot shows any lookup on the
// web. Opening a page is reading it. The titles are those the answer gave the pages it cited.
func (w webCall) saved(titles map[string]string) []any {
	asked := w.asked()
	input := map[string]any{"query": asked.Input.Query}
	var result any
	kind := "web_search_tool_result"
	switch {
	case w.reads():
		input, kind = map[string]any{"url": asked.Input.URL}, "web_fetch_tool_result"
		result = map[string]any{"type": "web_fetch_tool_error", "error_code": "unavailable"}
		if w.Status == "completed" {
			result = map[string]any{"type": "web_fetch_result", "url": asked.Input.URL}
		}
	case w.Status != "completed":
		result = map[string]any{"type": "web_search_tool_result_error", "error_code": "unavailable"}
	default:
		found := []map[string]any{}
		for _, source := range w.Action.Sources {
			found = append(found, map[string]any{"type": "web_search_result", "url": source.URL, "title": cmp.Or(source.Title, titles[source.URL])})
		}
		result = found
	}
	return []any{
		map[string]any{"type": "server_tool_use", "id": w.ID, "name": asked.Name, "input": input},
		map[string]any{"type": kind, "tool_use_id": w.ID, "content": result},
	}
}

// step is how the search is shown while it runs, and once it is done.
func (w webCall) step(done bool) inference.Step {
	if !done {
		step := w.asked().Step(nil)
		// What it searches for is only known once it is done.
		if w.Action.Query == "" && !w.reads() {
			step.Text = "Searching the web"
		}
		return step
	}
	result := &inference.WebResult{}
	switch {
	case w.Status != "completed":
		result.Type = "error"
	case w.reads():
		result.Type = "web_fetch_result"
	}
	return w.asked().Step(result)
}
