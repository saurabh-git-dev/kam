// Package anthropic answers Pilot with Anthropic's Claude API. It never reads credentials from the environment: kam uses the
// key an admin set.
package anthropic

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"kam/internal/contracts/points/inference"
	"kam/internal/contracts/provider"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/packages/param"
)

// Model is the one that is asked when a call names none. It is the one in design D10: run the evals in design §11
// before changing it.
const Model = "claude-opus-5-5"

const kind = "anthropic"

type Provider struct{}

func New() Provider { return Provider{} }

func (Provider) Kind() string { return kind }

func (Provider) About() provider.About {
	return provider.About{Name: "Anthropic", Points: []string{inference.Models.Name}}
}

func (p Provider) Register(*provider.Plug) error {
	inference.Models.Implement(kind, p)
	return nil
}

// model is the one a call asks: the one it was given, or Model.
func model(s inference.Settings) string { return cmp.Or(s.Model, Model) }

//go:embed models.json
var models []byte

func (Provider) Defaults() []inference.ModelInfo { return inference.ReadDefaults(models) }

func client(s inference.Settings) anthropic.Client {
	way := s.HTTP
	if way == nil {
		way = &http.Client{Timeout: 90 * time.Second}
	}
	return anthropic.NewClient(option.WithoutEnvironmentDefaults(), option.WithAPIKey(s.Key), option.WithHTTPClient(way), option.WithMaxRetries(1))
}

func (Provider) Check(ctx context.Context, s inference.Settings) error {
	client := client(s)
	_, err := client.Models.Get(ctx, model(s), anthropic.ModelGetParams{})
	return refusal(err)
}

func (Provider) Models(context.Context, inference.Settings) ([]inference.ModelInfo, error) {
	return nil, nil
}

func refusal(err error) error {
	var apiErr *anthropic.Error
	if !errors.As(err, &apiErr) {
		return err
	}
	if apiErr.StatusCode == 401 || apiErr.StatusCode == 403 {
		return inference.ErrKey
	}
	return &inference.APIError{Status: apiErr.StatusCode, Text: apiErr.RawJSON(), RequestID: apiErr.RequestID, Err: err}
}

func (Provider) Complete(ctx context.Context, s inference.Settings, request inference.Request) (inference.Answer, error) {
	client := client(s)
	output := anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffort(request.Effort)}
	// A format without a schema is refused, so plain text asks for none.
	if request.Schema != nil {
		output.Format = anthropic.BetaJSONOutputFormatParam{Schema: request.Schema}
	}
	message, err := client.Beta.Messages.New(ctx, anthropic.BetaMessageNewParams{
		Model:        model(s),
		MaxTokens:    request.MaxTokens,
		System:       []anthropic.BetaTextBlockParam{{Text: request.System}},
		Messages:     []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(request.Prompt))},
		OutputConfig: output,
		// Design §8.1: a declined request is retried on the server by a suitable model.
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
	})
	if err != nil {
		return inference.Answer{}, refusal(err)
	}
	answer := inference.Answer{Model: string(message.Model)}
	answer.Usage = usage(message)
	var out strings.Builder
	for _, block := range message.Content {
		if part, ok := block.AsAny().(anthropic.BetaTextBlock); ok {
			out.WriteString(part.Text)
		}
	}
	answer.Text = strings.TrimSpace(out.String())
	switch {
	case message.StopReason == anthropic.BetaStopReasonRefusal:
		return answer, inference.ErrDeclined
	case message.StopReason != anthropic.BetaStopReasonEndTurn || answer.Text == "":
		return answer, inference.ErrCutOff
	}
	return answer, nil
}

// usage adds up the tokens of a reply. With a fallback there is one entry per attempt. The API counts cached input
// apart from the rest, and Usage counts it as input too. It reports no cost.
func usage(message *anthropic.BetaMessage) inference.Usage {
	var used inference.Usage
	add := func(in, out, cacheRead, cacheWrite int64) {
		used.Input += in + cacheRead + cacheWrite
		used.Output += out
		used.CacheRead += cacheRead
		used.CacheWrite += cacheWrite
	}
	for _, attempt := range message.Usage.Iterations {
		add(attempt.InputTokens, attempt.OutputTokens, attempt.CacheReadInputTokens, attempt.CacheCreationInputTokens)
	}
	if len(message.Usage.Iterations) == 0 {
		add(message.Usage.InputTokens, message.Usage.OutputTokens, message.Usage.CacheReadInputTokens, message.Usage.CacheCreationInputTokens)
	}
	used.Count(inference.WebSearch, message.Usage.ServerToolUse.WebSearchRequests)
	used.Count(inference.WebFetch, message.Usage.ServerToolUse.WebFetchRequests)
	return used
}

