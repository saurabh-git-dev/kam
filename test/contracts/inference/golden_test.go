// Package golden holds every request that each AI provider sends, and what Pilot reads from the answers.
package golden

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"kam/internal/contracts/points/ai"
	"kam/internal/core/pilot/engine"
	"kam/internal/integrations/all"
)

// The golden files hold every request that each provider sends and what Pilot reads from the answers. Moving a
// provider must not change a byte of them. KAM_UPDATE_GOLDEN=1 writes them again.

type goldenTransport struct {
	t       *testing.T
	log     strings.Builder
	answers []string
}

func (g *goldenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var body []byte
	if req.Body != nil {
		body, _ = io.ReadAll(req.Body)
	}
	fmt.Fprintf(&g.log, "%s %s\n", req.Method, req.URL)
	var names []string
	for name := range req.Header {
		if !strings.HasPrefix(name, "X-Stainless") && name != "User-Agent" && name != "Idempotency-Key" {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	for _, name := range names {
		fmt.Fprintf(&g.log, "%s: %s\n", name, strings.Join(req.Header[name], ", "))
	}
	if len(body) > 0 {
		var pretty bytes.Buffer
		if json.Indent(&pretty, body, "", "  ") == nil {
			body = pretty.Bytes()
		}
		fmt.Fprintf(&g.log, "\n%s\n", body)
	}
	g.log.WriteString("\n")
	if len(g.answers) == 0 {
		g.t.Fatalf("no answer left for %s %s", req.Method, req.URL)
	}
	answer := g.answers[0]
	g.answers = g.answers[1:]
	status, kind := 200, "application/json"
	if code, rest, ok := strings.Cut(answer, " "); ok && len(code) == 3 && code[0] >= '1' && code[0] <= '5' {
		fmt.Sscan(code, &status)
		answer = rest
	}
	if strings.HasPrefix(answer, "event:") || strings.HasPrefix(answer, "data:") {
		kind = "text/event-stream"
	}
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {kind}, "Request-Id": {"req_golden"}},
		Body: io.NopCloser(strings.NewReader(answer)), Request: req}, nil
}

var randomCall = regexp.MustCompile(`call_[0-9a-f]{32}`)

func init() { all.MustRegister() }

func settings(one engine.Provider, client *http.Client) ai.Settings {
	return ai.Settings{HTTP: client, Key: one.Key, Model: one.Model}
}

func model(one engine.Provider) ai.Model {
	found, _ := ai.Lookup(one.Kind)
	return found
}

func golden(t *testing.T, name string, g *goldenTransport, results ...any) {
	t.Helper()
	for _, result := range results {
		if err, ok := result.(error); ok || result == nil {
			fmt.Fprintf(&g.log, "error: %v\n", err)
			continue
		}
		raw, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&g.log, "result: %s\n", raw)
	}
	path := filepath.Join("testdata", "golden", name+".txt")
	// Calls of the Chat Completions format get a random ID.
	got := randomCall.ReplaceAllString(g.log.String(), "call_random")
	if os.Getenv("KAM_UPDATE_GOLDEN") == "1" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Errorf("%s changed. Run with KAM_UPDATE_GOLDEN=1 and read the diff.\n%s", name, got)
	}
}

func claudeStream(stop string, blocks ...string) string {
	var out strings.Builder
	event := func(name, data string) { fmt.Fprintf(&out, "event: %s\ndata: %s\n\n", name, data) }
	event("message_start", `{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"usage":{"input_tokens":1000,"output_tokens":1,"cache_creation_input_tokens":200,"cache_read_input_tokens":300}}}`)
	for i := 0; i < len(blocks); i += 2 {
		index := i / 2
		event("content_block_start", fmt.Sprintf(`{"type":"content_block_start","index":%d,"content_block":%s}`, index, blocks[i]))
		if blocks[i+1] != "" {
			event("content_block_delta", fmt.Sprintf(`{"type":"content_block_delta","index":%d,"delta":%s}`, index, blocks[i+1]))
		}
		event("content_block_stop", fmt.Sprintf(`{"type":"content_block_stop","index":%d}`, index))
	}
	event("message_delta", fmt.Sprintf(`{"type":"message_delta","delta":{"stop_reason":%q,"stop_sequence":null},"usage":{"output_tokens":100,"server_tool_use":{"web_search_requests":1}}}`, stop))
	event("message_stop", `{"type":"message_stop"}`)
	return out.String()
}

