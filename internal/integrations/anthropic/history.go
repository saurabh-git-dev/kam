package anthropic

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"

	"kam/internal/contracts/points/inference"
)

// toClaude turns the blocks of a saved message into Claude's. Thinking, web lookups and other blocks go back only when
// Claude wrote them, because it refuses what it did not write; a web lookup of another provider becomes a note of
// what it did. The result of Claude's lookup is a block of its own, where Claude put it.
func toClaude(content json.RawMessage) ([]json.RawMessage, error) {
	blocks, err := inference.Unpack(content)
	if err != nil {
		return nil, err
	}
	out := make([]json.RawMessage, 0, len(blocks))
	for _, b := range blocks {
		own := b.OwnFor(kind)
		switch b.Kind {
		case inference.KindText:
			// Claude refuses a text block without text, which an answer that is only its steps can end with.
			if strings.TrimSpace(b.Text) != "" {
				out = append(out, spliced(object("type", "text", "text", b.Text), own))
			}
		case inference.KindThought:
			if own != nil {
				out = append(out, spliced(object("type", "thinking", "thinking", b.Text), own))
			}
		case inference.KindCall:
			out = append(out, spliced(object("type", "tool_use", "id", b.ID, "name", b.Name, "input", b.Input), own))
		case inference.KindResult:
			out = append(out, result(b))
		case inference.KindSearch, inference.KindPage:
			if own == nil {
				own = object("type", "text", "text", b.Note())
			}
			out = append(out, own)
		case inference.KindOpaque:
			if own != nil {
				out = append(out, own)
			}
		}
	}
	return out, nil
}

// result is what a tool answered, with the images and PDFs it read beside its text.
func result(b inference.Block) json.RawMessage {
	if len(b.Attached) == 0 {
		pairs := []any{"type", "tool_result", "tool_use_id", b.ID}
		if b.Text != "" {
			pairs = append(pairs, "content", b.Text)
		}
		if b.Failed {
			pairs = append(pairs, "is_error", true)
		}
		return object(pairs...)
	}
	content := []any{map[string]any{"type": "text", "text": b.Text}}
	for _, one := range b.Attached {
		block := map[string]any{"type": "image", "source": map[string]any{"type": "base64", "media_type": one.MediaType, "data": base64.StdEncoding.EncodeToString(one.Data)}}
		if one.Kind == inference.KindFile {
			block["type"], block["title"] = "document", one.Title
		}
		content = append(content, block)
	}
	return encode(map[string]any{"type": "tool_result", "tool_use_id": b.ID, "content": content, "is_error": b.Failed})
}

// fromClaude turns the blocks of Claude's reply into kam's. What kam does not read of a block stays in Own, in the order
// Claude wrote it, so that the block goes back as it came.
func fromClaude(content []json.RawMessage) ([]inference.Block, error) {
	out := make([]inference.Block, 0, len(content))
	for _, raw := range content {
		var head struct{ Type, ID, Name string }
		if err := json.Unmarshal(raw, &head); err != nil {
			return nil, err
		}
		var b inference.Block
		var rest json.RawMessage
		var err error
		switch {
		case head.Type == "text":
			b.Kind = inference.KindText
			rest, err = split(raw, map[string]any{"text": &b.Text})
		case head.Type == "thinking":
			b.Kind = inference.KindThought
			rest, err = split(raw, map[string]any{"thinking": &b.Text})
		case head.Type == "tool_use":
			b.Kind = inference.KindCall
			rest, err = split(raw, map[string]any{"id": &b.ID, "name": &b.Name, "input": &b.Input})
		case head.Type == "server_tool_use" && (head.Name == inference.WebSearch || head.Name == inference.WebFetch):
			b, err = lookup(raw, answerTo(content, head.ID))
		default:
			// Also the result of a web lookup: kam reads it with the lookup, and Claude wants it back where it was.
			b = inference.Block{Kind: inference.KindOpaque, Own: &inference.Own{Provider: kind, Data: raw}}
		}
		if err != nil {
			return nil, err
		}
		if rest != nil {
			b.Own = &inference.Own{Provider: kind, Data: rest}
		}
		out = append(out, b)
	}
	return out, nil
}

