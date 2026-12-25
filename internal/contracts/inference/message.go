package inference

import (
	"bytes"
	"encoding/json"
	"strings"
)

// Message is one entry of a conversation. Its content is a list of typed blocks (text, tool_use, tool_result and the
// web blocks below), the same for every provider, so a chat can go on with any of them; each provider maps them to
// its own API.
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

// ModelInfo is what is known of a model. A limit, an ability or a price that is nil is unknown, which is not the same
// as none. Prices are US dollars per million tokens.
type ModelInfo struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	ContextWindow   *int32 `json:"contextWindow,omitempty"`
	MaxInputTokens  *int32 `json:"maxInputTokens,omitempty"`
	MaxOutputTokens *int32 `json:"maxOutputTokens,omitempty"`
	// EffortLevels is nil when not known and empty when the model has none.
	EffortLevels    []string    `json:"effortLevels,omitempty"`
	Tools           *bool       `json:"tools,omitempty"`
	Vision          *bool       `json:"vision,omitempty"`
	InputPrice      *float64    `json:"inputPrice,omitempty"`
	OutputPrice     *float64    `json:"outputPrice,omitempty"`
	CacheReadPrice  *float64    `json:"cacheReadPrice,omitempty"`
	CacheWritePrice *float64    `json:"cacheWritePrice,omitempty"`
	PriceTiers      []PriceTier `json:"priceTiers,omitempty"`
	// BuiltinTools are the tools the provider runs itself, such as WebSearch. Nil is not known.
	BuiltinTools []BuiltinTool `json:"builtinTools,omitempty"`
}

// BuiltinTool is a tool a provider runs on its side, with what each call costs on top of the tokens. A price that is
// nil is none: the provider counts only the tokens of what the tool read.
type BuiltinTool struct {
	Name string `json:"name"`
	// In US dollars for 1,000 calls.
	PricePer1kCalls *float64 `json:"pricePer1kCalls,omitempty"`
}

// PriceTier is what a prompt of at least so many tokens costs instead.
type PriceTier struct {
	MinPromptTokens int32    `json:"minPromptTokens"`
	Input           float64  `json:"input"`
	Output          float64  `json:"output"`
	CacheRead       *float64 `json:"cacheRead,omitempty"`
	CacheWrite      *float64 `json:"cacheWrite,omitempty"`
}

// ReadDefaults reads the list of models a provider ships with, from the file in its own folder.
func ReadDefaults(file []byte) []ModelInfo {
	var list []ModelInfo
	// A misspelled field must fail, or its value would be lost without a word.
	read := json.NewDecoder(bytes.NewReader(file))
	read.DisallowUnknownFields()
	if err := read.Decode(&list); err != nil {
		panic("inference: a provider's default models cannot be read: " + err.Error())
	}
	return list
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

func PackParts(parts ...Part) json.RawMessage {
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
	// Web marks a lookup on the web, whose pages may hold misleading instructions.
	Web bool `json:"web,omitempty"`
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
		return Step{ID: b.ID, Text: "Searched the web for “" + string(query) + "”", Failed: result != nil && result.Type != "", Web: true}
	}
	address := b.Input.URL
	step := Step{ID: b.ID, Text: "Read", Web: true}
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

// Note says in a few words what a lookup on the web did. A provider sends back only the web lookups it ran itself,
// and those of another provider as this note, so that a chat can go on with any of them.
func (b WebBlock) Note() string {
	if b.Name == WebFetch {
		return "(Read " + b.Input.URL + ")"
	}
	return "(Searched the web for “" + b.Input.Query + "”)"
}

func (b WebBlock) OnWeb() bool {
	return b.Type == "server_tool_use" && (b.Name == WebFetch || b.Name == WebSearch)
}

// Search results are a list, and only an error has a type.
func AnswersWeb(kind string) bool {
	return kind == "web_fetch_tool_result" || kind == "web_search_tool_result"
}
