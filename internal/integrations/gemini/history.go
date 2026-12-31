package gemini

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"kam/internal/contracts/points/ai"
)

// content is one entry of a conversation as the API reads it: what the person or kam sent, or what the model wrote.
type content struct {
	Role  string `json:"role"`
	Parts []any  `json:"parts"`
}

// part is one piece of what the model wrote, as far as kam reads it.
type part struct {
	Text             string
	Thought          bool
	ThoughtSignature string
	FunctionCall     *functionCall
	ToolCall         *toolCall
	ToolResponse     *toolResponse
}

type functionCall struct {
	ID, Name string
	Args     json.RawMessage
}

// unsigned stands for the signature of a call that Gemini did not write, such as one of a chat that another
// provider began. Gemini refuses a call without a signature, and Google names this value to send instead.
const unsigned = "skip_thought_signature_validator"

func textPart(text string) map[string]any { return map[string]any{"text": text} }

// signature is the one Gemini gave a block. Only Gemini reads it, and it wants it back as it came.
func signature(b ai.Block) string {
	var own struct{ ThoughtSignature string }
	_ = json.Unmarshal(b.OwnFor(kind), &own) // A block of another provider has none.
	return own.ThoughtSignature
}

func signed(value map[string]any, signature string) map[string]any {
	if signature != "" {
		value["thoughtSignature"] = signature
	}
	return value
}

// contents turns a saved conversation into the API's. Thinking goes back only with Gemini's signature. A web lookup
// goes back as Gemini wrote it while the web is on, and as a note of what it did otherwise: Gemini refuses the lookups
// of a request that offers no web tool, and has not read those of another provider.
func contents(history []ai.Message, web bool) ([]content, error) {
	var out []content
	names := map[string]string{}
	for _, message := range history {
		blocks, err := ai.Unpack(message.Content)
		if err != nil {
			return nil, err
		}
		role := "user"
		if message.Role == "assistant" {
			role = "model"
		}
		var parts []any
		called := false
		for _, b := range blocks {
			own := b.OwnFor(kind)
			switch b.Kind {
			case ai.KindText:
				if from := signature(b); from != "" || strings.TrimSpace(b.Text) != "" {
					parts = append(parts, signed(textPart(b.Text), from))
				}
			case ai.KindThought:
				if from := signature(b); from != "" {
					parts = append(parts, map[string]any{"text": b.Text, "thought": true, "thoughtSignature": from})
				}
			case ai.KindCall:
				names[b.ID] = b.Name
				from := signature(b)
				// Gemini signs the first call of a reply, and checks only that one.
				if from == "" && !called {
					from = unsigned
				}
				called = true
				args := b.Input
				if len(args) == 0 {
					args = json.RawMessage(`{}`)
				}
				parts = append(parts, signed(map[string]any{"functionCall": map[string]any{"id": b.ID, "name": b.Name, "args": args}}, from))
			case ai.KindResult:
				parts = append(parts, result(b, names[b.ID]))
			case ai.KindSearch, ai.KindPage:
				switch {
				case web && lookedUp(own):
					parts = append(parts, own)
				case own == nil || !web:
					parts = append(parts, textPart(b.Note()))
				}
			case ai.KindOpaque:
				if own != nil && (web || !lookedUp(own)) {
					parts = append(parts, own)
				}
			}
		}
		switch {
		case len(parts) == 0:
		case len(out) > 0 && out[len(out)-1].Role == role:
			// The API wants the results of a reply's calls right after it, in one entry.
			out[len(out)-1].Parts = append(out[len(out)-1].Parts, parts...)
		default:
			out = append(out, content{Role: role, Parts: parts})
		}
	}
	return out, nil
}

// lookedUp reports whether a part of Gemini is a web lookup or what it found.
func lookedUp(own json.RawMessage) bool {
	var one part
	return own != nil && json.Unmarshal(own, &one) == nil && (one.ToolCall != nil || one.ToolResponse != nil)
}

// readable are the kinds of file that Gemini reads beside the result of a tool.
var readable = []string{"image/png", "image/jpeg", "image/webp", "application/pdf"}

// result is what a tool answered, with the images and PDFs it read beside its text. The answer refers to each file by
// a name of its own in the request, which is how Gemini finds it.
func result(b ai.Block, name string) map[string]any {
	// A result whose call was summarised away has no call to answer.
	if name == "" {
		return textPart(b.Text)
	}
	text, files, refs := b.Text, []any{}, map[string]any{}
	for i, one := range b.Attached {
		if !slices.Contains(readable, one.MediaType) {
			text += "\n[A file was here that this model can't read. Tell the person.]"
			continue
		}
		file := fmt.Sprintf("%s-file-%d", b.ID, i+1)
		files = append(files, map[string]any{"inlineData": map[string]any{"displayName": file, "mimeType": one.MediaType, "data": base64.StdEncoding.EncodeToString(one.Data)}})
		refs[fmt.Sprintf("file_%d", i+1)] = map[string]any{"$ref": file}
	}
	response := map[string]any{"result": text}
	if b.Failed {
		response = map[string]any{"error": text}
	}
	answer := map[string]any{"id": b.ID, "name": name, "response": response}
	if len(files) > 0 {
		answer["parts"] = files
		for name, ref := range refs {
			response[name] = ref
		}
	}
	return map[string]any{"functionResponse": answer}
}
