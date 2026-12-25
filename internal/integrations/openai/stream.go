package openai

import (
	"bufio"
	"context"
	"encoding/json"
	"strings"
	"time"

	"kam/internal/contracts/inference"
)

// event is one event of a stream of the Responses API.
type event struct {
	Type     string
	Delta    string
	Item     json.RawMessage
	Response *response
	// An error event says what went wrong itself.
	Code, Message string
}

// Chat asks for the next reply and passes on its text, its thinking and its web searches as they arrive.
func (p Provider) Chat(ctx context.Context, s inference.Settings, turn inference.Turn) (inference.Reply, error) {
	input, err := items(turn.History)
	if err != nil {
		return inference.Reply{}, err
	}
	body := request(s, turn.Rules, input, turn.MaxTokens, turn.Effort, turn.Thought != nil)
	body["stream"], body["tools"] = true, tools(turn)
	if turn.Last {
		body["tool_choice"] = "none"
	}
	started := time.Now()
	stream, err := p.post(ctx, s, body, turn.MaxTokens)
	if err != nil {
		return inference.Reply{}, err
	}
	defer stream.Close()

	var reply inference.Reply
	var text strings.Builder
	var final *response
	var output []json.RawMessage
	thinking, summed := false, false
	thinks := func(now bool) {
		if now != thinking {
			thinking = now
			turn.Thinks(now)
		}
	}
	// Also when the reply ends early.
	defer func() { thinks(false) }()
	said := func(part string) {
		thinks(false)
		text.WriteString(part)
		turn.Said(part)
	}
	lines := bufio.NewScanner(stream)
	lines.Buffer(nil, 16<<20)
	for err == nil && final == nil && lines.Scan() {
		data, ok := strings.CutPrefix(lines.Text(), "data:")
		if data = strings.TrimSpace(data); !ok || data == "" || data == "[DONE]" {
			continue
		}
		var e event
		if err = json.Unmarshal([]byte(data), &e); err != nil {
			break
		}
		switch e.Type {
		case "response.created":
			if e.Response != nil {
				reply.Model = e.Response.Model
			}
		case "response.output_item.added":
			var one item
			_ = json.Unmarshal(e.Item, &one)
			switch one.Type {
			case "reasoning":
				thinks(true)
			case "message":
				// Text around a lookup comes in separate messages.
				if text.Len() > 0 {
					said("\n\n")
				}
			case "web_search_call":
				thinks(false)
				turn.Looked(webCall{ID: one.ID}.step(false), true)
			}
		case "response.reasoning_summary_text.delta":
			thinks(true)
			if turn.Thought != nil {
				turn.Thought(e.Delta)
				summed = true
			}
		case "response.reasoning_summary_part.added":
			if summed && turn.Thought != nil {
				turn.Thought("\n\n")
			}
		case "response.output_text.delta":
			said(e.Delta)
		case "response.output_item.done":
			output = append(output, e.Item)
			var one item
			var call webCall
			if json.Unmarshal(e.Item, &one) == nil && one.Type == "web_search_call" && json.Unmarshal(e.Item, &call) == nil {
				turn.Looked(call.step(true), false)
			}
		case "response.completed", "response.incomplete", "response.failed":
			final = e.Response
		case "error":
			err = &inference.APIError{Status: 502, Text: e.Code + ": " + e.Message}
		}
	}
	if err == nil {
		err = lines.Err()
	}
	if err == nil && final == nil {
		err = errEarly
	}
	reply.Text = text.String()
	if final != nil {
		reply.Model, reply.Stop = final.Model, final.Status
		if final.Incomplete != nil {
			reply.Stop = final.Incomplete.Reason
		}
		// The output of the end event is the whole of it. A stream that ended early keeps what was done.
		if len(final.Output) > 0 {
			output = final.Output
		}
		final.Output = output
		reply.Usage = final.usage()
	}
	if final == nil || final.Usage == nil {
		// Without the real count, this is on the high side.
		raw, _ := json.Marshal(input)
		reply.Usage.Input, reply.Usage.Output = int64((len(raw)+len(turn.Rules))/3), min(turn.MaxTokens, int64(time.Since(started).Seconds()*100)+1)
	}
	switch {
	case ctx.Err() != nil:
		return reply, ctx.Err()
	case err != nil:
		return reply, err
	}
	return compose(reply, output, final)
}

// compose fills in what the reply says and asks for, and how it is saved, in Claude's format.
func compose(reply inference.Reply, output []json.RawMessage, final *response) (inference.Reply, error) {
	var blocks []any
	refused := false
	titles := cited(output)
	for _, raw := range output {
		var one item
		if json.Unmarshal(raw, &one) != nil {
			continue
		}
		switch one.Type {
		case "message":
			var said strings.Builder
			for _, part := range one.Content {
				said.WriteString(part.Text)
				refused = refused || part.Type == "refusal"
			}
			if said.Len() == 0 {
				continue
			}
			if reply.Final != "" {
				reply.Final += "\n\n"
			}
			reply.Final += said.String()
			blocks = append(blocks, inference.Part{Type: "text", Text: said.String()})
		case "web_search_call":
			var call webCall
			_ = json.Unmarshal(raw, &call)
			reply.Final = ""
			blocks = append(blocks, call.saved(titles)...)
		case "function_call":
			if one.Arguments == "" {
				one.Arguments = "{}"
			}
			var input map[string]any
			if json.Unmarshal([]byte(one.Arguments), &input) != nil || input == nil {
				return reply, inference.ErrCutOff
			}
			call := inference.Call{ID: one.CallID, Name: one.Name, Input: json.RawMessage(one.Arguments)}
			reply.Calls = append(reply.Calls, call)
			blocks = append(blocks, inference.Part{Type: "tool_use", ID: call.ID, Name: call.Name, Input: call.Input})
		}
	}
	if refused {
		return reply, inference.ErrDeclined
	}
	if err := final.ended(); err != nil {
		if !final.full() {
			return reply, err
		}
		// A call that was cut off can't be sent back, nor one without its result.
		reply.Full, reply.Calls = true, nil
		kept := blocks[:0]
		for _, one := range blocks {
			if part, ok := one.(inference.Part); !ok || part.Type != "tool_use" {
				kept = append(kept, one)
			}
		}
		if len(kept) > 0 {
			reply.Content = pack(kept)
		}
		return reply, inference.ErrCutOff
	}
	if len(blocks) == 0 || len(reply.Calls) == 0 && strings.TrimSpace(reply.Text) == "" {
		return reply, inference.ErrCutOff
	}
	reply.Content = pack(blocks)
	return reply, nil
}

func pack(blocks []any) json.RawMessage {
	raw, err := json.Marshal(blocks)
	if err != nil {
		panic(err) // Strings and maps of them always encode.
	}
	return raw
}

// cited are the titles of the pages that the answer cites, by their addresses.
func cited(output []json.RawMessage) map[string]string {
	titles := map[string]string{}
	for _, raw := range output {
		var message struct {
			Type    string
			Content []struct {
				Annotations []struct{ Type, URL, Title string }
			}
		}
		if json.Unmarshal(raw, &message) != nil || message.Type != "message" {
			continue
		}
		for _, part := range message.Content {
			for _, note := range part.Annotations {
				if note.Type == "url_citation" && note.Title != "" {
					titles[note.URL] = note.Title
				}
			}
		}
	}
	return titles
}