func chunks(list ...string) string {
	out := ": waiting\n\n"
	for _, chunk := range list {
		out += "data: " + chunk + "\n\n"
	}
	return out + "data: [DONE]\n\n"
}

var goldenHistory = []engine.Message{
	{Role: "user", Content: json.RawMessage(`[{"kind":"text","text":"<context>today</context>"},{"kind":"text","text":"What is TST-1?"}]`)},
	{Role: "assistant", Content: json.RawMessage(`[{"kind":"thought","own":{"provider":"anthropic","data":{"signature":"sig"}}},{"kind":"text","text":"Looking."},{"kind":"call","id":"toolu_1","name":"get_item","input":{"key":"TST-1"}}]`)},
	{Role: "user", Content: json.RawMessage(`[{"kind":"result","id":"toolu_1","text":"TST-1: Start"}]`)},
	{Role: "assistant", Content: json.RawMessage(`[{"kind":"page","id":"srvtoolu_1","url":"https://docs.example.com/a","title":"Docs","own":{"provider":"anthropic","data":{"type":"server_tool_use","id":"srvtoolu_1","name":"web_fetch","input":{"url":"https://docs.example.com/a"}}}},{"kind":"opaque","own":{"provider":"anthropic","data":{"type":"web_fetch_tool_result","tool_use_id":"srvtoolu_1","content":{"type":"web_fetch_result","url":"https://docs.example.com/a","content":{"type":"document","source":{"type":"text","media_type":"text/plain","data":"A"},"title":"Docs"}}}}},{"kind":"text","text":"It is started."}]`)},
	{Role: "user", Content: json.RawMessage(`[{"kind":"text","text":"And now?"}]`)},
}

var goldenOffers = []engine.Offer{{Name: engine.OfferPrefix + "tickets_find", From: "Tickets", About: "Find a ticket.",
	Schema: json.RawMessage(`{"type":"object","properties":{"query":{"type":"string"}},"required":["query"],"additionalProperties":false}`)}}

func goldenRequest() engine.Request {
	return engine.Request{System: "Summarize.", Prompt: "Text", Effort: "low", MaxTokens: 500,
		Schema: map[string]any{"type": "object", "properties": map[string]any{"summary": map[string]any{"type": "string"}}, "required": []string{"summary"}, "additionalProperties": false}}
}

