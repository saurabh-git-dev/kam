package gemini

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"slices"
	"strings"

	"kam/internal/contracts/points/ai"
)

// callID names a call that Gemini gave no ID, as its older models do.
func callID() string {
	random := make([]byte, 16)
	_, _ = rand.Read(random) // It never fails.
	return "call_" + hex.EncodeToString(random)
}

func asOwn(value any) *ai.Own {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err) // Strings always encode.
	}
	return &ai.Own{Provider: kind, Data: raw}
}

// compose fills in what the reply says and asks for, and how it is saved.
func compose(reply ai.Reply, pieces []piece, final response) (ai.Reply, error) {
	var blocks []ai.Block
	var searched []string
	search := -1
	for i, one := range pieces {
		var mine *ai.Own
		if one.ThoughtSignature != "" {
			mine = asOwn(map[string]string{"thoughtSignature": one.ThoughtSignature})
		}
		switch {
		case one.FunctionCall != nil:
			call := ai.Call{ID: one.FunctionCall.ID, Name: one.FunctionCall.Name, Input: one.FunctionCall.Args}
			if call.ID == "" {
				call.ID = callID()
			}
			if len(call.Input) == 0 {
				call.Input = json.RawMessage(`{}`)
			}
			var input map[string]any
			if json.Unmarshal(call.Input, &input) != nil || input == nil {
				return reply, ai.ErrCutOff
			}
			reply.Calls = append(reply.Calls, call)
			blocks = append(blocks, ai.Block{Kind: ai.KindCall, ID: call.ID, Name: call.Name, Input: call.Input, Own: mine})
		case one.ToolCall != nil:
			var answer *toolResponse
			for _, later := range pieces[i+1:] {
				if later.ToolResponse != nil && later.ToolResponse.ID == one.ToolCall.ID {
					answer = later.ToolResponse
				}
			}
			found := lookups(*one.ToolCall, answer, one.raw)
			if len(found) == 0 {
				found = []ai.Block{{Kind: ai.KindOpaque, Own: &ai.Own{Provider: kind, Data: one.raw}}}
			}
			if one.ToolCall.searches() {
				search = len(blocks)
				// Google bills each search of a reply once.
				for _, query := range one.ToolCall.queries() {
					if !slices.Contains(searched, query) {
						searched = append(searched, query)
						reply.Usage.Count(ai.WebSearch, 1)
					}
				}
			}
			if one.ToolCall.reads() {
				reply.Usage.Count(ai.WebFetch, int64(len(one.ToolCall.Args.URLs)))
			}
			reply.Final = ""
			blocks = append(blocks, found...)
		case one.ToolResponse != nil:
			reply.Final = ""
			reply.Read += len(one.raw)
			blocks = append(blocks, ai.Block{Kind: ai.KindOpaque, Own: &ai.Own{Provider: kind, Data: one.raw}})
		case !one.plain:
			blocks = append(blocks, ai.Block{Kind: ai.KindOpaque, Own: &ai.Own{Provider: kind, Data: one.raw}})
		case one.Thought:
			blocks = append(blocks, ai.Block{Kind: ai.KindThought, Text: one.Text, Own: mine})
		case one.Text != "":
			reply.Final += one.Text
			blocks = append(blocks, ai.Block{Kind: ai.KindText, Text: one.Text, Own: mine})
		case mine != nil:
			// A signature that came alone after the text goes back alone.
			blocks = append(blocks, ai.Block{Kind: ai.KindOpaque, Own: asOwn(map[string]string{"text": "", "thoughtSignature": one.ThoughtSignature})})
		}
	}
	// Google tells the pages of all searches together, so they are those of the last one.
	if metadata := final.Candidates; search >= 0 && len(metadata) > 0 && metadata[0].GroundingMetadata != nil {
		for _, chunk := range metadata[0].GroundingMetadata.GroundingChunks {
			if chunk.Web.URI != "" {
				blocks[search].Found = append(blocks[search].Found, ai.Found{URL: chunk.Web.URI, Title: chunk.Web.Title})
			}
		}
	}
	if err := final.ended(); err != nil {
		// A call of a reply that did not end well is not run: it may be cut off, or what was declined.
		reply.Calls = nil
		if !final.full() {
			return reply, err
		}
		// A call can't be sent back without its result either.
		reply.Full = true
		kept := blocks[:0]
		said := false
		for _, one := range blocks {
			if one.Kind != ai.KindCall {
				kept = append(kept, one)
				said = said || one.Kind == ai.KindText || one.OnWeb()
			}
		}
		if said {
			reply.Content = ai.Pack(kept...)
		}
		return reply, ai.ErrCutOff
	}
	if len(blocks) == 0 || len(reply.Calls) == 0 && strings.TrimSpace(reply.Text) == "" {
		return reply, ai.ErrNothing
	}
	reply.Content = ai.Pack(blocks...)
	return reply, nil
}