func tools(turn inference.Turn) []anthropic.BetaToolUnionParam {
	tools := make([]anthropic.BetaToolUnionParam, 0, len(turn.Tools)+len(turn.Offers)+2)
	for _, tool := range turn.Tools {
		tools = append(tools, anthropic.BetaToolUnionParam{OfTool: &anthropic.BetaToolParam{Name: tool.Name, Description: anthropic.String(tool.Description),
			InputSchema: anthropic.BetaToolInputSchemaParam{Properties: tool.Properties, Required: tool.Required}}})
	}
	for _, offer := range turn.Offers {
		var schema map[string]any
		if json.Unmarshal(offer.Schema, &schema) != nil {
			continue
		}
		input := anthropic.BetaToolInputSchemaParam{Properties: schema["properties"]}
		if input.Properties == nil {
			input.Properties = map[string]any{}
		}
		if required, ok := schema["required"].([]any); ok {
			for _, name := range required {
				if name, ok := name.(string); ok {
					input.Required = append(input.Required, name)
				}
			}
		}
		for _, name := range []string{"type", "properties", "required"} {
			delete(schema, name)
		}
		input.ExtraFields = schema
		tools = append(tools, anthropic.BetaToolUnionParam{OfTool: &anthropic.BetaToolParam{Name: offer.Name, Description: anthropic.String(offer.Description), InputSchema: input}})
	}
	if turn.Web.On {
		// Without this, Claude may search and read from inside code it runs, where nobody sees what it looked at.
		direct := []string{"direct"}
		sites := turn.Web.Sites
		tools = append(tools,
			anthropic.BetaToolUnionParam{OfWebSearchTool20260318: &anthropic.BetaWebSearchTool20260318Param{MaxUses: anthropic.Int(inference.WebSearches), AllowedDomains: sites, AllowedCallers: direct}},
			anthropic.BetaToolUnionParam{OfWebFetchTool20260318: &anthropic.BetaWebFetchTool20260318Param{MaxUses: anthropic.Int(inference.WebPages), MaxContentTokens: anthropic.Int(inference.WebPageTokens), AllowedDomains: sites, AllowedCallers: direct}})
	}
	return tools
}

func (Provider) Chat(ctx context.Context, s inference.Settings, turn inference.Turn) (inference.Reply, error) {
	if s.HTTP == nil {
		// The context sets the time limit. A client timeout would also cut off a long answer.
		s.HTTP = &http.Client{}
	}
	client := client(s)
	messages := make([]anthropic.BetaMessageParam, 0, len(turn.History))
	for _, message := range turn.History {
		content, err := toClaude(message.Content)
		if err != nil {
			return inference.Reply{}, err
		}
		if len(content) == 0 {
			continue
		}
		raw := object("role", message.Role, "content", content)
		messages = append(messages, param.Override[anthropic.BetaMessageParam](raw))
	}
	params := anthropic.BetaMessageNewParams{
		Model:     model(s),
		MaxTokens: turn.MaxTokens,
		System:    []anthropic.BetaTextBlockParam{{Text: turn.Rules, CacheControl: anthropic.NewBetaCacheControlEphemeralParam()}},
		Messages:  messages,
		Tools:     tools(turn),
		// Caches the conversation so far, which the next lookup or question sends again.
		CacheControl: anthropic.NewBetaCacheControlEphemeralParam(),
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffort(turn.Effort)},
		// After an update changes the rules or the tools, older chats lose their saved reasoning instead of failing.
		Thinking: anthropic.BetaThinkingConfigParamUnion{OfAdaptive: &anthropic.BetaThinkingConfigAdaptiveParam{
			BlockBinding: anthropic.BetaThinkingBlockBindingParam{PrefixMismatchBehavior: anthropic.BetaThinkingPrefixMismatchBehaviorDropBlock}}},
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01, anthropic.AnthropicBetaThinkingBindingControls2026_08_01},
	}
	if turn.Last {
		params.ToolChoice = anthropic.BetaToolChoiceUnionParam{OfNone: &anthropic.BetaToolChoiceNoneParam{}}
	}
	if turn.Thought != nil {
		params.Thinking.OfAdaptive.Display = anthropic.BetaThinkingConfigAdaptiveDisplaySummarized
	}
	started := time.Now()
	stream := client.Beta.Messages.NewStreaming(ctx, params)
	defer stream.Close()
	var message anthropic.BetaMessage
	var text strings.Builder
	done, thinking, summed := false, false, false
	thinks := func(now bool) {
		if now != thinking {
			thinking = now
			turn.Thinks(now)
		}
	}
	// Also when the reply ends early.
	defer func() { thinks(false) }()
	var failure error
	for failure == nil && stream.Next() {
		event := stream.Current()
		if failure = message.Accumulate(event); failure != nil {
			break
		}
		switch event.Type {
		case "content_block_start":
			// The block opens as soon as it thinks, also when its text is left out. Several can follow each other.
			thinks(event.ContentBlock.Type == "thinking" || event.ContentBlock.Type == "redacted_thinking")
			if summed = summed && thinking; summed {
				turn.Thought("\n\n")
			}
			// Text around a lookup comes in separate blocks. Text with sources does too, but in the middle of a sentence.
			if event.ContentBlock.Type == "text" && text.Len() > 0 && !afterText(message.Content, len(message.Content)-1) {
				text.WriteString("\n\n")
				turn.Said("\n\n")
			}
		case "content_block_delta":
			if event.Delta.Type == "thinking_delta" && event.Delta.Thinking != "" && turn.Thought != nil {
				summed = true
				turn.Thought(event.Delta.Thinking)
			}
			if event.Delta.Type == "text_delta" {
				text.WriteString(event.Delta.Text)
				turn.Said(event.Delta.Text)
			}
		case "content_block_stop":
			if step, running, ok := webProgress(&message, int(event.Index)); ok {
				turn.Looked(step, running)
			}
		case "message_stop":
			done = true
		}
	}
	reply := inference.Reply{Text: text.String(), Model: string(message.Model), Stop: string(message.StopReason)}
	if failure == nil {
		failure = stream.Err()
	}
	reply.Usage = usage(&message)
	if failure == nil && !done {
		failure = errors.New("the stream ended early")
	}
	if failure != nil {
		if message.ID != "" {
			// The real count only arrives at the end. Faster than 100 tokens a second is unlikely, so this is on the high side.
			reply.Usage.Output = min(turn.MaxTokens, int64(time.Since(started).Seconds()*100)+1)
		}
		if ctx.Err() != nil {
			failure = ctx.Err()
		}
		return reply, refusal(failure)
	}
	switch message.StopReason {
	case anthropic.BetaStopReasonEndTurn, anthropic.BetaStopReasonToolUse:
	case anthropic.BetaStopReasonPauseTurn:
		reply.Paused = true
	case anthropic.BetaStopReasonRefusal:
		return reply, inference.ErrDeclined
	case anthropic.BetaStopReasonMaxTokens:
		reply.Full = true
		if kept := unfinished(message.Content); len(kept) > 0 {
			failure = compose(&reply, kept)
		}
		return reply, cmp.Or(failure, inference.ErrCutOff)
	default:
		return reply, inference.ErrCutOff
	}
	failure = compose(&reply, message.Content)
	return reply, failure
}

