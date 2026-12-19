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

// Call is a tool request from the model.
type Call struct {
	ID    string
	Name  string
	Input json.RawMessage
}

type Reply struct {
	Content json.RawMessage
	// Text is what the person read, also when the reply ended early.
	Text string
	// Final leaves out what was said before the last web page was read.
	Final string
	// Paused means that the model has more to do and only needs to be asked again.
	Paused bool
	// Read is how much text came from web pages.
	Read  int
	Calls []Call
	Model string
	Usage Usage
}

type Request struct {
	System, Prompt string
	Effort         string
	MaxTokens      int64
	// Schema is the JSON shape the answer must have.
	Schema map[string]any
}

type Answer struct {
	Text, Model string
	Usage       Usage
}

type ModelInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Part is one content block of a message.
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

// Pack makes the content of a message.
func Pack(parts ...Part) json.RawMessage {
	raw, err := json.Marshal(parts)
	if err != nil {
		panic(err) // Strings always encode.
	}
	return raw
}

// Step tells the person what Pilot looked up. Item and Page are the sources to link to.
type Step struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Item   string `json:"item,omitempty"`
	Page   string `json:"page,omitempty"`
	Title  string `json:"title,omitempty"`
	URL    string `json:"url,omitempty"`
	Failed bool   `json:"failed,omitempty"`
	// Suggests marks a step whose result is a card with suggestions.
	Suggests bool `json:"suggests,omitempty"`
	// Repository is the code repository that the step read, so the chat can show every one (ATL-230).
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

// WebBlock is a block of a message that asks for something on the web or brings it.
type WebBlock struct {
	Type, ID, Name string
	Input          struct{ URL, Query string }
	ToolUseID      string `json:"tool_use_id"`
	Content        json.RawMessage
}

// WebResult is what came back for one block that asked.
type WebResult struct {
	Type    string
	Content struct{ Title string }
}

// Step is what the person sees of a block that asked, with its result when there is one.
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

// OnWeb tells whether a block asks for something on the web.
func (b WebBlock) OnWeb() bool {
	return b.Type == "server_tool_use" && (b.Name == WebFetch || b.Name == WebSearch)
}

// AnswersWeb tells whether a block brings what was asked for. Search results are a list, and only an error has a type.
func AnswersWeb(kind string) bool {
	return kind == "web_fetch_tool_result" || kind == "web_search_tool_result"
}
