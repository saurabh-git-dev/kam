package openai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"kam/internal/contracts/points/inference"
	"kam/internal/libs/openaicompat"
)

// maxSites is the most websites the web search tool may be limited to.
const maxSites = 100

// request is the body of one request to the Responses API. Nothing of it is stored at OpenAI.
func request(s inference.Settings, rules string, input []any, limit int64, effort string, summary bool) map[string]any {
	body := map[string]any{"model": s.Model, "instructions": rules, "input": input, "max_output_tokens": limit, "store": false}
	if effort != "" {
		reasoning := map[string]any{"effort": effort}
		if summary {
			reasoning["summary"] = "auto"
		}
		body["reasoning"] = reasoning
	}
	return body
}

func tools(turn inference.Turn) []any {
	list := []any{}
	for _, tool := range turn.Tools {
		required := tool.Required
		if required == nil {
			required = []string{}
		}
		list = append(list, map[string]any{"type": "function", "name": tool.Name, "description": tool.Description, "strict": false,
			"parameters": map[string]any{"type": "object", "properties": tool.Properties, "required": required}})
	}
	for _, offer := range turn.Offers {
		list = append(list, map[string]any{"type": "function", "name": offer.Name, "description": offer.Description, "strict": false, "parameters": offer.Schema})
	}
	if turn.Web.On {
		search := map[string]any{"type": "web_search"}
		if sites := turn.Web.Sites; len(sites) > 0 {
			search["filters"] = map[string]any{"allowed_domains": sites[:min(len(sites), maxSites)]}
		}
		list = append(list, search)
	}
	return list
}

// post sends a request, and once more with a smaller limit when the model can't write as much as Pilot allows.
func (p Provider) post(ctx context.Context, s inference.Settings, body map[string]any, limit int64) (io.ReadCloser, error) {
	res, err := p.Send(ctx, s, "POST", "/responses", body)
	if openaicompat.TooManyTokens(err) && limit > openaicompat.SmallLimit {
		body["max_output_tokens"] = openaicompat.SmallLimit
		res, err = p.Send(ctx, s, "POST", "/responses", body)
	}
	if err != nil {
		return nil, err
	}
	return res.Body, nil
}

// response is what the Responses API answers, in full or at the end of a stream.
type response struct {
	Model, Status string
	Error         *struct{ Code, Message string }
	Incomplete    *struct{ Reason string } `json:"incomplete_details"`
	Output        []json.RawMessage
	Usage         *struct {
		Input   int64 `json:"input_tokens"`
		Output  int64 `json:"output_tokens"`
		Details struct {
			Cached int64 `json:"cached_tokens"`
		} `json:"input_tokens_details"`
	}
}

// item is one entry of the output: a message, a call, reasoning or a web search.
type item struct {
	Type, ID, Status string
	CallID           string `json:"call_id"`
	Name, Arguments  string
	Content          []struct{ Type, Text, Refusal string }
}

// usage counts what a response used, and every web search it ran, which OpenAI prices by the call.
func (r response) usage() inference.Usage {
	var used inference.Usage
	if r.Usage != nil {
		used = inference.Usage{Input: r.Usage.Input, Output: r.Usage.Output, CacheRead: r.Usage.Details.Cached}
	}
	for _, raw := range r.Output {
		var one item
		if json.Unmarshal(raw, &one) == nil && one.Type == "web_search_call" {
			used.Count(inference.WebSearch, 1)
		}
	}
	return used
}

// ended turns how a response ended into an error: none when it is complete.
func (r response) ended() error {
	switch {
	case r.Error != nil:
		return &inference.APIError{Status: 502, Text: r.Error.Code + ": " + r.Error.Message}
	case r.Incomplete != nil && r.Incomplete.Reason == "content_filter":
		return inference.ErrDeclined
	case r.Status == "incomplete" || r.Status != "" && r.Status != "completed":
		return inference.ErrCutOff
	}
	return nil
}

func (r response) full() bool {
	return r.Incomplete != nil && r.Incomplete.Reason == "max_output_tokens"
}

func (p Provider) Complete(ctx context.Context, s inference.Settings, asked inference.Request) (inference.Answer, error) {
	body := request(s, asked.System, []any{map[string]any{"role": "user", "content": asked.Prompt}}, asked.MaxTokens, asked.Effort, false)
	// Plain text asks for no format.
	if asked.Schema != nil {
		body["text"] = map[string]any{"format": map[string]any{"type": "json_schema", "name": "answer", "strict": true, "schema": asked.Schema}}
	}
	got, err := p.post(ctx, s, body, asked.MaxTokens)
	if err != nil {
		return inference.Answer{}, err
	}
	defer got.Close()
	var r response
	if err := json.NewDecoder(io.LimitReader(got, 4<<20)).Decode(&r); err != nil {
		return inference.Answer{}, fmt.Errorf("read the answer: %w", err)
	}
	answer := inference.Answer{Model: r.Model, Usage: r.usage()}
	var text strings.Builder
	refused := false
	for _, raw := range r.Output {
		var one item
		if json.Unmarshal(raw, &one) != nil || one.Type != "message" {
			continue
		}
		for _, part := range one.Content {
			text.WriteString(part.Text)
			refused = refused || part.Type == "refusal"
		}
	}
	answer.Text = strings.TrimSpace(text.String())
	if err := r.ended(); err != nil {
		return answer, err
	}
	switch {
	case refused:
		return answer, inference.ErrDeclined
	case answer.Text == "":
		return answer, inference.ErrCutOff
	}
	return answer, nil
}

var errEarly = errors.New("the stream ended early")