func TestGoldenClaude(t *testing.T) {
	g := &goldenTransport{t: t, answers: []string{
		claudeStream("tool_use",
			`{"type":"thinking","thinking":"","signature":"sig2"}`, `{"type":"thinking_delta","thinking":"Which item?"}`,
			`{"type":"text","text":""}`, `{"type":"text_delta","text":"Let me look."}`,
			`{"type":"server_tool_use","id":"srvtoolu_2","name":"web_search","input":{}}`, `{"type":"input_json_delta","partial_json":"{\"query\":\"kam docs\"}"}`,
			`{"type":"web_search_tool_result","tool_use_id":"srvtoolu_2","content":[{"type":"web_search_result","url":"https://docs.example.com","title":"Docs","encrypted_content":"x","page_age":null}]}`, ``,
			`{"type":"text","text":""}`, `{"type":"text_delta","text":"Found it."}`,
			`{"type":"tool_use","id":"toolu_2","name":"get_item","input":{}}`, `{"type":"input_json_delta","partial_json":"{\"key\":\"TST-2\"}"}`),
		claudeStream("end_turn", `{"type":"text","text":""}`, `{"type":"text_delta","text":"Done."}`),
		`{"id":"msg_2","type":"message","role":"assistant","model":"claude-opus-5-5","content":[{"type":"text","text":"{\"summary\":\"S\"}"}],"stop_reason":"end_turn","usage":{"input_tokens":50,"output_tokens":10}}`,
		`{"id":"claude-opus-5-5","type":"model"}`,
		`401 {"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`,
	}}
	var heard []string
	var steps []engine.Step
	var thought []bool
	p := engine.Providers{HTTP: &http.Client{Transport: g}, List: []engine.Provider{{Kind: "anthropic", Key: "sk-ant-golden", Effort: "high", MaxOutput: 64_000}}, Instructions: "Be brief."}
	reply, err := p.Chat(t.Context(), goldenHistory, engine.Web{On: true, Sites: []string{"docs.example.com"}}, goldenOffers, false,
		engine.Hears{Said: func(text string) { heard = append(heard, text) }, Thinks: func(now bool) { thought = append(thought, now) }, Thought: func(text string) { heard = append(heard, "thought: "+text) }, Looked: func(step engine.Step, running bool) { steps = append(steps, step) }})
	p.List[0].MaxOutput, p.List[0].Effort = 0, "medium"
	last, lastErr := p.Chat(t.Context(), goldenHistory, engine.Web{}, nil, true, engine.Hears{Said: func(string) {}})
	p.List[0].Effort = "low"
	answer, answerErr := p.Complete(t.Context(), goldenRequest())
	one := p.List[0]
	checkErr := model(one).Check(t.Context(), settings(one, p.HTTP))
	badErr := model(one).Check(t.Context(), settings(one, p.HTTP))
	golden(t, "anthropic", g, reply, err, heard, thought, steps, last, lastErr, answer, answerErr, checkErr, badErr, engine.Failure(badErr), errors.Is(badErr, engine.ErrKey))
}

func responsesStream(events ...string) string {
	var out strings.Builder
	for _, one := range events {
		var kind struct{ Type string }
		_ = json.Unmarshal([]byte(one), &kind)
		fmt.Fprintf(&out, "event: %s\ndata: %s\n\n", kind.Type, one)
	}
	return out.String()
}

const openAIUsage = `"usage":{"input_tokens":1000,"input_tokens_details":{"cached_tokens":300},"output_tokens":100,"output_tokens_details":{"reasoning_tokens":40}}`

