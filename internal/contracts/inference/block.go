package inference

import (
	"encoding/json"
	"strings"
)

// Block is one piece of a message, in kam's own format. A chat is saved in it, so that it can go on with any
// provider; each provider maps it to its own API and back.
type Block struct {
	Kind string `json:"kind"`
	// Text is what a text, a thought or a result says.
	Text string `json:"text,omitempty"`
	// ID ties a call to its result, and names a lookup on the web.
	ID string `json:"id,omitempty"`
	// Name and Input are the tool a call asks for, and what it gives it.
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`
	// Failed marks a result, a search or a page that did not work.
	Failed bool   `json:"failed,omitempty"`
	Query  string `json:"query,omitempty"`
	URL    string `json:"url,omitempty"`
	// Title is that of a page that was read, or the name of a file.
	Title string  `json:"title,omitempty"`
	Found []Found `json:"found,omitempty"`
	// Pending marks a lookup on the web that has not answered yet.
	Pending bool `json:"pending,omitempty"`
	// Attached are the files and images that a result shows beside its text. They are sent once and never saved.
	Attached  []Block `json:"attached,omitempty"`
	MediaType string  `json:"mediaType,omitempty"`
	Data      []byte  `json:"data,omitempty"`
	Own       *Own    `json:"own,omitempty"`
}

// The kinds of a Block.
const (
	KindText    = "text"
	KindThought = "thought"
	// A call asks for a tool that kam runs, and its result is what the tool answered.
	KindCall   = "call"
	KindResult = "result"
	// A search and a page are lookups on the web that the provider ran itself.
	KindSearch = "search"
	KindPage   = "page"
	KindFile   = "file"
	KindImage  = "image"
	// An opaque block is one of a provider that means nothing to kam.
	KindOpaque = "opaque"
)

// Found is a page that a web search found.
type Found struct {
	URL   string `json:"url"`
	Title string `json:"title,omitempty"`
}

// Own is what only the provider that wrote a block reads, such as a signature or encrypted search results. Core keeps
// it and never reads it.
type Own struct {
	Provider string          `json:"provider"`
	Data     json.RawMessage `json:"data"`
}

// OwnFor is the provider's own data of the block, for that provider only.
func (b Block) OwnFor(provider string) json.RawMessage {
	if b.Own == nil || b.Own.Provider != provider {
		return nil
	}
	return b.Own.Data
}

func Pack(blocks ...Block) json.RawMessage {
	raw, err := json.Marshal(blocks)
	if err != nil {
		panic(err) // Strings and bytes always encode.
	}
	return raw
}

func Unpack(content json.RawMessage) ([]Block, error) {
	var blocks []Block
	err := json.Unmarshal(content, &blocks)
	return blocks, err
}

// Texts joins what the text blocks say, each after the one before.
func Texts(blocks []Block, between string) string {
	var said []string
	for _, b := range blocks {
		if b.Kind == KindText {
			said = append(said, b.Text)
		}
	}
	return strings.Join(said, between)
}

// Step is how a lookup on the web is shown.
func (b Block) Step() Step {
	if b.Kind == KindSearch {
		query := []rune(b.Query)
		if len(query) > 80 {
			query = append(query[:80], '…')
		}
		return Step{ID: b.ID, Text: "Searched the web for “" + string(query) + "”", Failed: b.Failed, Web: true}
	}
	step := Step{ID: b.ID, Text: "Read", Title: b.Title, Failed: b.Failed, Web: true}
	// Anything else would be a link that runs something.
	if strings.HasPrefix(b.URL, "https://") || strings.HasPrefix(b.URL, "http://") {
		step.URL = b.URL
	} else {
		step.Text = "Tried to read a web page"
	}
	return step
}

// Note says in a few words what a lookup on the web did. A provider sends back only the web lookups it ran itself,
// and those of another provider as this note, so that a chat can go on with any of them.
func (b Block) Note() string {
	if b.Kind == KindPage {
		return "(Read " + b.URL + ")"
	}
	return "(Searched the web for “" + b.Query + "”)"
}

// OnWeb reports whether the block is a lookup on the web.
func (b Block) OnWeb() bool { return b.Kind == KindSearch || b.Kind == KindPage }