// lookup is a web search or a page read: what was asked, and what came back when it came in the same reply. Claude's
// block of what was asked is its own data.
func lookup(asked, answer json.RawMessage) (inference.Block, error) {
	var call struct {
		ID, Name string
		Input    struct{ Query, URL string }
	}
	if err := json.Unmarshal(asked, &call); err != nil {
		return inference.Block{}, err
	}
	b := inference.Block{Kind: inference.KindSearch, ID: call.ID, Query: call.Input.Query, Pending: answer == nil}
	if call.Name == inference.WebFetch {
		b = inference.Block{Kind: inference.KindPage, ID: call.ID, URL: call.Input.URL, Pending: answer == nil}
	}
	if answer != nil {
		// Search results are a list, and only an error has a type.
		var got struct {
			Content json.RawMessage
		}
		if err := json.Unmarshal(answer, &got); err != nil {
			return inference.Block{}, err
		}
		var page struct {
			Type    string
			Content struct{ Title string }
		}
		var found []inference.Found
		switch {
		case b.Kind == inference.KindPage:
			_ = json.Unmarshal(got.Content, &page)
			b.Failed, b.Title = page.Type != "web_fetch_result", page.Content.Title
		case json.Unmarshal(got.Content, &found) == nil:
			b.Found = found
		default:
			b.Failed = true
		}
	}
	b.Own = &inference.Own{Provider: kind, Data: asked}
	return b, nil
}

func answersWeb(kind string) bool {
	return kind == "web_fetch_tool_result" || kind == "web_search_tool_result"
}

// answerTo is the result of the web lookup with this ID, or nil while it has none.
func answerTo(content []json.RawMessage, id string) json.RawMessage {
	for _, raw := range content {
		var head struct {
			Type      string
			ToolUseID string `json:"tool_use_id"`
		}
		if json.Unmarshal(raw, &head) == nil && answersWeb(head.Type) && head.ToolUseID == id {
			return raw
		}
	}
	return nil
}

// object writes a JSON object with its keys in the order given: the order in which Claude's blocks were always sent.
func object(pairs ...any) json.RawMessage {
	var out bytes.Buffer
	out.WriteByte('{')
	for i := 0; i < len(pairs); i += 2 {
		if i > 0 {
			out.WriteByte(',')
		}
		out.Write(encode(pairs[i]))
		out.WriteByte(':')
		out.Write(encode(pairs[i+1]))
	}
	out.WriteByte('}')
	return out.Bytes()
}

func encode(value any) json.RawMessage {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err) // Strings, maps and valid JSON always encode.
	}
	return raw
}

// split reads the named fields of a block, and keeps the others, except its type, as an object in their order. It is
// nil when there are none.
func split(raw json.RawMessage, read map[string]any) (json.RawMessage, error) {
	in := json.NewDecoder(bytes.NewReader(raw))
	if open, err := in.Token(); err != nil || open != json.Delim('{') {
		return nil, errors.New("a block of Claude's is not an object")
	}
	var rest []any
	for in.More() {
		name, err := in.Token()
		if err != nil {
			return nil, err
		}
		var value json.RawMessage
		if err := in.Decode(&value); err != nil {
			return nil, err
		}
		key, _ := name.(string)
		if into, ok := read[key]; ok {
			if err := json.Unmarshal(value, into); err != nil {
				return nil, err
			}
		} else if key != "type" {
			rest = append(rest, key, value)
		}
	}
	if len(rest) == 0 {
		return nil, nil
	}
	return object(rest...), nil
}

// spliced is a block with Claude's own fields put back at its end.
func spliced(block, own json.RawMessage) json.RawMessage {
	own = bytes.TrimSpace(own)
	if len(own) < 3 || own[0] != '{' {
		return block
	}
	return append(append(bytes.Clone(block[:len(block)-1]), ','), own[1:]...)
}