func TestGoldenOpenAI(t *testing.T) {
	search := `{"type":"web_search_call","id":"ws_1","status":"completed","action":{"type":"search","query":"kam docs","sources":[{"type":"url","url":"https://docs.example.com"}]}}`
	page := `{"type":"web_search_call","id":"ws_2","status":"completed","action":{"type":"open_page","url":"https://docs.example.com/a"}}`
	said := `{"type":"message","id":"msg_1","status":"completed","role":"assistant","content":[{"type":"output_text","text":"Found it.","annotations":[{"type":"url_citation","start_index":0,"end_index":5,"url":"https://docs.example.com","title":"Docs"}]}]}`
	call := `{"type":"function_call","id":"fc_1","status":"completed","call_id":"call_2","name":"get_item","arguments":"{\"key\":\"TST-2\"}"}`
	g := &goldenTransport{t: t, answers: []string{
		`{"data":[{"id":"gpt-6.2-sol"},{"id":"gpt-6-luna"}]}`,
		responsesStream(
			`{"type":"response.created","response":{"model":"gpt-6.2-sol","status":"in_progress","output":[]}}`,
			`{"type":"response.output_item.added","output_index":0,"item":{"type":"reasoning","id":"rs_1","summary":[]}}`,
			`{"type":"response.reasoning_summary_part.added","output_index":0,"summary_index":0}`,
			`{"type":"response.reasoning_summary_text.delta","output_index":0,"summary_index":0,"delta":"Which item?"}`,
			`{"type":"response.output_item.done","output_index":0,"item":{"type":"reasoning","id":"rs_1","summary":[{"type":"summary_text","text":"Which item?"}]}}`,
			`{"type":"response.output_item.added","output_index":1,"item":{"type":"web_search_call","id":"ws_1","status":"in_progress"}}`,
			`{"type":"response.web_search_call.completed","output_index":1,"item_id":"ws_1"}`,
			`{"type":"response.output_item.done","output_index":1,"item":`+search+`}`,
			`{"type":"response.output_item.added","output_index":2,"item":{"type":"web_search_call","id":"ws_2","status":"in_progress"}}`,
			`{"type":"response.output_item.done","output_index":2,"item":`+page+`}`,
			`{"type":"response.output_item.added","output_index":3,"item":{"type":"message","id":"msg_1","role":"assistant","content":[]}}`,
			`{"type":"response.output_text.delta","output_index":3,"content_index":0,"delta":"Found "}`,
			`{"type":"response.output_text.delta","output_index":3,"content_index":0,"delta":"it."}`,
			`{"type":"response.output_item.done","output_index":3,"item":`+said+`}`,
			`{"type":"response.output_item.added","output_index":4,"item":{"type":"function_call","id":"fc_1","call_id":"call_2","name":"get_item","arguments":""}}`,
			`{"type":"response.function_call_arguments.delta","output_index":4,"delta":"{\"key\":\"TST-2\"}"}`,
			`{"type":"response.output_item.done","output_index":4,"item":`+call+`}`,
			`{"type":"response.completed","response":{"model":"gpt-6.2-sol-2026-11-01","status":"completed","output":[{"type":"reasoning","id":"rs_1","summary":[]},`+search+`,`+page+`,`+said+`,`+call+`],`+openAIUsage+`}}`,
		),
		responsesStream(
			`{"type":"response.created","response":{"model":"gpt-6.2-sol","status":"in_progress","output":[]}}`,
			`{"type":"response.output_item.added","output_index":0,"item":{"type":"message","id":"msg_2","role":"assistant","content":[]}}`,
			`{"type":"response.output_text.delta","output_index":0,"content_index":0,"delta":"Done, but"}`,
			`{"type":"response.incomplete","response":{"model":"gpt-6.2-sol-2026-11-01","status":"incomplete","incomplete_details":{"reason":"max_output_tokens"},"output":[{"type":"message","id":"msg_2","status":"incomplete","role":"assistant","content":[{"type":"output_text","text":"Done, but"}]}],`+openAIUsage+`}}`,
		),
		`{"model":"gpt-6.2-sol-2026-11-01","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"{\"summary\":\"S\"}"}]}],"usage":{"input_tokens":50,"output_tokens":10}}`,
		`{"model":"gpt-6.2-sol-2026-11-01","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"refusal","refusal":"No."}]}],"usage":{"input_tokens":50,"output_tokens":3}}`,
		`429 {"error":{"message":"Slow down"}}`,
	}}
	history := append(slices.Clone(goldenHistory), engine.Message{Role: "assistant", Content: json.RawMessage(`[{"kind":"search","id":"ws_0","query":"kam","found":[{"url":"https://kam.example.com"}]},{"kind":"text","text":"It is kam."}]`)},
		engine.Message{Role: "user", Content: json.RawMessage(`[{"kind":"text","text":"Thanks."}]`)})
	one := engine.Provider{Kind: "openai", Key: "sk-golden", Model: "gpt-6.2-sol", Effort: "high", MaxOutput: 64_000}
	p := engine.Providers{HTTP: &http.Client{Transport: g}, List: []engine.Provider{one}, Instructions: "Be brief."}
	models, modelsErr := model(one).Models(t.Context(), settings(one, p.HTTP))
	var heard []string
	var steps []engine.Step
	var thought []bool
	reply, err := p.Chat(t.Context(), history, engine.Web{On: true, Sites: []string{"docs.example.com"}}, goldenOffers, false,
		engine.Hears{Said: func(text string) { heard = append(heard, text) }, Thinks: func(now bool) { thought = append(thought, now) }, Thought: func(text string) { heard = append(heard, "thought: "+text) }, Looked: func(step engine.Step, running bool) { steps = append(steps, step) }})
	p.List[0].Effort = ""
	last, lastErr := p.Chat(t.Context(), goldenHistory, engine.Web{}, nil, true, engine.Hears{Said: func(string) {}})
	p.List[0].Effort = "low"
	answer, answerErr := p.Complete(t.Context(), goldenRequest())
	declined, declinedErr := p.Complete(t.Context(), goldenRequest())
	_, busyErr := p.Complete(t.Context(), goldenRequest())
	golden(t, "openai", g, models, modelsErr, reply, err, heard, thought, steps, last, lastErr, answer, answerErr, declined, declinedErr, busyErr, engine.Failure(busyErr), engine.Explain(busyErr), engine.Reason(busyErr))
}

