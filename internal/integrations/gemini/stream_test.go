package gemini

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"kam/internal/contracts/points/ai"
)

// google answers each request with the next answer, and keeps what was asked. An answer that starts with a status
// is refused with it.
type google struct {
	t       *testing.T
	answers []string
	paths   []string
	keys    []string
	bodies  []string
}

func (g *google) RoundTrip(req *http.Request) (*http.Response, error) {
	g.paths = append(g.paths, req.Method+" "+req.URL.RequestURI())
	g.keys = append(g.keys, req.Header.Get("x-goog-api-key"))
	body := ""
	if req.Body != nil {
		raw, _ := io.ReadAll(req.Body)
		body = string(raw)
	}
	g.bodies = append(g.bodies, body)
	if len(g.answers) == 0 {
		g.t.Fatalf("no answer left for %s", req.URL)
	}
	answer, status := g.answers[0], 200
	g.answers = g.answers[1:]
	if code, rest, ok := strings.Cut(answer, " "); ok && len(code) == 3 && code[0] >= '4' && code[0] <= '5' {
		status, answer = int(code[0]-'0')*100+int(code[1]-'0')*10+int(code[2]-'0'), rest
	}
	return &http.Response{StatusCode: status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(answer)), Request: req}, nil
}

func (g *google) settings(model string) ai.Settings {
	return ai.Settings{HTTP: &http.Client{Transport: g}, Key: "AIza-test-key-0000000000", Model: model}
}

func stream(chunks ...string) string {
	out := ""
	for _, chunk := range chunks {
		out += "data: " + chunk + "\r\n\r\n"
	}
	return out
}

// heard is what a chat passed on while it was written.
type heard struct {
	said, thought []string
	thinks        []bool
	steps         []string
}

func (h *heard) turn(turn ai.Turn) ai.Turn {
	turn.Said = func(text string) { h.said = append(h.said, text) }
	turn.Thought = func(text string) { h.thought = append(h.thought, text) }
	turn.Thinks = func(now bool) { h.thinks = append(h.thinks, now) }
	turn.Looked = func(step ai.Step, running bool) {
		state := "done"
		if running {
			state = "running"
		}
		if step.Failed {
			state = "failed"
		}
		h.steps = append(h.steps, state+": "+step.Text+" "+step.URL)
	}
	return turn
}

func hi() []ai.Message {
	return []ai.Message{{Role: "user", Content: ai.Pack(ai.TextBlock("Hi"))}}
}

