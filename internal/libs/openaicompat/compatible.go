// Package openaicompat speaks the Chat Completions format, which OpenAI, OpenRouter and many others share. It is no
// provider itself: openai and openrouter use it with their own address and quirks. Chats are saved in Claude's
// format, so a chat can go on with any provider.
package openaicompat

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"kam/internal/contracts/inference"

	"github.com/google/uuid"
)

type Adapter struct {
	Address string
	// KeyCheck is a path asked first when the model list alone does not show whether the key works.
	KeyCheck string
	// Usable leaves out models that Pilot cannot use, by what they support and their prices per token.
	Usable func(can []string, input, output float64) bool
	// Limit puts the most tokens of an answer, and anything else the service wants, in a request.
	Limit func(body map[string]any, limit int64)
	// Cost reads what a call cost from the usage of an answer, for a service that reports it. Without it, or when it
	// returns nil, the cost is unknown.
	Cost func(usage json.RawMessage) *inference.Cost
	// Catalog is the service's own list of default models, when it has one.
	Catalog []inference.ModelInfo
}

func (a Adapter) Defaults() []inference.ModelInfo { return a.Catalog }

func (Adapter) Fixed() string { return "" }

func (a Adapter) Check(ctx context.Context, s inference.Settings) error {
	models, err := a.Models(ctx, s)
	if err != nil {
		return err
	}
	// Without a model, only the key is checked.
	if s.Model == "" {
		return nil
	}
	for _, model := range models {
		if model.ID == s.Model {
			return nil
		}
	}
	return inference.ErrModel
}

type chatMessage struct {
	Role    string     `json:"role"`
	Content string     `json:"content"`
	CallID  string     `json:"tool_call_id,omitempty"`
	Calls   []chatCall `json:"tool_calls,omitempty"`
}

type chatCall struct {
	Index    int    `json:"index,omitempty"`
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func (a Adapter) send(ctx context.Context, s inference.Settings, method, path string, body any) (*http.Response, error) {
	var raw io.Reader
	if body != nil {
		text, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		raw = bytes.NewReader(text)
	}
	req, err := http.NewRequestWithContext(ctx, method, a.Address+path, raw)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.Key)
	req.Header.Set("Content-Type", "application/json")
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if s.HTTP != nil {
		client.Transport = s.HTTP.Transport
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode == 200 {
		return res, nil
	}
	defer res.Body.Close()
	text, _ := io.ReadAll(io.LimitReader(res.Body, 8<<10))
	failure := &inference.APIError{Status: res.StatusCode, Text: string(text)}
	if (res.StatusCode == 401 || res.StatusCode == 403) && inference.Failure(failure) != "balance" {
		return nil, inference.ErrKey
	}
	return nil, failure
}

func (a Adapter) Models(ctx context.Context, s inference.Settings) ([]inference.ModelInfo, error) {
	if a.KeyCheck != "" {
		res, err := a.send(ctx, s, "GET", a.KeyCheck, nil)
		if err != nil {
			return nil, err
		}
		res.Body.Close()
	}
	res, err := a.send(ctx, s, "GET", "/models", nil)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var got struct {
		Data []struct {
			ID, Name string
			Pricing  struct{ Prompt, Completion string }
			Can      []string `json:"supported_parameters"`
		}
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&got); err != nil {
		return nil, err
	}
	list := []inference.ModelInfo{}
	for _, one := range got.Data {
		info := inference.ModelInfo{ID: one.ID, Name: one.Name}
		in, _ := strconv.ParseFloat(one.Pricing.Prompt, 64)
		out, _ := strconv.ParseFloat(one.Pricing.Completion, 64)
		if a.Usable != nil && !a.Usable(one.Can, in, out) {
			continue
		}
		list = append(list, info)
	}
	slices.SortFunc(list, func(x, y inference.ModelInfo) int { return strings.Compare(x.ID, y.ID) })
	return list, nil
}

// otherFormat turns a saved conversation into this format. Claude's reasoning and the web pages it read stay behind.
func otherFormat(system string, history []inference.Message) ([]chatMessage, error) {
	out := []chatMessage{{Role: "system", Content: system}}
	for _, message := range history {
		var blocks []struct {
			Type, Text, ID, Name string
			Input                json.RawMessage
			ToolUseID            string `json:"tool_use_id"`
			Content              json.RawMessage
		}
		if err := json.Unmarshal(message.Content, &blocks); err != nil {
			return nil, err
		}
		one := chatMessage{Role: message.Role}
		for i, block := range blocks {
			switch block.Type {
			case "text":
				if one.Content != "" && (message.Role == "user" || blocks[i-1].Type != "text") {
					one.Content += "\n\n"
				}
				one.Content += block.Text
			case "tool_use":
				call := chatCall{ID: block.ID, Type: "function"}
				call.Function.Name, call.Function.Arguments = block.Name, string(block.Input)
				one.Calls = append(one.Calls, call)
			case "tool_result":
				text, err := resultText(block.Content)
				if err != nil {
					return nil, err
				}
				out = append(out, chatMessage{Role: "tool", CallID: block.ToolUseID, Content: text})
			}
		}
		if one.Content != "" || len(one.Calls) > 0 {
			out = append(out, one)
		}
	}
	return out, nil
}

// resultText is the text of a tool's result. An image or a PDF beside it is left out, because a tool's answer is only
// text in this format.
func resultText(content json.RawMessage) (string, error) {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return text, nil
	}
	var blocks []struct{ Type, Text string }
	if err := json.Unmarshal(content, &blocks); err != nil {
		return "", err
	}
	var out []string
	for _, block := range blocks {
		if block.Type == "text" {
			out = append(out, block.Text)
		} else {
			out = append(out, "[An image or a PDF was here, but this model can only read text. Tell the person.]")
		}
	}
	return strings.Join(out, "\n"), nil
}

