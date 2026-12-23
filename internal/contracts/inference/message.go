package inference

import (
	"encoding/json"
	"strings"
)

// Message is one entry of a conversation, exactly as sent to or returned by the model. Conversations are kept in
// Claude's format, so a chat can go on with any provider.
type Message struct {
	Role    string
	Content json.RawMessage
}

type Call struct {
	ID    string
	Name  string
	Input json.RawMessage
}

type Reply struct {
	Content json.RawMessage
	// Text is what the person read, also when the reply ended early. Its spaces stay, because another reply can go on
	// in the middle of a sentence.
	Text string
	// Final leaves out what was said before the last web page was read.
	Final string
	// Paused means that the model has more to do and only needs to be asked again.
	Paused bool
	// Full means that it reached MaxTokens. Content then holds what can be sent back so that the model goes on from
	// there, or nothing when it only thought or was writing a call.
	Full bool
	// Stop is why the model ended, in the provider's own words. It is for the log, also when the reply ended early.
	Stop  string
	Read  int
	Calls []Call
	Model string
	Usage Usage
}

type Request struct {
	System, Prompt string
	Effort         string
	MaxTokens      int64
	Schema         map[string]any
}

type Answer struct {
	Text, Model string
	Usage       Usage
}

type ModelInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Part struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   string          `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
}

func Pack(parts ...Part) json.RawMessage {
	raw, err := json.Marshal(parts)
	if err != nil {
		panic(err) // Strings always encode.
	}
	return raw
}

type Step struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Item   string `json:"item,omitempty"`
	Page   string `json:"page,omitempty"`
	Title  string `json:"title,omitempty"`
	URL    string `json:"url,omitempty"`
	Failed bool   `json:"failed,omitempty"`
	// Suggests marks a step whose result is a card with suggestions.
	Suggests   bool   `json:"suggests,omitempty"`
	Repository string `json:"repository,omitempty"`
}

// The tools with which a model reads the web on its side, and the limits for one call. A page takes about this many
// tokens at most, and the results of a search are much shorter.
const (
	WebFetch        = "web_fetch"
	WebSearch       = "web_search"
	WebPages        = 3
	WebPageTokens   = 10_000
	WebSearches     = 3
	WebResultTokens = 5_000
)

type WebBlock struct {
	Type, ID, Name string
	Input          struct{ URL, Query string }
	ToolUseID      string `json:"tool_use_id"`
	Content        json.RawMessage
}

type WebResult struct {
	Type    string
	Content struct{ Title string }
}

func (b WebBlock) Step(result *WebResult) Step {
	if b.Name == WebSearch {
		query := []rune(b.Input.Query)
		if len(query) > 80 {
			query = append(query[:80], '…')
		}
		return Step{ID: b.ID, Text: "Searched the web for “" + string(query) + "”", Failed: result != nil && result.Type != ""}
	}
	address := b.Input.URL
	step := Step{ID: b.ID, Text: "Read"}
	// Anything else would be a link that runs something.
	if strings.HasPrefix(address, "https://") || strings.HasPrefix(address, "http://") {
		step.URL = address
	} else {
		step.Text = "Tried to read a web page"
	}
	if result != nil {
		step.Failed = result.Type != "web_fetch_result"
		step.Title = result.Content.Title
	}
	return step
}

func (b WebBlock) OnWeb() bool {
	return b.Type == "server_tool_use" && (b.Name == WebFetch || b.Name == WebSearch)
}

// Search results are a list, and only an error has a type.
func AnswersWeb(kind string) bool {
	return kind == "web_fetch_tool_result" || kind == "web_search_tool_result"
}
