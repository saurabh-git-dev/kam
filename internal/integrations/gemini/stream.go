package gemini

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"kam/internal/contracts/points/ai"
)

var errEarly = errors.New("the stream ended early")

// piece is one part of a reply, put together from the pieces of the stream that carry it.
type piece struct {
	part
	raw json.RawMessage
	// plain marks text and nothing else, which a stream sends in several parts.
	plain bool
}

// gather adds a part of the stream to the reply. Text goes on in the part before it. A part with a signature stays
// apart, also one that comes alone after the text, because Gemini wants a signature back on the part that had it.
func gather(pieces []piece, raw json.RawMessage) []piece {
	next := piece{raw: raw}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &next.part) != nil || json.Unmarshal(raw, &fields) != nil {
		return pieces
	}
	delete(fields, "text")
	delete(fields, "thought")
	delete(fields, "thoughtSignature")
	next.plain = len(fields) == 0
	if last := len(pieces) - 1; next.plain && last >= 0 && pieces[last].plain && pieces[last].Thought == next.Thought && pieces[last].ThoughtSignature == "" && next.ThoughtSignature == "" {
		pieces[last].Text += next.Text
		return pieces
	}
	return append(pieces, next)
}

func tools(turn ai.Turn) []any {
	declared := []any{}
	for _, tool := range turn.Tools {
		required := tool.Required
		if required == nil {
			required = []string{}
		}
		declared = append(declared, map[string]any{"name": tool.Name, "description": tool.Description,
			"parametersJsonSchema": map[string]any{"type": "object", "properties": tool.Properties, "required": required}})
	}
	for _, offer := range turn.Offers {
		declared = append(declared, map[string]any{"name": offer.Name, "description": offer.Description, "parametersJsonSchema": offer.Schema})
	}
	list := webTools(turn.Web)
	if len(declared) > 0 {
		list = append([]any{map[string]any{"functionDeclarations": declared}}, list...)
	}
	return list
}

// Chat asks for the next reply and passes on its text, its thinking and its web lookups as they arrive.
func (Provider) Chat(ctx context.Context, s ai.Settings, turn ai.Turn) (ai.Reply, error) {
	web := webTools(turn.Web) != nil
	history, err := contents(turn.History, web)
	if err != nil {
		return ai.Reply{}, err
	}
	body := request(turn.Rules, history, turn.MaxTokens, turn.Effort, turn.Thought != nil)
	config := map[string]any{}
	if web {
		// Without this, Gemini refuses web tools beside kam's own, and nobody would see what it looked at.
		config["includeServerSideToolInvocations"] = true
	}
	if turn.Last {
		config["functionCallingConfig"] = map[string]any{"mode": "NONE"}
	}
	if list := tools(turn); len(list) > 0 {
		body["tools"] = list
		if len(config) > 0 {
			body["toolConfig"] = config
		}
	}
	started := time.Now()
	stream, err := post(ctx, s, "streamGenerateContent?alt=sse", body)
	if err != nil {
		return ai.Reply{}, err
	}
	defer stream.Close()

	var final response
	hears := listener{turn: turn}
	// Also when the reply ends early.
	defer func() { hears.thinks(false) }()
	lines := bufio.NewScanner(stream)
	lines.Buffer(nil, 16<<20)
	for err == nil && final.Error == nil && lines.Scan() {
		data, ok := strings.CutPrefix(lines.Text(), "data:")
		if data = strings.TrimSpace(data); !ok || data == "" {
			continue
		}
		var chunk response
		if err = json.Unmarshal([]byte(data), &chunk); err != nil {
			break
		}
		final.keep(chunk)
		if len(chunk.Candidates) > 0 {
			for _, raw := range chunk.Candidates[0].Content.Parts {
				hears.add(raw)
			}
		}
	}
	if err == nil {
		err = lines.Err()
	}
	reply := ai.Reply{Text: hears.text.String(), Model: final.ModelVersion, Stop: final.stop(), Usage: final.usage()}
	if final.UsageMetadata == nil {
		// Without the real count, this is on the high side.
		raw, _ := json.Marshal(history)
		reply.Usage.Input, reply.Usage.Output = int64((len(raw)+len(turn.Rules))/3), min(turn.MaxTokens, int64(time.Since(started).Seconds()*100)+1)
	}
	switch {
	case ctx.Err() != nil:
		return reply, ctx.Err()
	case err != nil:
		return reply, err
	case final.Error == nil && final.stop() == "":
		return reply, errEarly
	}
	return compose(reply, hears.pieces, final)
}

// listener passes a reply on while its parts arrive, and keeps them.
type listener struct {
	turn   ai.Turn
	text   strings.Builder
	pieces []piece
	// looked is set after a web lookup, until the text that follows it.
	thinking, looked bool
}

func (l *listener) thinks(now bool) {
	if now != l.thinking && l.turn.Thinks != nil {
		l.turn.Thinks(now)
	}
	l.thinking = now
}

func (l *listener) add(raw json.RawMessage) {
	before := len(l.pieces)
	l.pieces = gather(l.pieces, raw)
	var one part
	_ = json.Unmarshal(raw, &one) // gather left out what it could not read.
	switch {
	case one.ToolCall != nil && len(l.pieces) > before:
		l.thinks(false)
		l.looked = true
		for _, block := range lookups(*one.ToolCall, nil, nil) {
			l.turn.Looked(block.Step(), true)
		}
	case one.ToolResponse != nil:
		for _, asked := range l.pieces {
			if asked.ToolCall != nil && asked.ToolCall.ID == one.ToolResponse.ID {
				for _, block := range lookups(*asked.ToolCall, one.ToolResponse, nil) {
					l.turn.Looked(block.Step(), false)
				}
			}
		}
	case one.FunctionCall != nil:
		l.thinks(false)
	case one.Thought && one.Text != "":
		l.thinks(true)
		if l.turn.Thought != nil {
			l.turn.Thought(one.Text)
		}
	case one.Text != "":
		l.thinks(false)
		// Text around a lookup comes in separate parts.
		if l.looked && l.text.Len() > 0 {
			l.text.WriteString("\n\n")
			l.turn.Said("\n\n")
		}
		l.looked = false
		l.text.WriteString(one.Text)
		l.turn.Said(one.Text)
	}
}

// keep takes over what a piece of the stream says of the whole reply. The counts of the last piece are the full ones.
func (r *response) keep(chunk response) {
	if chunk.UsageMetadata != nil {
		r.UsageMetadata = chunk.UsageMetadata
	}
	if chunk.ModelVersion != "" {
		r.ModelVersion = chunk.ModelVersion
	}
	if chunk.PromptFeedback != nil {
		r.PromptFeedback = chunk.PromptFeedback
	}
	if chunk.Error != nil {
		r.Error = chunk.Error
	}
	if len(chunk.Candidates) == 0 {
		return
	}
	if len(r.Candidates) == 0 {
		r.Candidates = make([]candidate, 1)
	}
	if chunk.Candidates[0].FinishReason != "" {
		r.Candidates[0].FinishReason = chunk.Candidates[0].FinishReason
	}
	if chunk.Candidates[0].GroundingMetadata != nil {
		r.Candidates[0].GroundingMetadata = chunk.Candidates[0].GroundingMetadata
	}
}