func (a Adapter) body(s inference.Settings, messages []chatMessage, limit int64) map[string]any {
	body := map[string]any{"model": s.Model, "messages": messages}
	a.Limit(body, limit)
	return body
}

func reported(usage json.RawMessage) bool {
	return len(usage) > 0 && string(usage) != "null"
}

// used reads the usage of an answer. Its prompt tokens count the cached ones too.
func (a Adapter) used(raw json.RawMessage) inference.Usage {
	var usage struct {
		Prompt     int64 `json:"prompt_tokens"`
		Completion int64 `json:"completion_tokens"`
		Details    struct {
			Cached int64 `json:"cached_tokens"`
			Write  int64 `json:"cache_write_tokens"`
		} `json:"prompt_tokens_details"`
	}
	if !reported(raw) || json.Unmarshal(raw, &usage) != nil {
		return inference.Usage{}
	}
	used := inference.Usage{Input: usage.Prompt, Output: usage.Completion, CacheRead: usage.Details.Cached, CacheWrite: usage.Details.Write}
	if a.Cost != nil {
		used.Cost = a.Cost(raw)
	}
	return used
}

// smallLimit is for models that can't write as much as Pilot allows. The service only says so when it is asked for more.
const smallLimit = 16_000

func tooManyTokens(err error) bool {
	var refusal *inference.APIError
	return errors.As(err, &refusal) && refusal.Status == 400 &&
		(strings.Contains(refusal.Text, "max_tokens") || strings.Contains(refusal.Text, "max_completion_tokens"))
}

func says(reasoning json.RawMessage) bool {
	return len(reasoning) > 0 && string(reasoning) != "null" && string(reasoning) != `""`
}