func TestGoldenFallback(t *testing.T) {
	g := &goldenTransport{t: t, answers: []string{
		`529 {"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`,
		`529 {"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`,
		`{"model":"gpt-6.2-sol-2026-11-01","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"{\"summary\":\"S\"}"}]}],"usage":{"input_tokens":50,"output_tokens":10}}`,
	}}
	var reports []string
	p := engine.Providers{HTTP: &http.Client{Transport: g}, List: []engine.Provider{{Kind: "anthropic", Key: "sk-ant-golden", Effort: "low"}, {Kind: "openai", Key: "sk-golden", Model: "gpt-6.2-sol"}},
		Report: func(one engine.Provider, failure string, err error) {
			reports = append(reports, fmt.Sprintf("%s %q %v", one.Kind, failure, engine.Reason(err)))
		}}
	answer, err := p.Complete(t.Context(), goldenRequest())
	golden(t, "fallback", g, answer, err, reports)
}

func geminiStream(chunks ...string) string {
	var out strings.Builder
	for _, one := range chunks {
		fmt.Fprintf(&out, "data: %s\n\n", one)
	}
	return out.String()
}

const geminiUsage = `"modelVersion":"gemini-helium","usageMetadata":{"promptTokenCount":1000,"toolUsePromptTokenCount":50,"cachedContentTokenCount":300,"candidatesTokenCount":60,"thoughtsTokenCount":40,"totalTokenCount":1150}`

