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

// Google Gemini from the key to the bill: an admin adds a key, which Google checks, and sets a Gemini model for
// chats; a chat then calls kam's tool and answers, in Google's format, and each call is written down with its cost.
func testGeminiProvider(t *testing.T, s suggestionTest) {
	type sent struct{ path, key, body string }
	var requests []sent
	var answers []string
	old := s.server.AIHTTP.Transport
	defer func() { s.server.AIHTTP.Transport = old }()
	s.server.AIHTTP.Transport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		key := req.Header.Get("x-goog-api-key")
		answer := func(status int, kind, body string) (*http.Response, error) {
			return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {kind}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
		}
		switch {
		case req.URL.Host != "generativelanguage.googleapis.com" || req.URL.RawQuery != "" && req.URL.RawQuery != "alt=sse" && req.Method == "POST":
			return nil, fmt.Errorf("an unexpected address: %s", req.URL)
		case strings.HasSuffix(key, "0000"):
			return answer(400, "application/json", `{"error":{"code":400,"message":"API key not valid. Please pass a valid API key.","status":"INVALID_ARGUMENT","details":[{"reason":"API_KEY_INVALID"}]}}`)
		case req.Method == "GET":
			return answer(200, "application/json", `{"models":[{"name":"models/gemini-helium"}]}`)
		}
		raw, _ := io.ReadAll(req.Body)
		requests = append(requests, sent{req.URL.Path, key[len(key)-4:], string(raw)})
		if len(answers) == 0 {
			return nil, fmt.Errorf("no answer left")
		}
		next := answers[0]
		answers = answers[1:]
		return answer(200, "text/event-stream", next)
	})
	const accounts, registry, tasks = "/integrations/ai/accounts/gemini", "/integrations/ai/registry/gemini", "/pilot/settings/task-models"
	id := func(body string) string {
		t.Helper()
		var got struct{ ID string }
		if err := json.Unmarshal([]byte(body), &got); err != nil || got.ID == "" {
			t.Fatal("no id in", body)
		}
		return got.ID
	}

	s.call("member", "GET", accounts, "", 403)
	s.check(s.call("owner", "POST", registry+"/defaults", "", 200), true, `"added":6`)
	s.check(s.call("owner", "GET", registry, "", 200), true, `"model":"gemini-4-carbon"`, `"model":"gemini-3.5-flash-lite"`, `"builtinTools":[{"name":"web_search","pricePer1kCalls":14},{"name":"web_fetch"}]`)
	s.check(s.call("owner", "POST", accounts, `{"name":"Wrong","key":"AIza-wrong-key-for-tests-0000"}`, 422), true, "Google Gemini rejected this API key")
	account := id(s.call("owner", "POST", accounts, `{"name":"Main","allModels":true,"enabled":true,"key":"AIza-fixture-key-for-tests-4321"}`, 201))
	s.check(s.call("owner", "GET", accounts, "", 200), true, `"provider":"gemini"`, `"keyHint":"4321"`)
	s.check(s.call("owner", "GET", accounts, "", 200), false, "AIza-fixture")
	s.call("owner", "POST", accounts+"/"+account+"/check", "", 204)

	var helium string
	if err := s.db.QueryRow(t.Context(), "SELECT id::text FROM ai_models WHERE provider='gemini' AND model='gemini-helium' AND enabled").Scan(&helium); err != nil {
		t.Fatal(err)
	}
	s.call("owner", "POST", tasks+"/chat", `{"models":[{"model":"`+helium+`","effort":"high"}]}`, 204)
	s.check(s.call("member", "GET", "/pilot", "", 200), true, `"enabled":true`)

	usage := `"modelVersion":"gemini-helium","usageMetadata":{"promptTokenCount":1000,"cachedContentTokenCount":300,"candidatesTokenCount":60,"thoughtsTokenCount":40}`
	answers = []string{
		`data: {"candidates":[{"content":{"role":"model","parts":[{"functionCall":{"name":"get_item","args":{"key":"TST-1"},"id":"fc_1"},"thoughtSignature":"sig-1"}]},"finishReason":"STOP"}],` + usage + "}\n\n",
		`data: {"candidates":[{"content":{"role":"model","parts":[{"text":"It is "}]}}]}` + "\n\n" +
			`data: {"candidates":[{"content":{"role":"model","parts":[{"text":"started."}]},"finishReason":"STOP"}],` + usage + "}\n\n",
	}
	var chat struct{ ID string }
	if err := json.Unmarshal([]byte(s.call("member", "POST", "/pilot/sessions", "{}", 201)), &chat); err != nil {
		t.Fatal(err)
	}
	s.check(s.call("member", "POST", "/pilot/sessions/"+chat.ID+"/messages", `{"text":"How is TST-1?"}`, 200), true, `"item":"TST-1"`, `{"text":"It is "}`, `{"text":"started."}`, `"ending":""`)
	if len(requests) != 2 {
		t.Fatalf("Google was asked %d times", len(requests))
	}
	for _, one := range requests {
		if one.path != "/v1beta/models/gemini-helium:streamGenerateContent" || one.key != "4321" {
			t.Errorf("asked %s with the key …%s", one.path, one.key)
		}
	}
	s.check(requests[0].body, true, `"systemInstruction":{"parts":[{"text":"You are Pilot`, `"thinkingLevel":"high"`, `"functionDeclarations":[`, `"name":"get_item"`, "How is TST-1?")
	s.check(requests[0].body, false, "googleSearch", "AIza")
	s.check(requests[1].body, true, `{"functionCall":{"args":{"key":"TST-1"},"id":"fc_1","name":"get_item"},"thoughtSignature":"sig-1"}`, `{"functionResponse":{"id":"fc_1","name":"get_item","response":{"result":"`, "TST-1")
	// Each call counts its thinking as output and its cached input at the cache's price: 700 × $1.50, 300 × $0.075 and
	// 100 × $7.50 for a million.
	if n := s.number("SELECT count(*) FROM ai_usage WHERE provider='gemini' AND model='gemini-helium' AND status='done' AND effort='high' AND input_tokens=1000 AND output_tokens=100 AND cache_read_tokens=300 AND abs(cost-0.0018225)<1e-9 AND ai_account_id='" + account + "'"); n != 2 {
		t.Errorf("%d calls of Gemini were written down with their cost", n)
	}
	s.check(s.call("member", "GET", "/pilot/sessions/"+chat.ID, "", 200), true, "It is started.")

	// No other account is on, so chats are left without a model, as the tests after this one expect.
	s.call("owner", "POST", tasks+"/chat", `{"models":[]}`, 204)
	s.call("owner", "POST", accounts+"/"+account+"/remove", "", 204)
}