// unfinished is the part of a reply that reached its limit which can be sent back. Claude refuses thinking and calls
// that were cut off, and a call without its result.
func unfinished(content []anthropic.BetaContentBlockUnion) []anthropic.BetaContentBlockUnion {
	content = slices.DeleteFunc(slices.Clone(content), func(block anthropic.BetaContentBlockUnion) bool { return block.Type == "tool_use" })
	for n := len(content); n > 0; n-- {
		last := content[n-1]
		if last.Type == "text" && strings.TrimSpace(last.Text) != "" || answersWeb(last.Type) {
			return content[:n]
		}
	}
	return nil
}

// compose fills in what the reply says and asks for, and how it is sent back.
func compose(reply *inference.Reply, content []anthropic.BetaContentBlockUnion) error {
	// When another model took over halfway, only text from before that point may be sent back.
	switched := -1
	for i, block := range content {
		if block.Type == "fallback" {
			switched = i
		}
	}
	blocks := make([]json.RawMessage, 0, len(content))
	for i, block := range content {
		if i < switched && block.Type != "text" && block.Type != "fallback" || block.Type == "text" && block.Text == "" {
			continue
		}
		if block.Type == "tool_use" {
			call := inference.Call{ID: block.ID, Name: block.Name, Input: json.RawMessage(block.Input)}
			if !json.Valid(call.Input) {
				return inference.ErrCutOff
			}
			reply.Calls = append(reply.Calls, call)
		}
		switch block.Type {
		case "text":
			if reply.Final != "" && !afterText(content, i) {
				reply.Final += "\n\n"
			}
			reply.Final += block.Text
		case "web_fetch_tool_result", "web_search_tool_result":
			reply.Final = ""
			reply.Read += len(block.RawJSON())
		}
		raw, err := json.Marshal(block.ToParam())
		if err != nil {
			return err
		}
		blocks = append(blocks, raw)
	}
	if len(reply.Calls) == 0 && strings.TrimSpace(reply.Text) == "" && !reply.Paused && !reply.Full {
		return inference.ErrNothing
	}
	kept, err := fromClaude(blocks)
	if err != nil {
		return err
	}
	reply.Content = inference.Pack(kept...)
	return nil
}

func afterText(content []anthropic.BetaContentBlockUnion, at int) bool {
	return at > 0 && at <= len(content) && content[at-1].Type == "text"
}

// webProgress is the step of a web lookup whose block just ended: running when it was asked, done with its result.
func webProgress(message *anthropic.BetaMessage, index int) (step inference.Step, running, ok bool) {
	if index < 0 || index >= len(message.Content) {
		return step, false, false
	}
	raw := func(i int) json.RawMessage {
		raw, _ := json.Marshal(message.Content[i].ToParam())
		return raw
	}
	block := message.Content[index]
	switch {
	case block.Type == "server_tool_use" && (block.Name == inference.WebSearch || block.Name == inference.WebFetch):
		if asked, err := lookup(raw(index), nil); err == nil {
			return asked.Step(), true, true
		}
	case answersWeb(block.Type):
		for i := range index {
			if asked := message.Content[i]; asked.Type == "server_tool_use" && asked.ID == block.ToolUseID {
				if done, err := lookup(raw(i), raw(index)); err == nil {
					return done.Step(), false, true
				}
			}
		}
	}
	return step, false, false
}