func TestGoldenGemini(t *testing.T) {
	search := `{"thoughtSignature":"sig1","toolCall":{"toolType":"GOOGLE_SEARCH_WEB","args":{"queries":["kam docs"]},"id":"gs_1"}}`
	found := `{"thoughtSignature":"sig2","toolResponse":{"toolType":"GOOGLE_SEARCH_WEB","response":{"search_suggestions":"x"},"id":"gs_1"}}`
	page := `{"toolCall":{"toolType":"URL_CONTEXT","args":{"urls":["https://docs.example.com/a"]},"id":"uc_1"}}`
	read := `{"toolResponse":{"toolType":"URL_CONTEXT","response":{"url_metadata":[{"retrieved_url":"https://docs.example.com/a","url_retrieval_status":"URL_RETRIEVAL_STATUS_SUCCESS"}]},"id":"uc_1"}}`
	g := &goldenTransport{t: t, answers: []string{
		`{"models":[{"name":"models/gemini-helium","displayName":"Gemini Helium","inputTokenLimit":1048576,"outputTokenLimit":65536,"supportedGenerationMethods":["generateContent"]},{"name":"models/gemini-embedding-2","supportedGenerationMethods":["embedContent"]}]}`,
		geminiStream(
			`{"candidates":[{"content":{"role":"model","parts":[{"text":"Which item?","thought":true}]}}],"modelVersion":"gemini-helium"}`,
			`{"candidates":[{"content":{"role":"model","parts":[{"text":"Let me look."},`+search+`]}}]}`,
			`{"candidates":[{"content":{"role":"model","parts":[`+found+`,`+page+`,`+read+`]}}]}`,
			`{"candidates":[{"content":{"role":"model","parts":[{"text":"Found "},{"text":"it."},{"text":"","thoughtSignature":"sig3"}]}}]}`,
			`{"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":"get_item","args":{"key":"TST-2"},"id":"fc_2"},"thoughtSignature":"sig4"}]},"finishReason":"STOP","groundingMetadata":{"groundingChunks":[{"web":{"uri":"https://docs.example.com","title":"Docs"}}]}}],`+geminiUsage+`}`,
		),
		geminiStream(
			`{"candidates":[{"content":{"role":"model","parts":[{"text":"Done, but"}]}}],"modelVersion":"gemini-helium"}`,
			`{"candidates":[{"content":{"role":"model","parts":[]},"finishReason":"MAX_TOKENS"}],`+geminiUsage+`}`,
		),
		`{"candidates":[{"content":{"role":"model","parts":[{"text":"{\"summary\":\"S\"}"}]},"finishReason":"STOP"}],"modelVersion":"gemini-helium","usageMetadata":{"promptTokenCount":50,"candidatesTokenCount":10}}`,
		`{"promptFeedback":{"blockReason":"PROHIBITED_CONTENT"},"modelVersion":"gemini-helium","usageMetadata":{"promptTokenCount":50}}`,
		`429 {"error":{"code":429,"message":"Slow down","status":"RESOURCE_EXHAUSTED"}}`,
		`{"name":"models/gemini-helium","displayName":"Gemini Helium"}`,
		`400 {"error":{"code":400,"message":"API key not valid. Please pass a valid API key.","status":"INVALID_ARGUMENT","details":[{"@type":"type.googleapis.com/google.rpc.ErrorInfo","reason":"API_KEY_INVALID","domain":"googleapis.com"}]}}`,
	}}
	history := append(slices.Clone(goldenHistory), engine.Message{Role: "assistant", Content: json.RawMessage(`[{"kind":"search","id":"ws_0","query":"kam","found":[{"url":"https://kam.example.com"}]},{"kind":"text","text":"It is kam."}]`)},
		engine.Message{Role: "user", Content: json.RawMessage(`[{"kind":"text","text":"Thanks."}]`)})
	one := engine.Provider{Kind: "gemini", Key: "AIza-golden", Model: "gemini-helium", Effort: "high", MaxOutput: 64_000}
	p := engine.Providers{HTTP: &http.Client{Transport: g}, List: []engine.Provider{one}, Instructions: "Be brief."}
	models, modelsErr := model(one).Models(t.Context(), settings(one, p.HTTP))
	var heard []string
	var steps []engine.Step
	var thought []bool
	reply, err := p.Chat(t.Context(), history, engine.Web{On: true}, goldenOffers, false,
		engine.Hears{Said: func(text string) { heard = append(heard, text) }, Thinks: func(now bool) { thought = append(thought, now) }, Thought: func(text string) { heard = append(heard, "thought: "+text) }, Looked: func(step engine.Step, running bool) { steps = append(steps, step) }})
	// Limited to some websites, which Gemini cannot do, it gets no web tools.
	p.List[0].Effort = ""
	last, lastErr := p.Chat(t.Context(), goldenHistory, engine.Web{On: true, Sites: []string{"docs.example.com"}}, nil, true, engine.Hears{Said: func(string) {}})
	p.List[0].Effort = "low"
	answer, answerErr := p.Complete(t.Context(), goldenRequest())
	declined, declinedErr := p.Complete(t.Context(), goldenRequest())
	_, busyErr := p.Complete(t.Context(), goldenRequest())
	checkErr := model(one).Check(t.Context(), settings(one, p.HTTP))
	badErr := model(one).Check(t.Context(), settings(one, p.HTTP))
	golden(t, "gemini", g, models, modelsErr, reply, err, heard, thought, steps, last, lastErr, answer, answerErr, declined, declinedErr, busyErr, engine.Failure(busyErr), engine.Explain(busyErr), engine.Reason(busyErr),
		checkErr, badErr, engine.Failure(badErr), errors.Is(badErr, engine.ErrKey))
}
