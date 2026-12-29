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

// testSessionModels: a chat asks the model its person picked, keeps it, shows how full the model's window is and what
// each answer used, and can be summarised so that the model reads the summary in place of what came before.
func testSessionModels(t *testing.T, s suggestionTest) {
	var prompts, replies []string
	old := s.server.AIHTTP.Transport
	defer func() { s.server.AIHTTP.Transport = old }()
	s.server.AIHTTP.Transport = fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		kind, body := "application/json", `{"id":"claude-opus-5-5","type":"model"}`
		if req.Method == http.MethodPost {
			raw, _ := io.ReadAll(req.Body)
			prompts = append(prompts, string(raw))
			if len(replies) == 0 {
				return nil, fmt.Errorf("no reply left")
			}
			body, replies = replies[0], replies[1:]
			if words, ok := strings.CutPrefix(body, "refused:"); ok {
				return &http.Response{StatusCode: 400, Header: http.Header{"Content-Type": {"application/json"}},
					Body: io.NopCloser(strings.NewReader(`{"type":"error","error":{"type":"invalid_request_error","message":"` + words + `"}}`)), Request: req}, nil
			}
			if strings.Contains(string(raw), `"stream":true`) {
				kind = "text/event-stream"
			}
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {kind}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})
	summary := func(text string) string {
		return fmt.Sprintf(`{"id":"msg_2","type":"message","role":"assistant","model":"claude-sonnet-5-6","stop_reason":"end_turn","content":[{"type":"text","text":%q}],"usage":{"input_tokens":500,"output_tokens":50,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}`, text)
	}
	var opus, sonnet string
	if err := s.db.QueryRow(t.Context(), "SELECT (SELECT id::text FROM ai_models WHERE provider='anthropic' AND model='claude-opus-5-5'),(SELECT id::text FROM ai_models WHERE provider='anthropic' AND model='claude-sonnet-5-6')").Scan(&opus, &sonnet); err != nil {
		t.Fatal(err)
	}
	s.exec("DELETE FROM pilot_task_models")
	s.exec("INSERT INTO pilot_task_models(task,model_id,effort,rank) VALUES ('chat',$1,'medium',1),('main',$2,'',1)", opus, sonnet)

	// The picker offers what can answer now, and a new chat starts with the model set for chats.
	s.check(s.call("member", "GET", "/pilot", "", 200), true, `"chatDefault":{"model":"`+opus+`","effort":"medium"}`, `"id":"`+sonnet+`"`)
	var chat struct{ ID string }
	if err := json.Unmarshal([]byte(s.call("member", "POST", "/pilot/sessions", "{}", 201)), &chat); err != nil {
		t.Fatal(err)
	}
	path := "/pilot/sessions/" + chat.ID
	s.check(s.call("member", "GET", path, "", 200), true, `"model":null`, `"contextTokens":0`, `"contextEstimated":true`)

	// A picked model is asked and kept; the chat then counts what its last call read.
	replies = []string{scripted("end_turn", block{"text", "TST-1 is started.", ""})}
	s.call("member", "POST", path+"/messages", `{"text":"How is TST-1?","model":"`+sonnet+`","effort":"low"}`, 200)
	s.check(prompts[0], true, `"model":"claude-sonnet-5-6"`)
	shown := s.call("member", "GET", path, "", 200)
	s.check(shown, true, `"model":"`+sonnet+`","effort":"low"`, `"contextEstimated":false`, `"used":{"tokens":`, `"model":"claude-opus-5-5"`)
	s.check(shown, false, `"contextTokens":0`)
	// Asked again without a model, the chat's own is asked.
	prompts, replies = nil, []string{scripted("end_turn", block{"text", "Jordan works on it.", ""})}
	s.call("member", "POST", path+"/messages", `{"text":"Who works on it?"}`, 200)
	s.check(prompts[0], true, `"model":"claude-sonnet-5-6"`)

	// A summary is written by the first general model from what each side wrote; the model then reads it in place.
	prompts, replies = nil, []string{summary("TST-1 is started; Jordan works on it.")}
	s.call("member", "POST", path+"/compact", "", 204)
	s.check(prompts[0], true, "Person: How is TST-1?", "Pilot: Jordan works on it.")
	s.check(prompts[0], false, "<context>")
	shown = s.call("member", "GET", path, "", 200)
	s.check(shown, true, `"role":"summary","parts":[{"text":"TST-1 is started; Jordan works on it."}]`, "How is TST-1?")
	s.check(s.call("member", "POST", path+"/compact", "", 409), true, "nothing new to summarise")
	if n := s.number("SELECT count(*) FROM pilot_requests WHERE session_id=$1 AND kind='compact' AND category='chat' AND status='done'", chat.ID); n != 1 {
		t.Fatal(n, "summary requests")
	}
	prompts, replies = nil, []string{scripted("end_turn", block{"text", "Nothing else.", ""})}
	s.call("member", "POST", path+"/messages", `{"text":"Anything else?"}`, 200)
	s.check(prompts[0], true, "TST-1 is started; Jordan works on it.", "Anything else?")
	s.check(prompts[0], false, "How is TST-1?")

	// A chat that fills most of its model's window is summarised before the next question.
	s.exec("UPDATE pilot_sessions SET context_tokens=900000 WHERE id=$1", chat.ID)
	prompts, replies = nil, []string{summary("All is said."), scripted("end_turn", block{"text", "Fine.", ""})}
	s.call("member", "POST", path+"/messages", `{"text":"And now?"}`, 200)
	if len(prompts) != 2 {
		t.Fatal(len(prompts), "calls")
	}
	s.check(prompts[1], true, "All is said.", "And now?")
	s.check(prompts[1], false, "Anything else?")

	// During an answer, a round that fills most of the model's window has the chat before the question summarised; the
	// question and the rounds of this answer stay, and the summary sits before the question.
	s.exec("UPDATE ai_models SET context_window=1100 WHERE id=$1", sonnet)
	s.exec("UPDATE pilot_sessions SET context_tokens=0 WHERE id=$1", chat.ID)
	prompts, replies = nil, []string{
		scripted("tool_use", block{"tool", "search_items", `{"query":"TST"}`}),
		summary("The chat until the question."),
		scripted("end_turn", block{"text", "Done looking.", ""}),
	}
	s.call("member", "POST", path+"/messages", `{"text":"Look it up"}`, 200)
	if len(prompts) != 3 {
		t.Fatal(len(prompts), "calls")
	}
	s.check(prompts[1], true, "Person: And now?", "Pilot: Fine.")
	s.check(prompts[1], false, "Look it up")
	s.check(prompts[2], true, "The chat until the question.", "Look it up", "search_items")
	s.check(prompts[2], false, "And now?")
	shown = s.call("member", "GET", path, "", 200)
	if before, after := strings.Index(shown, "The chat until the question."), strings.Index(shown, "Look it up"); before < 0 || before > after {
		t.Fatal("the summary is not shown before its question:", shown)
	}

	// A model that says the chat is too long for it has the chat summarised, and is asked again.
	prompts, replies = nil, []string{
		"refused:prompt is too long: 1200 tokens > 1100 maximum",
		summary("Everything until now."),
		scripted("end_turn", block{"text", "Short again.", ""}),
	}
	s.exec("UPDATE pilot_sessions SET context_tokens=0 WHERE id=$1", chat.ID)
	s.call("member", "POST", path+"/messages", `{"text":"Still there?"}`, 200)
	if len(prompts) != 3 {
		t.Fatal(len(prompts), "calls")
	}
	s.check(prompts[2], true, "Everything until now.", "Still there?")
	s.check(prompts[2], false, "Look it up")
	s.exec("UPDATE ai_models SET context_window=1000000 WHERE id=$1", sonnet)

	// A model that cannot answer now is no model: a chat has no fallback.
	s.exec("UPDATE ai_models SET enabled=false WHERE id=$1", sonnet)
	s.check(s.call("member", "POST", path+"/messages", `{"text":"Hi"}`, 409), true, "No model is available right now.")
	s.exec("UPDATE ai_models SET enabled=true WHERE id=$1", sonnet)
}
