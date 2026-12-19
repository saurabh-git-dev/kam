package integration

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"kam/test/fakes"
)

// testAIProviders lets one provider fail and checks that the next one goes on with the same chat.
func testAIProviders(t *testing.T, s suggestionTest) {
	type sent struct{ host, path, body string }
	var requests []sent
	answers := map[string][]func() (int, string){}
	old := s.server.ClaudeHTTP.Transport
	defer func() { s.server.ClaudeHTTP.Transport = old }()
	s.server.ClaudeHTTP.Transport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		kind, status, body := "application/json", 200, ""
		switch {
		case req.Method == "GET" && strings.HasSuffix(req.URL.Path, "/key"):
			if status = 200; req.Header.Get("Authorization") != "Bearer sk-or-fixture-key-for-tests-5678" {
				status = 401
			}
			body = `{"data":{}}`
		case req.Method == "GET" && req.URL.Host == "openrouter.ai":
			body = `{"data":[{"id":"maker/good","name":"Good","pricing":{"prompt":"0.000002","completion":"0.00001"},"supported_parameters":["tools"]},{"id":"maker/plain","name":"Plain","pricing":{"prompt":"0","completion":"0"},"supported_parameters":[]},{"id":"openrouter/auto","pricing":{"prompt":"-1","completion":"-1"},"supported_parameters":["tools"]}]}`
		case req.Method == "GET" && req.URL.Host == "api.openai.com":
			body = `{"data":[{"id":"fixture-model"}]}`
		case req.Method == "GET":
			body = `{"id":"claude-opus-5-5","type":"model"}`
		default:
			raw, _ := io.ReadAll(req.Body)
			requests = append(requests, sent{req.URL.Host, req.URL.Path, string(raw)})
			next := answers[req.URL.Host]
			if len(next) == 0 {
				return nil, fmt.Errorf("no answer left for %s", req.URL.Host)
			}
			answers[req.URL.Host] = next[1:]
			status, body = next[0]()
			if status == 200 && strings.Contains(string(raw), `"stream":true`) {
				kind = "text/event-stream"
			}
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {kind}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})
	const claude, openai, openrouter = "api.anthropic.com", "api.openai.com", "openrouter.ai"
	give := func(host string, status int, body string) {
		answers[host] = append(answers[host], func() (int, string) { return status, body })
	}
	stream := func(chunks ...string) string {
		out := ": waiting\n\n"
		for _, chunk := range chunks {
			out += "data: " + chunk + "\n\n"
		}
		return out + "data: [DONE]\n\n"
	}
	// The last error in the words of the provider, for the settings page.
	last := func(kind string, want ...string) {
		t.Helper()
		var doing, message string
		if err := s.db.QueryRow(t.Context(), "SELECT doing,message FROM integration_errors WHERE integration=$1", kind).Scan(&doing, &message); err != nil {
			t.Fatal(kind, err)
		}
		s.check(doing+": "+message, true, want...)
		s.check(message, false, "TST-1", "Anyone?", "fixture-key")
	}
	const noBalance = `{"type":"error","error":{"type":"invalid_request_error","message":"Your credit balance is too low to access the Anthropic API."}}`
	const spendingLimit = `{"type":"error","error":{"type":"invalid_request_error","message":"You have reached your specified API usage limits."}}`
	const providers = "/integrations/ai/providers"

	s.call("owner", "POST", providers+"/openrouter/models", `{"key":"sk-or-wrong-key-for-tests-0000"}`, 422)
	models := s.call("owner", "POST", providers+"/openrouter/models", `{"key":"sk-or-fixture-key-for-tests-5678"}`, 200)
	s.check(models, true, `{"id":"maker/good","name":"Good"}`)
	s.check(models, false, "plain", "auto")
	s.call("owner", "POST", providers+"/openai", `{"enabled":true,"key":"sk-fixture-key-for-tests-9999"}`, 422)
	s.call("owner", "POST", providers+"/openai", `{"enabled":true,"key":"sk-fixture-key-for-tests-9999","model":"missing"}`, 422)
	s.call("owner", "POST", providers+"/openai", `{"enabled":true,"key":"sk-fixture-key-for-tests-9999","model":"fixture-model"}`, 204)
	s.call("owner", "POST", providers+"/openrouter", `{"enabled":true,"key":"sk-or-fixture-key-for-tests-5678","model":"maker/good"}`, 204)
	s.check(s.call("owner", "GET", providers, "", 200), false, "fixture-key")

	var chat struct{ ID string }
	if err := json.Unmarshal([]byte(s.call("member", "POST", "/ai/chats", "{}", 201)), &chat); err != nil {
		t.Fatal(err)
	}
	ask := func(text string) string {
		t.Helper()
		requests = nil
		return s.call("member", "POST", "/ai/chats/"+chat.ID+"/messages", `{"text":"`+text+`"}`, 200)
	}
	hosts := func(want ...string) {
		t.Helper()
		var got []string
		for _, one := range requests {
			got = append(got, one.host)
		}
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Fatalf("want %v, got %v", want, got)
		}
	}
	// used is the last answer's provider, its tokens and the cost the provider reported.
	used := func() string {
		t.Helper()
		var provider string
		var tokens int64
		var cost *float64
		if err := s.db.QueryRow(t.Context(), "SELECT provider,input_tokens+output_tokens+reserved_tokens,total_cost FROM ai_usage ORDER BY id DESC LIMIT 1").Scan(&provider, &tokens, &cost); err != nil {
			t.Fatal(err)
		}
		if cost == nil {
			return fmt.Sprintf("%s %d", provider, tokens)
		}
		return fmt.Sprintf("%s %d %g", provider, tokens, *cost)
	}

	// Claude has no balance, so OpenAI looks something up and answers.
	give(claude, 400, noBalance)
	give(openai, 200, stream(`{"model":"fixture-model-1","choices":[{"delta":{"role":"assistant","content":null,"tool_calls":[{"index":0,"id":"abc","function":{"name":"get_item","arguments":""}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"{\"key\":"}}]}}]}`, `{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"\"TST-1\"}"}}]}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`, `{"choices":[],"usage":{"prompt_tokens":1000,"completion_tokens":100}}`))
	give(openai, 200, stream(`{"model":"fixture-model-1","choices":[{"delta":{"content":"It is "}}]}`, `{"choices":[{"delta":{"content":"started."},"finish_reason":"stop"}]}`, `{"choices":[],"usage":{"prompt_tokens":2000,"completion_tokens":100}}`))
	shown := ask("How is TST-1?")
	hosts(claude, openai, openai)
	s.check(shown, true, `"item":"TST-1"`, `"text":"It is "`, `"text":"started."`, `"ending":""`)
	s.check(requests[1].body, true, `"model":"fixture-model"`, `"role":"system"`, "You are Pilot", `"name":"search_items"`, `"store":false`)
	s.check(requests[2].body, true, `"role":"tool"`, `"tool_call_id":"call_`, "TST-1: My title")
	if got := used(); got != "openai 3200" {
		t.Fatal(got)
	}
	s.check(s.call("owner", "GET", providers, "", 200), true, `"failure":"balance"`)

	last("claude", "Asking the model: Your credit balance is too low", "(status 400)")

	// For a while Claude is asked last. Every provider gets the whole chat in its own format.
	give(openai, 429, `{"error":{"code":"insufficient_quota"}}`)
	give(openrouter, 200, stream(`{"model":"maker/good","choices":[{"delta":{"content":"Still started."},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":5,"cost":0.0123}}`))
	s.check(ask("And now?"), true, "Still started.")
	hosts(openai, openrouter)
	s.check(requests[1].body, true, `"data_collection":"deny"`, "It is started.", "And now?")
	if got := used(); got != "openrouter 15 0.0123" {
		t.Fatal(got)
	}
	if _, err := s.db.Exec(t.Context(), "UPDATE ai_providers SET failed_at=now()-interval '10 minutes' WHERE failure<>''"); err != nil {
		t.Fatal(err)
	}
	give(claude, 200, scripted("end_turn", block{"text", "Claude again.", ""}))
	s.check(ask("Who are you?"), true, "Claude again.")
	hosts(claude)
	s.check(requests[0].body, true, `"tool_use_id":"call_`, "Still started.")
	s.check(s.call("owner", "GET", providers, "", 200), true, `"failure":""`)
	// It works again, and what went wrong can still be read.
	last("claude", "credit balance is too low")
	last("openai", "Asking the model: status 429")
	// A refusal of the request itself can quote it, so only the status stays.
	give(claude, 400, `{"type":"error","error":{"type":"invalid_request_error","message":"Not allowed: How is TST-1?"}}`)
	s.check(ask("Anyone?"), true, `"ending":"failed"`)
	last("claude", "Asking the model: status 400")

	// Once the person has read a part, nobody else starts over. A declined answer stays declined.
	s.call("owner", "POST", "/integrations/ai/provider-order", `{"kinds":["openai","claude","openrouter"]}`, 204)
	s.call("owner", "POST", providers+"/openai/check", "{}", 204)
	give(openai, 200, "data: {\"model\":\"x\",\"choices\":[{\"delta\":{\"content\":\"Half\"}}]}\n\n")
	s.check(ask("Tell me more"), true, "Half", `"ending":"failed"`)
	hosts(openai)
	s.call("owner", "POST", providers+"/openai/check", "{}", 204)
	give(openai, 200, stream(`{"model":"x","choices":[{"delta":{"refusal":"No"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))
	s.check(ask("Something odd"), true, `"ending":"declined"`)
	hosts(openai)

	// Summaries use the same order.
	give(openai, 503, "")
	give(claude, 529, `{"type":"error","error":{"type":"overloaded_error","message":"busy"}}`)
	give(claude, 529, `{"type":"error","error":{"type":"overloaded_error","message":"busy"}}`)
	give(openrouter, 200, `{"model":"maker/good","choices":[{"finish_reason":"stop","message":{"content":"{\"headline\":\"All fine\",\"progress\":[],\"attention\":[]}"}}],"usage":{"prompt_tokens":10,"completion_tokens":5,"cost":0.001}}`)
	requests = nil
	s.check(s.call("member", "POST", "/projects/TST/summary", "{}", 200), true, "All fine")
	if last := requests[len(requests)-1]; last.host != openrouter || !strings.Contains(last.body, "json_schema") {
		t.Fatal(last)
	}

	// Off means not asked. Without any, AI is off.
	s.call("owner", "POST", providers+"/openai/remove", "{}", 204)
	s.call("owner", "POST", providers+"/openrouter", `{"enabled":false}`, 204)
	// With nobody else to ask, the person reads what is wrong, and not to try again.
	give(claude, 400, spendingLimit)
	s.check(ask("Anyone?"), true, `"ending":"failed"`, "spending limit is reached")
	last("claude", "You have reached your specified API usage limits. (status 400)")
	s.check(s.call("owner", "GET", providers, "", 200), true, `"failure":"balance"`)
	s.call("owner", "POST", providers+"/claude", `{"enabled":false}`, 204)
	s.check(s.call("member", "GET", "/ai", "", 200), true, `"enabled":false`)
	s.call("member", "POST", "/ai/chats/"+chat.ID+"/messages", `{"text":"Hi"}`, 409)
	s.call("owner", "POST", providers+"/openrouter/remove", "{}", 204)
}