func encoded(t *testing.T, value any) string {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// A reply arrives in pieces: a summary of the thinking, text over several parts, a signature alone at the end of the
// text, which stays a part of its own, and a call. Thinking counts as output and what a tool read as input.
func TestChatReadsAReplyInPieces(t *testing.T) {
	g := &google{t: t, answers: []string{stream(
		`{"candidates":[{"content":{"role":"model","parts":[{"text":"Which ","thought":true}]}}],"modelVersion":"gemini-helium","usageMetadata":{"promptTokenCount":10}}`,
		`{"candidates":[{"content":{"role":"model","parts":[{"text":"item?","thought":true}]}}]}`,
		`{"candidates":[{"content":{"role":"model","parts":[{"text":"Let me "}]}}]}`,
		`{"candidates":[{"content":{"role":"model","parts":[{"text":"look."},{"text":"","thoughtSignature":"sig-text"}]}}]}`,
		`{"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":"get_item","args":{"key":"A-1"},"id":"c1"},"thoughtSignature":"sig-call"},{"functionCall":{"name":"list_items","id":"c2"}}]},"finishReason":"STOP"}],`+
			`"modelVersion":"gemini-helium","usageMetadata":{"promptTokenCount":1000,"toolUsePromptTokenCount":50,"cachedContentTokenCount":300,"candidatesTokenCount":60,"thoughtsTokenCount":40,"totalTokenCount":1150}}`,
	)}}
	var h heard
	turn := h.turn(ai.Turn{Rules: "Be brief.", History: hi(), MaxTokens: 64_000, Effort: "high",
		Tools:  []ai.Tool{{Name: "get_item", Description: "Read an item.", Properties: map[string]any{"key": map[string]any{"type": "string"}}, Required: []string{"key"}}, {Name: "list_items", Description: "List items.", Properties: map[string]any{}}},
		Offers: []ai.Offer{{Name: "x_find", Description: "Find.", Schema: json.RawMessage(`{"type":"object","additionalProperties":false}`)}}})
	reply, err := (Provider{}).Chat(t.Context(), g.settings("gemini-helium"), turn)
	if err != nil {
		t.Fatal(err)
	}
	if g.paths[0] != "POST /v1beta/models/gemini-helium:streamGenerateContent?alt=sse" || g.keys[0] != "AIza-test-key-0000000000" {
		t.Errorf("asked %s with the key %q", g.paths[0], g.keys[0])
	}
	wantBody := `{"contents":[{"role":"user","parts":[{"text":"Hi"}]}],"generationConfig":{"maxOutputTokens":64000,"thinkingConfig":{"includeThoughts":true,"thinkingLevel":"high"}},` +
		`"systemInstruction":{"parts":[{"text":"Be brief."}]},"tools":[{"functionDeclarations":[` +
		`{"description":"Read an item.","name":"get_item","parametersJsonSchema":{"properties":{"key":{"type":"string"}},"required":["key"],"type":"object"}},` +
		`{"description":"List items.","name":"list_items","parametersJsonSchema":{"properties":{},"required":[],"type":"object"}},` +
		`{"description":"Find.","name":"x_find","parametersJsonSchema":{"type":"object","additionalProperties":false}}]}]}`
	if g.bodies[0] != wantBody {
		t.Errorf("sent %s\nwant %s", g.bodies[0], wantBody)
	}
	if got := strings.Join(h.said, "|"); got != "Let me |look." || strings.Join(h.thought, "|") != "Which |item?" || encoded(t, h.thinks) != "[true,false]" {
		t.Errorf("heard %q, thought %q, thinks %v", h.said, h.thought, h.thinks)
	}
	if reply.Text != "Let me look." || reply.Final != "Let me look." || reply.Model != "gemini-helium" || reply.Stop != "STOP" || reply.Full || reply.Paused {
		t.Errorf("reply: %+v", reply)
	}
	if encoded(t, reply.Calls) != `[{"ID":"c1","Name":"get_item","Input":{"key":"A-1"}},{"ID":"c2","Name":"list_items","Input":{}}]` {
		t.Errorf("calls: %s", encoded(t, reply.Calls))
	}
	if used := reply.Usage; used.Input != 1050 || used.Output != 100 || used.CacheRead != 300 || used.CacheWrite != 0 || used.Calls != nil {
		t.Errorf("usage: %+v", used)
	}
	wantContent := `[{"kind":"thought","text":"Which item?"},{"kind":"text","text":"Let me look."},{"kind":"opaque","own":{"provider":"gemini","data":{"text":"","thoughtSignature":"sig-text"}}},` +
		`{"kind":"call","id":"c1","name":"get_item","input":{"key":"A-1"},"own":{"provider":"gemini","data":{"thoughtSignature":"sig-call"}}},{"kind":"call","id":"c2","name":"list_items","input":{}}]`
	if string(reply.Content) != wantContent {
		t.Errorf("saved %s\nwant %s", reply.Content, wantContent)
	}
	// The reply goes back as Gemini wrote it, without the summary of its thinking.
	next := append(hi(), ai.Message{Role: "assistant", Content: reply.Content})
	wantNext := `[{"role":"user","parts":[{"text":"Hi"}]},{"role":"model","parts":[{"text":"Let me look."},{"text":"","thoughtSignature":"sig-text"},` +
		`{"functionCall":{"args":{"key":"A-1"},"id":"c1","name":"get_item"},"thoughtSignature":"sig-call"},{"functionCall":{"args":{},"id":"c2","name":"list_items"}}]}]`
	if got := sent(t, next, false); got != wantNext {
		t.Errorf("sent back %s\nwant %s", got, wantNext)
	}
}

// Gemini searches and reads pages on its side, beside kam's tools. Each lookup is shown while it runs and when it is
// done, saved with Gemini's own parts, and counted: a search by its queries, which is what Google bills.
func TestChatLooksOnTheWeb(t *testing.T) {
	search := `{"thoughtSignature":"s1","toolCall":{"toolType":"GOOGLE_SEARCH_WEB","args":{"queries":["kam docs","kam docs",""]},"id":"t1"}}`
	found := `{"thoughtSignature":"s2","toolResponse":{"toolType":"GOOGLE_SEARCH_WEB","response":{"search_suggestions":"x"},"id":"t1"}}`
	read := `{"toolCall":{"toolType":"URL_CONTEXT","args":{"urls":["https://a.example/x","https://b.example/y"]},"id":"t2"}}`
	pages := `{"toolResponse":{"toolType":"URL_CONTEXT","response":{"url_metadata":[{"retrieved_url":"https://a.example/x","url_retrieval_status":"URL_RETRIEVAL_STATUS_SUCCESS"},{"retrieved_url":"https://b.example/y","url_retrieval_status":"URL_RETRIEVAL_STATUS_ERROR"}]},"id":"t2"}}`
	g := &google{t: t, answers: []string{stream(
		`{"candidates":[{"content":{"parts":[{"text":"Looking."},`+search+`]}}]}`,
		`{"candidates":[{"content":{"parts":[`+found+`,`+read+`]}}]}`,
		`{"candidates":[{"content":{"parts":[`+pages+`,{"text":"Found it."}]},"finishReason":"STOP","groundingMetadata":{"groundingChunks":[{"web":{"uri":"https://vertexaisearch.cloud.google.com/r/1","title":"docs.example.com"}}]}}],`+
			`"usageMetadata":{"promptTokenCount":100,"candidatesTokenCount":20}}`,
	), stream(`{"candidates":[{"content":{"parts":[{"text":"Yes."}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":5,"candidatesTokenCount":1}}`)}}
	var h heard
	turn := h.turn(ai.Turn{History: hi(), MaxTokens: 1000, Web: ai.Web{On: true}, Last: true,
		Tools: []ai.Tool{{Name: "get_item", Description: "Read an item.", Properties: map[string]any{}}}})
	reply, err := (Provider{}).Chat(t.Context(), g.settings("gemini-helium"), turn)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(g.bodies[0], `"toolConfig":{"functionCallingConfig":{"mode":"NONE"},"includeServerSideToolInvocations":true}`) ||
		!strings.Contains(g.bodies[0], `{"googleSearch":{}},{"urlContext":{}}]`) || strings.Contains(g.bodies[0], "thinkingLevel") || strings.Contains(g.bodies[0], "systemInstruction") {
		t.Errorf("sent %s", g.bodies[0])
	}
	wantSteps := "running: Searched the web for “kam docs” |done: Searched the web for “kam docs” |running: Read https://a.example/x|running: Read https://b.example/y|done: Read https://a.example/x|failed: Read https://b.example/y"
	if got := strings.Join(h.steps, "|"); got != wantSteps {
		t.Errorf("steps %s\nwant  %s", got, wantSteps)
	}
	if reply.Text != "Looking.\n\nFound it." || reply.Final != "Found it." || reply.Read != len(found)+len(pages) {
		t.Errorf("text %q, final %q, read %d", reply.Text, reply.Final, reply.Read)
	}
	if encoded(t, reply.Usage.Calls) != `{"web_fetch":2,"web_search":1}` {
		t.Errorf("counted %s", encoded(t, reply.Usage.Calls))
	}
	want := `[{"kind":"text","text":"Looking."},{"kind":"search","id":"t1","query":"kam docs","found":[{"url":"https://vertexaisearch.cloud.google.com/r/1","title":"docs.example.com"}],"own":{"provider":"gemini","data":` + search + `}},` +
		`{"kind":"opaque","own":{"provider":"gemini","data":` + found + `}},{"kind":"page","id":"t2","url":"https://a.example/x","own":{"provider":"gemini","data":` + read + `}},` +
		`{"kind":"page","id":"t2-2","failed":true,"url":"https://b.example/y","own":{"provider":"gemini","data":{}}},{"kind":"opaque","own":{"provider":"gemini","data":` + pages + `}},{"kind":"text","text":"Found it."}]`
	if string(reply.Content) != want {
		t.Errorf("saved %s\nwant  %s", reply.Content, want)
	}
	other := toolResponse{}
	if err := json.Unmarshal([]byte(`{"response":{"urlMetadata":[{"retrievedUrl":"https://b.example/y","urlRetrievalStatus":"URL_RETRIEVAL_STATUS_UNSAFE"}]}}`), &other); err != nil || !other.failed("https://b.example/y") || other.failed("https://a.example/x") {
		t.Errorf("the other spelling of a page that failed: %+v, %v", other, err)
	}

	// A turn limited to some websites gets no web tools, since Gemini cannot limit them, and the lookups of before as notes.
	turn.History = append(hi(), ai.Message{Role: "assistant", Content: reply.Content}, ai.Message{Role: "user", Content: ai.Pack(ai.TextBlock("Sure?"))})
	turn.Web.Sites, turn.Last = []string{"docs.example.com"}, false
	if _, err := (Provider{}).Chat(t.Context(), g.settings("gemini-helium"), turn); err != nil {
		t.Fatal(err)
	}
	for _, not := range []string{"googleSearch", "urlContext", "includeServerSideToolInvocations", "toolCall", "toolResponse", "functionCallingConfig"} {
		if strings.Contains(g.bodies[1], not) {
			t.Errorf("a turn limited to websites sent %s: %s", not, g.bodies[1])
		}
	}
	if !strings.Contains(g.bodies[1], `{"text":"(Searched the web for “kam docs”)"},{"text":"(Read https://a.example/x)"},{"text":"(Read https://b.example/y)"}`) {
		t.Errorf("the lookups are not notes: %s", g.bodies[1])
	}
}

// How a reply ends decides what kam does next: go on after the limit with what was said, tell the person it was
// declined, or try again.
func TestChatEndings(t *testing.T) {
	said := `{"candidates":[{"content":{"parts":[{"text":"So far"}]}}],"usageMetadata":{"promptTokenCount":7,"candidatesTokenCount":3}}`
	end := func(reason string) string {
		return `{"candidates":[{"content":{"parts":[{"functionCall":{"name":"get_item","args":{},"id":"c1"}}]},"finishReason":"` + reason + `"}],"usageMetadata":{"promptTokenCount":7,"candidatesTokenCount":9}}`
	}
	for name, test := range map[string]struct {
		answer  string
		want    error
		full    bool
		content string
		output  int64
	}{
		"the limit":         {stream(said, end("MAX_TOKENS")), ai.ErrCutOff, true, `[{"kind":"text","text":"So far"}]`, 9},
		"only thinking":     {stream(`{"candidates":[{"content":{"parts":[{"text":"Hm","thought":true}]},"finishReason":"MAX_TOKENS"}]}`), ai.ErrCutOff, true, ``, 1},
		"safety":            {stream(said, end("SAFETY")), ai.ErrDeclined, false, ``, 9},
		"recitation":        {stream(said, end("RECITATION")), ai.ErrDeclined, false, ``, 9},
		"a blocked prompt":  {stream(`{"promptFeedback":{"blockReason":"PROHIBITED_CONTENT"},"usageMetadata":{"promptTokenCount":7}}`), ai.ErrDeclined, false, ``, 0},
		"a malformed call":  {stream(said, end("MALFORMED_FUNCTION_CALL")), ai.ErrCutOff, false, ``, 9},
		"nothing":           {stream(`{"candidates":[{"content":{},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":7}}`), ai.ErrNothing, false, ``, 0},
		"a stream cut off":  {stream(said), errEarly, false, ``, 3},
		"no stream at all":  {"", errEarly, false, ``, 1},
		"an error halfway":  {stream(said, `{"error":{"code":503,"message":"The model is overloaded.","status":"UNAVAILABLE"}}`), nil, false, ``, 3},
		"a call that is no": {stream(`{"candidates":[{"content":{"parts":[{"functionCall":{"name":"get_item","args":[1],"id":"c1"}}]},"finishReason":"STOP"}]}`), ai.ErrCutOff, false, ``, 1},
	} {
		g := &google{t: t, answers: []string{test.answer}}
		var h heard
		reply, err := (Provider{}).Chat(t.Context(), g.settings("gemini-helium"), h.turn(ai.Turn{History: hi(), MaxTokens: 1000}))
		if test.want != nil && !errors.Is(err, test.want) || err == nil {
			t.Errorf("%s: ended with %v, not %v", name, err, test.want)
		}
		if reply.Full != test.full || string(reply.Content) != test.content || len(reply.Calls) != 0 || reply.Usage.Output != test.output {
			t.Errorf("%s: full %v, saved %s, calls %v, output %d", name, reply.Full, reply.Content, reply.Calls, reply.Usage.Output)
		}
		if name == "an error halfway" && (ai.Failure(err) != "down" || ai.Explain(err).Error() != "The model is overloaded. (status 503)" || reply.Text != "So far") {
			t.Errorf("%s: failure %q, explained %v, text %q", name, ai.Failure(err), ai.Explain(err), reply.Text)
		}
	}
}

// Google's refusals become the failures kam knows: a wrong key (which Google answers with 400), no balance, a
// limit reached, a model it does not have, and a prompt that is too long.
func TestRefusals(t *testing.T) {
	wrongKey := `400 {"error":{"code":400,"message":"API key not valid. Please pass a valid API key.","status":"INVALID_ARGUMENT","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"API_KEY_INVALID","domain":"googleapis.com"}]}}`
	for name, test := range map[string]struct {
		answer, failure string
		key, long       bool
	}{
		"a wrong key":         {wrongKey, "key", true, false},
		"a blocked key":       {`403 {"error":{"code":403,"message":"Your API key was reported as leaked.","status":"PERMISSION_DENIED"}}`, "key", true, false},
		"no credits":          {`402 {"error":{"code":402,"message":"Your Prepay credit balance is depleted.","status":"RESOURCE_EXHAUSTED"}}`, "balance", false, false},
		"a limit":             {`429 {"error":{"code":429,"message":"You exceeded your current quota.","status":"RESOURCE_EXHAUSTED"}}`, "busy", false, false},
		"no such model":       {`404 {"error":{"code":404,"message":"models/gemini-9 is not found.","status":"NOT_FOUND"}}`, "model", false, false},
		"overloaded":          {`503 {"error":{"code":503,"message":"The model is overloaded.","status":"UNAVAILABLE"}}`, "down", false, false},
		"too long":            {`400 {"error":{"code":400,"message":"The input token count (1200000) exceeds the maximum number of tokens allowed (1048576).","status":"INVALID_ARGUMENT"}}`, "", false, true},
		"too long, its table": {`500 {"error":{"code":500,"message":"Your input context is too long.","status":"INTERNAL"}}`, "down", false, true},
		"a bad request":       {`400 {"error":{"code":400,"message":"Invalid JSON payload.","status":"INVALID_ARGUMENT"}}`, "", false, false},
	} {
		g := &google{t: t, answers: []string{test.answer, test.answer}}
		var h heard
		reply, chat := (Provider{}).Chat(t.Context(), g.settings("gemini-9"), h.turn(ai.Turn{History: hi(), MaxTokens: 1000}))
		answer, complete := (Provider{}).Complete(t.Context(), g.settings("gemini-9"), ai.Request{Prompt: "Hi", MaxTokens: 100})
		for _, err := range []error{chat, complete} {
			if ai.Failure(err) != test.failure || errors.Is(err, ai.ErrKey) != test.key || ai.TooLong(err) != test.long || err == nil {
				t.Errorf("%s: %v is the failure %q, key %v, too long %v", name, err, ai.Failure(err), errors.Is(err, ai.ErrKey), ai.TooLong(err))
			}
		}
		if reply.Usage.Tokens() != 0 || answer.Usage.Tokens() != 0 {
			t.Errorf("%s: a refused call reported usage", name)
		}
	}
}
