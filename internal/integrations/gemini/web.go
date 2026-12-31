package gemini

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"kam/internal/contracts/points/ai"
)

// toolCall is a web lookup that Gemini ran on its side, and toolResponse what it found. Both go back as they came.
type toolCall struct {
	ID, ToolType string
	Args         struct{ Queries, URLs []string }
}

type toolResponse struct {
	ID, ToolType string
	Response     struct {
		Pages      []retrieved `json:"url_metadata"`
		PagesCamel []retrieved `json:"urlMetadata"`
	}
}

// retrieved is how reading one page went. Google's documents write these names in both ways.
type retrieved struct {
	URL         string `json:"retrieved_url"`
	Status      string `json:"url_retrieval_status"`
	URLCamel    string `json:"retrievedUrl"`
	StatusCamel string `json:"urlRetrievalStatus"`
}

// failed reports whether Gemini says that it could not read the page.
func (r toolResponse) failed(address string) bool {
	for _, got := range append(r.Response.Pages, r.Response.PagesCamel...) {
		if got.URL+got.URLCamel == address && got.Status+got.StatusCamel != "URL_RETRIEVAL_STATUS_SUCCESS" {
			return true
		}
	}
	return false
}

func (c toolCall) searches() bool { return strings.HasPrefix(c.ToolType, "GOOGLE_SEARCH") }
func (c toolCall) reads() bool    { return c.ToolType == "URL_CONTEXT" }

// queries are the searches of a call that Google bills: each one once, and none that is empty.
func (c toolCall) queries() []string {
	var asked []string
	for _, query := range c.Args.Queries {
		if query = strings.TrimSpace(query); query != "" && !slices.Contains(asked, query) {
			asked = append(asked, query)
		}
	}
	return asked
}

// webTools are the tools Gemini runs itself. It cannot limit them to websites, so a turn limited to some gets
// none: the model then answers without the web rather than read any site.
func webTools(web ai.Web) []any {
	if !web.On || len(web.Sites) > 0 {
		return nil
	}
	return []any{map[string]any{"googleSearch": map[string]any{}}, map[string]any{"urlContext": map[string]any{}}}
}

// lookups are the blocks of one web lookup: a search, or each page it read. The first one holds Gemini's own part,
// which goes back once; a further page is marked as Gemini's, so that it is not told of it twice.
func lookups(call toolCall, answer *toolResponse, raw json.RawMessage) []ai.Block {
	own := &ai.Own{Provider: kind, Data: raw}
	if call.searches() {
		return []ai.Block{{Kind: ai.KindSearch, ID: call.ID, Query: strings.Join(call.queries(), "; "), Own: own}}
	}
	var pages []ai.Block
	for i, address := range call.Args.URLs {
		page := ai.Block{Kind: ai.KindPage, ID: call.ID, URL: address, Own: own}
		if i > 0 {
			page.ID, page.Own = call.ID+"-"+strconv.Itoa(i+1), &ai.Own{Provider: kind, Data: json.RawMessage(`{}`)}
		}
		page.Failed = answer != nil && answer.failed(address)
		pages = append(pages, page)
	}
	return pages
}