// Chat asks for the next reply. This format has no web reading of its own, so the model is told so.
func (a Adapter) Chat(ctx context.Context, s inference.Settings, turn inference.Turn) (inference.Reply, error) {
	rules := turn.Rules
	if turn.Web.On {
		rules += "\n\nweb_search and web_fetch are not available at the moment, whatever a context block says. Say so when a question needs them."
	}
	messages, err := otherFormat(rules, turn.History)
	if err != nil {
		return inference.Reply{}, err
	}
	body := a.body(s, messages, turn.MaxTokens)
	body["stream"], body["stream_options"] = true, map[string]any{"include_usage": true}
	var tools []any
	add := func(name, about string, schema any) {
		tools = append(tools, map[string]any{"type": "function", "function": map[string]any{"name": name, "description": about, "parameters": schema}})
	}
	for _, tool := range turn.Tools {
		required := tool.Required
		if required == nil {
			required = []string{}
		}
		add(tool.Name, tool.Description, map[string]any{"type": "object", "properties": tool.Properties, "required": required})
	}
	for _, offer := range turn.Offers {
		add(offer.Name, offer.Description, offer.Schema)
	}
	body["tools"] = tools
	if turn.Last {
		body["tool_choice"] = "none"
	}
	started := time.Now()
	res, err := a.send(ctx, s, "POST", "/chat/completions", body)
	if tooManyTokens(err) && turn.MaxTokens > smallLimit {
		a.Limit(body, smallLimit)
		res, err = a.send(ctx, s, "POST", "/chat/completions", body)
	}
	if err != nil {
		return inference.Reply{}, err
	}
	defer res.Body.Close()

	var reply inference.Reply
	var text strings.Builder
	var calls []chatCall
	var usage json.RawMessage
	finish, refused, done, thinking := "", false, false, false
	thinks := func(now bool) {
		if now != thinking {
			thinking = now
			turn.Thinks(now)
		}
	}
	// Also when the reply ends early.
	defer func() { thinks(false) }()
	lines := bufio.NewScanner(res.Body)
	lines.Buffer(nil, 4<<20)
	for err == nil && !done && lines.Scan() {
		data, ok := strings.CutPrefix(lines.Text(), "data:")
		if data = strings.TrimSpace(data); !ok || data == "" {
			continue
		}
		if data == "[DONE]" {
			done = true
			break
		}
		var chunk struct {
			Model   string
			Usage   json.RawMessage
			Error   *struct{ Message string }
			Choices []struct {
				Finish string `json:"finish_reason"`
				Delta  struct {
					Content, Refusal string
					Calls            []chatCall `json:"tool_calls"`
					// What a model thinks has no name in this format. OpenRouter and others use these two.
					Reasoning        json.RawMessage
					ReasoningContent json.RawMessage `json:"reasoning_content"`
					// OpenRouter says here what is a summary. The two above can hold the reasoning itself.
					Details []struct{ Type, Summary string } `json:"reasoning_details"`
				}
			}
		}
		if err = json.Unmarshal([]byte(data), &chunk); err != nil {
			break
		}
		if chunk.Error != nil {
			err = &inference.APIError{Status: 502, Text: chunk.Error.Message}
			break
		}
		if chunk.Model != "" {
			reply.Model = chunk.Model
		}
		if reported(chunk.Usage) {
			usage = chunk.Usage
		}
		for _, choice := range chunk.Choices {
			if choice.Finish != "" {
				finish = choice.Finish
			}
			refused = refused || choice.Delta.Refusal != ""
			if says(choice.Delta.Reasoning) || says(choice.Delta.ReasoningContent) || len(choice.Delta.Details) > 0 {
				thinks(true)
				for _, one := range choice.Delta.Details {
					if one.Type == "reasoning.summary" && one.Summary != "" && turn.Thought != nil {
						turn.Thought(one.Summary)
					}
				}
			} else if choice.Delta.Content != "" || len(choice.Delta.Calls) > 0 {
				thinks(false)
			}
			if part := choice.Delta.Content; part != "" {
				text.WriteString(part)
				turn.Said(part)
			}
			for _, piece := range choice.Delta.Calls {
				if piece.Index < 0 || piece.Index > 100 {
					continue
				}
				for len(calls) <= piece.Index {
					calls = append(calls, chatCall{})
				}
				calls[piece.Index].Function.Name += piece.Function.Name
				calls[piece.Index].Function.Arguments += piece.Function.Arguments
			}
		}
	}
	if err == nil {
		err = lines.Err()
	}
	if err == nil && !done && finish == "" {
		err = errors.New("the stream ended early")
	}
	reply.Text = text.String()
	reply.Final, reply.Stop = reply.Text, finish
	if reply.Usage = a.used(usage); !reported(usage) && reply.Model != "" {
		// Without the real count, this is on the high side.
		size := 0
		for _, message := range messages {
			size += len(message.Content)
		}
		reply.Usage.Input, reply.Usage.Output = int64(size/3), min(turn.MaxTokens, int64(time.Since(started).Seconds()*100)+1)
	}
	switch {
	case ctx.Err() != nil:
		return reply, ctx.Err()
	case err != nil:
		return reply, err
	case refused || finish == "content_filter":
		return reply, inference.ErrDeclined
	}
	var parts []inference.Part
	if strings.TrimSpace(reply.Text) != "" {
		parts = append(parts, inference.Part{Type: "text", Text: reply.Text})
	}
	if finish == "length" {
		if reply.Full = true; len(parts) > 0 {
			reply.Content = inference.Pack(parts...)
		}
		return reply, inference.ErrCutOff
	}
	for _, one := range calls {
		if one.Function.Name == "" {
			continue
		}
		var input map[string]any
		if one.Function.Arguments == "" {
			one.Function.Arguments = "{}"
		}
		if json.Unmarshal([]byte(one.Function.Arguments), &input) != nil || input == nil {
			return reply, inference.ErrCutOff
		}
		// An own ID, because not every provider accepts those of another.
		call := inference.Call{ID: "call_" + strings.ReplaceAll(uuid.NewString(), "-", ""), Name: one.Function.Name, Input: json.RawMessage(one.Function.Arguments)}
		reply.Calls = append(reply.Calls, call)
		parts = append(parts, inference.Part{Type: "tool_use", ID: call.ID, Name: call.Name, Input: call.Input})
	}
	if len(parts) == 0 {
		return reply, inference.ErrCutOff
	}
	reply.Content = inference.Pack(parts...)
	return reply, nil
}

