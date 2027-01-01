package ai

import (
	"bytes"
	"encoding/json"
	"slices"
)

// Message is one entry of a conversation. Its content is a list of kam's Blocks, the same for every provider, so a
// chat can go on with any of them; each provider maps them to its own API.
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
	// CompactAt is how many tokens a conversation on the model may hold before it is worth summarising: below a
	// step in its price, and no more than is worth reading again with every question.
	CompactAt *int32 `json:"compactAt,omitempty"`
	// EffortLevels is nil when not known and empty when the model has none.
	EffortLevels []string `json:"effortLevels,omitempty"`
	Tools        *bool    `json:"tools,omitempty"`
	Vision       *bool    `json:"vision,omitempty"`
	// Reads are the files that the model can be shown. Without any it is shown text only.
	Reads           []ReadableFiles `json:"reads,omitempty"`
	InputPrice      *float64        `json:"inputPrice,omitempty"`
	OutputPrice     *float64        `json:"outputPrice,omitempty"`
	CacheReadPrice  *float64        `json:"cacheReadPrice,omitempty"`
	CacheWritePrice *float64        `json:"cacheWritePrice,omitempty"`
	PriceTiers      []PriceTier     `json:"priceTiers,omitempty"`
	// BuiltinTools are the tools the provider runs itself, such as WebSearch. Nil is not known.
	BuiltinTools []BuiltinTool `json:"builtinTools,omitempty"`
}

// ReadableFiles are the media types of files that a model reads, with the limits its provider states. A limit of 0 is
// one the provider does not state.
type ReadableFiles struct {
	Types []string `json:"types"`
	// MaxSize is in bytes of the file as it is stored, before any encoding.
	MaxSize int64 `json:"maxSize,omitempty"`
	// MaxPages only means something for PDFs.
	MaxPages int `json:"maxPages,omitempty"`
}

// FindReadable is the entry of reads that has a media type. It is false when the model can't read that type.
func FindReadable(reads []ReadableFiles, mediaType string) (ReadableFiles, bool) {
	for _, one := range reads {
		if slices.Contains(one.Types, mediaType) {
			return one, true
		}
	}
	return ReadableFiles{}, false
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
		panic("ai: a provider's default models cannot be read: " + err.Error())
	}
	return list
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
	// Session is another session of the person that the step read.
	Session string `json:"session,omitempty"`
	// Web marks a lookup on the web, whose pages may hold misleading instructions.
	Web bool `json:"web,omitempty"`
	// Choices are the answers Pilot offered the person to its question, which the surface shows as buttons.
	Choices []string `json:"choices,omitempty"`
	// Sub is the sub session the step started, and Subs are the collectors it sent, by their session IDs.
	Sub  string   `json:"sub,omitempty"`
	Subs []string `json:"subs,omitempty"`
	// Advice is what the step asked the advisor and what it answered.
	Advice *Advice `json:"advice,omitempty"`
}

// Advice is one question to the advisor with its answer, which is empty until it has answered.
type Advice struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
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
