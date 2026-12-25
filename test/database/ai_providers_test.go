package database

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"kam/test/fakes"
)

// Which model is asked and through which account: a chat asks its one model through the accounts that may run it, one
// after the other, and a summary goes down its list of models when none of an earlier one's accounts can answer.
func testAIProviders(t *testing.T, s suggestionTest) {
	type sent struct{ host, key, body string }
	var requests []sent
	answers := map[string][]func() (int, string){}
	old := s.server.ClaudeHTTP.Transport
	defer func() { s.server.ClaudeHTTP.Transport = old }()
	s.server.ClaudeHTTP.Transport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		kind, status, body := "application/json", 200, ""
		switch {
		case req.Method == "GET" && req.URL.Host == "api.openai.com":
			body = `{"data":[{"id":"fixture-model"}]}`
		case req.Method == "GET":
			body = `{"id":"claude-opus-5-5","type":"model"}`
		default:
			raw, _ := io.ReadAll(req.Body)
			key := req.Header.Get("X-Api-Key") + req.Header.Get("Authorization")
			requests = append(requests, sent{req.URL.Host, key[len(key)-4:], string(raw)})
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
	const claude, openai = "api.anthropic.com", "api.openai.com"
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
	last := func(kind string, want ...string) {
		t.Helper()
		var doing, message string
		if err := s.db.QueryRow(t.Context(), "SELECT doing,message FROM integration_errors WHERE integration=$1", kind).Scan(&doing, &message); err != nil {
			t.Fatal(kind, err)
		}
		s.check(doing+": "+message, true, want...)
		s.check(message, false, "TST-1", "Anyone?", "fixture-key")
	}
	id := func(body string) string {
		t.Helper()
		var got struct{ ID string }
		if err := json.Unmarshal([]byte(body), &got); err != nil || got.ID == "" {
			t.Fatal("no id in", body)
		}
		return got.ID
	}
	exec := func(sql string) {
		t.Helper()
		if _, err := s.db.Exec(t.Context(), sql); err != nil {
			t.Fatal(err)
		}
	}
	const busy = `{"type":"error","error":{"type":"overloaded_error","message":"busy"}}`
	const noBalance = `{"type":"error","error":{"type":"invalid_request_error","message":"Your credit balance is too low to access the Anthropic API."}}`
	const spendingLimit = `{"type":"error","error":{"type":"invalid_request_error","message":"You have reached your specified API usage limits."}}`
	const accounts, tasks = "/integrations/ai/accounts", "/integrations/ai/task-models"

	// Claude has the account of the tests before and a spare one. OpenAI has one.
	var first, main, opus, other, otherName string
	if err := s.db.QueryRow(t.Context(), "SELECT id::text,key_hint FROM ai_accounts WHERE provider='anthropic'").Scan(&first, &main); err != nil {
		t.Fatal(err)
	}
	spare := id(s.call("owner", "POST", accounts+"/anthropic", `{"name":"Spare","allModels":true,"enabled":true,"key":"sk-ant-fixture-key-for-tests-5678"}`, 201))
	s.call("owner", "POST", "/integrations/ai/registry/openai/defaults", "", 200)
	theirs := id(s.call("owner", "POST", accounts+"/openai", `{"name":"Main","allModels":true,"enabled":true,"key":"sk-fixture-key-for-tests-9999"}`, 201))
	if err := s.db.QueryRow(t.Context(), `SELECT (SELECT id::text FROM ai_models WHERE model='claude-opus-5-5'),o.id::text,o.model FROM ai_models o
 WHERE o.provider='openai' AND o.enabled ORDER BY o.model LIMIT 1`).Scan(&opus, &other, &otherName); err != nil {
		t.Fatal(err)
	}

	var chat struct{ ID string }
	if err := json.Unmarshal([]byte(s.call("member", "POST", "/ai/chats", "{}", 201)), &chat); err != nil {
		t.Fatal(err)
	}
	ask := func(text string) string {
		t.Helper()
		requests = nil
		return s.call("member", "POST", "/ai/chats/"+chat.ID+"/messages", `{"text":"`+text+`"}`, 200)
	}
	asked := func(want ...string) {
		t.Helper()
		var got []string
		for _, one := range requests {
			got = append(got, strings.TrimPrefix(one.host, "api.")+" "+one.key)
		}
		if strings.Join(got, ", ") != strings.Join(want, ", ") {
			t.Fatalf("want %v, got %v", want, got)
		}
	}
	used := func() string {
		t.Helper()
		var provider, model string
		if err := s.db.QueryRow(t.Context(), "SELECT provider,model FROM ai_usage ORDER BY id DESC LIMIT 1").Scan(&provider, &model); err != nil {
			t.Fatal(err)
		}
		return provider + " " + model
	}

	// The first account has no balance, so the same model is asked through the spare one.
	give(claude, 400, noBalance)
	give(claude, 200, scripted("end_turn", block{"text", "It is started.", ""}))
	s.check(ask("How is TST-1?"), true, "It is started.", `"ending":""`)
	asked("anthropic.com "+main, "anthropic.com 5678")
	s.check(requests[1].body, true, `"model":"claude-opus-5-5"`, "You are Pilot")
	if got := used(); got != "anthropic claude-opus-5-5" {
		t.Fatal(got)
	}
	s.check(s.call("owner", "GET", accounts+"/anthropic", "", 200), true, `"failure":"balance"`)
	last("anthropic", "Asking the model: Your credit balance is too low", "(status 400)")

	// For a while the account that failed is asked last. Once it answers again, its failure goes.
	give(claude, 200, scripted("end_turn", block{"text", "Still started.", ""}))
	s.check(ask("And now?"), true, "Still started.")
	asked("anthropic.com 5678")
	exec("UPDATE ai_accounts SET failed_at=now()-interval '10 minutes' WHERE failure<>''")
	give(claude, 200, scripted("end_turn", block{"text", "First again.", ""}))
	s.check(ask("Who are you?"), true, "First again.")
	asked("anthropic.com " + main)
	s.check(s.call("owner", "GET", accounts+"/anthropic", "", 200), false, `"failure":"balance"`)
	// What went wrong can still be read.
	last("anthropic", "credit balance is too low")

	// A chat has one model. When none of its accounts can answer, no other model is asked.
	for range 4 {
		give(claude, 529, busy)
	}
	s.check(ask("Anyone?"), true, `"ending":"failed"`)
	asked("anthropic.com "+main, "anthropic.com "+main, "anthropic.com 5678", "anthropic.com 5678")
	exec("UPDATE ai_accounts SET failure='',failed_at=NULL")

	// The model set for chats is asked at its own provider, with the whole chat in that provider's format. Once the
	// person has read a part, nobody starts over, and a declined answer stays declined.
	s.call("owner", "POST", tasks+"/chat", `{"models":[{"model":"`+other+`"}]}`, 204)
	give(openai, 200, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"Half\"}\n\n")
	s.check(ask("Tell me more"), true, "Half", `"ending":"failed"`)
	asked("openai.com 9999")
	s.check(requests[0].body, true, `"model":"`+otherName+`"`, `"instructions":`, `"store":false`, "It is started.", "Tell me more")
	exec("UPDATE ai_accounts SET failure='',failed_at=NULL")
	give(openai, 200, stream(`{"type":"response.completed","response":{"model":"x","status":"completed","output":[{"type":"message","content":[{"type":"refusal","refusal":"No"}]}],"usage":{"input_tokens":1,"output_tokens":1}}}`))
	s.check(ask("Something odd"), true, `"ending":"declined"`)
	asked("openai.com 9999")

	// A summary goes down its list: the next model is asked when no account of the one before can answer.
	s.call("owner", "POST", tasks+"/summary", `{"models":[{"model":"`+opus+`","effort":"low"},{"model":"`+other+`"}]}`, 204)
	for range 4 {
		give(claude, 529, busy)
	}
	give(openai, 200, `{"model":"`+otherName+`","status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"{\"headline\":\"All fine\",\"progress\":[],\"attention\":[]}"}]}],"usage":{"input_tokens":10,"output_tokens":5}}`)
	requests = nil
	s.check(s.call("member", "POST", "/projects/TST/summary", "{}", 200), true, "All fine")
	if last := requests[len(requests)-1]; len(requests) != 5 || last.host != openai || !strings.Contains(last.body, "json_schema") {
		t.Fatal(len(requests), last)
	}
	if got := used(); got != "openai "+otherName {
		t.Fatal(got)
	}
	last("openai", "Asking the model")
	exec("UPDATE ai_accounts SET failure='',failed_at=NULL")

	// When the account of the chat's model is off, nothing can answer, and the person reads that.
	s.call("owner", "POST", accounts+"/openai/"+theirs, `{"name":"Main","allModels":true}`, 204)
	s.check(s.call("member", "POST", "/ai/chats/"+chat.ID+"/messages", `{"text":"Hi"}`, 409), true, "No model is available right now.")
	s.check(s.call("owner", "GET", tasks, "", 200), true, `"task":"chat","models":[{"model":"`+other+`","effort":"","available":false}],"uses":[]`)

	// With nobody else to ask, the person reads what is wrong, and not to try again.
	s.call("owner", "POST", tasks+"/chat", `{"models":[{"model":"`+opus+`","effort":"medium"}]}`, 204)
	s.call("owner", "POST", accounts+"/anthropic/"+spare, `{"name":"Spare","allModels":true}`, 204)
	give(claude, 400, spendingLimit)
	s.check(ask("Anyone?"), true, `"ending":"failed"`, "spending limit is reached")
	last("anthropic", "You have reached your specified API usage limits. (status 400)")
	// The call keeps what the provider said, for the AI usage page.
	s.check(s.call("owner", "GET", "/integrations/ai/usage?days=1", "", 200), true, `"failure":"balance","failureDetail":"You have reached your specified API usage limits. (status 400)"`)
	s.check(s.call("owner", "GET", accounts+"/anthropic", "", 200), true, `"failure":"balance"`)

	// Without an account that is on, AI is off.
	s.call("owner", "POST", accounts+"/anthropic/"+first, `{"name":"Default","allModels":true}`, 204)
	s.check(s.call("member", "GET", "/ai", "", 200), true, `"enabled":false`)
	s.call("member", "POST", "/ai/chats/"+chat.ID+"/messages", `{"text":"Hi"}`, 409)
	for _, one := range []string{"/anthropic/" + first, "/anthropic/" + spare, "/openai/" + theirs} {
		s.call("owner", "POST", accounts+one+"/remove", "", 204)
	}
}