func (a Adapter) Complete(ctx context.Context, s inference.Settings, request inference.Request) (inference.Answer, error) {
	// Some of these models think first, and that counts towards the limit too.
	body := a.body(s, []chatMessage{{Role: "system", Content: request.System}, {Role: "user", Content: request.Prompt}}, request.MaxTokens)
	body["response_format"] = map[string]any{"type": "json_schema", "json_schema": map[string]any{"name": "answer", "strict": true, "schema": request.Schema}}
	res, err := a.send(ctx, s, "POST", "/chat/completions", body)
	if err != nil {
		return inference.Answer{}, err
	}
	defer res.Body.Close()
	var got struct {
		Model   string
		Usage   json.RawMessage
		Error   *struct{ Message string }
		Choices []struct {
			Finish  string `json:"finish_reason"`
			Message struct{ Content, Refusal string }
		}
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&got); err != nil {
		return inference.Answer{}, fmt.Errorf("read the answer: %w", err)
	}
	if got.Error != nil {
		return inference.Answer{}, &inference.APIError{Status: 502, Text: got.Error.Message}
	}
	answer := inference.Answer{Model: got.Model}
	answer.Usage = a.used(got.Usage)
	if len(got.Choices) == 0 {
		return answer, inference.ErrCutOff
	}
	one := got.Choices[0]
	answer.Text = strings.TrimSpace(one.Message.Content)
	switch {
	case one.Message.Refusal != "" || one.Finish == "content_filter":
		return answer, inference.ErrDeclined
	case one.Finish != "stop" || answer.Text == "":
		return answer, inference.ErrCutOff
	}
	return answer, nil
}
