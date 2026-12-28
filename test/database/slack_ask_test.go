package database

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	slackapp "kam/deploy/slack"
	"kam/internal/core"
	"kam/internal/core/app"
	slackprovider "kam/internal/integrations/slack"
	slackkit "kam/internal/libs/slack"
	"kam/test/fakes"
)

// testSlackAsk asks with the slash command. The answer goes to the address that Slack gave for this one person.
func testSlackAsk(t *testing.T, s suggestionTest, script func(...string), sent func() []string) {
	secret := []byte("slack-signing-fixture")
	cipher := s.server.IntegrationCipher
	s.exec("INSERT INTO slack_workspace_connections(team_id,team_name,bot_id,encrypted_token,encrypted_signing_secret) VALUES ('T123','Test','B123',$1,$2)",
		cipher.Seal(nil, nil, []byte("xoxb-fixture"), slackprovider.TokenScope(app.SealScope)), cipher.Seal(nil, nil, secret, slackprovider.SigningScope(app.SealScope)))
	s.exec("INSERT INTO slack_account_links(person_id,team_id,slack_user_id) VALUES ($1,'T123','UMEMBER')", s.member)
	defer s.exec("DELETE FROM slack_workspace_connections")
	type message struct{ address, body string }
	answers := make(chan message, 5)
	old := slackkit.Client
	defer func() { slackkit.Client = old }()
	slackkit.Client = &http.Client{Transport: fakes.RegistrationTransport(func(req *http.Request) (*http.Response, error) {
		raw, _ := io.ReadAll(req.Body)
		answers <- message{req.URL.String(), string(raw)}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("ok"))}, nil
	})}
	handler := core.Handler(s.server)
	const back = "https://hooks.slack.com/commands/T123/456/abcDEF"
	ask := func(user, text, address string, want int) string {
		t.Helper()
		body := url.Values{"command": {slackapp.DefaultCommand}, "team_id": {"T123"}, "user_id": {user}, "text": {text}, "response_url": {address}}.Encode()
		req := httptest.NewRequest(http.MethodPost, "/api/webhooks/slack/commands", strings.NewReader(body))
		timestamp := strconv.FormatInt(time.Now().Unix(), 10)
		mac := hmac.New(sha256.New, secret)
		mac.Write([]byte("v0:" + timestamp + ":" + body))
		req.Header.Set("X-Slack-Request-Timestamp", timestamp)
		req.Header.Set("X-Slack-Signature", "v0="+hex.EncodeToString(mac.Sum(nil)))
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != want {
			t.Fatal(res.Code, res.Body)
		}
		return res.Body.String()
	}
	answer := func() message {
		t.Helper()
		select {
		case got := <-answers:
			return got
		case <-time.After(10 * time.Second):
			t.Fatal("no answer came")
		}
		return message{}
	}
	before, chats := len(sent()), s.number("SELECT count(*) FROM pilot_sessions")
	s.check(ask("UMEMBER", "ask", back, 200), true, "Write your question")
	s.check(ask("UNOBODY", "ask what is open?", back, 200), true, "Connect your kam account")
	ask("UMEMBER", "ask what is open?", "https://hooks.slack.com.example.test/commands/T123/456/abc", 400)
	ask("UMEMBER", "ask what is open?", "https://hooks.slack.com/commands/T999/456/abc", 400)

	script(scripted("tool_use", block{"tool", "get_item", `{"key":"TST-1"}`}), scripted("tool_use", block{"tool", "get_item", `{"key":"SEC-1"}`}),
		scripted("end_turn", block{"text", "**TST-1** is open, see [Guide](wiki:0ec12e4f-8138-4c9f-84fc-26a60f8488ae).", ""}))
	shown := ask("UMEMBER", "ask what is open &amp; late? "+strings.Repeat("please ", 60), back, 200)
	s.check(shown, true, "ephemeral", "Only you will see")
	got := answer()
	if got.address != back {
		t.Fatal(got.address)
	}
	s.check(got.body, true, `"response_type":"ephemeral"`, "You asked: what is open", "/wiki?page=0ec12e4f", "/pilot?chat=", "Only you can see this")
	all := sent()[before:]
	s.check(all[0], true, "what is open \\u0026 late?", "asked this in Slack", "may suggest changes: TST")
	// Only what this person may open.
	s.check(all[len(all)-1], false, "SEC checkout")
	if s.number("SELECT count(*) FROM ai_usage u JOIN pilot_request_calls c ON c.usage_id=u.id JOIN pilot_requests r ON r.id=c.request_id WHERE r.category='slack' AND r.kind='answer' AND u.status='done' AND u.input_tokens+u.output_tokens>0 AND u.provider='anthropic' AND r.person_id=$1", s.member) == 0 || s.number("SELECT count(*) FROM pilot_sessions") != chats+1 {
		t.Fatal("the question was not recorded")
	}
	// It is kept as one of the person's sessions in other places, not among their web chats.
	s.check(s.call("member", "GET", "/ai/chats", "", 200), false, "what is open")
	s.check(s.call("member", "GET", "/ai/chats?archived=true", "", 200), false, "what is open")
	s.check(s.call("member", "GET", "/ai/chats?sessions=true", "", 200), true, "what is open", `"place":"Slack"`)
	if s.number("SELECT count(*) FROM pilot_sessions WHERE surface='slack' AND archived_at IS NOT NULL") != 1 {
		t.Fatal("the Slack chat has no category")
	}

	// A failure is told too, and the question is held in its session, to run again or remove.
	script(scripted("refusal"))
	ask("UMEMBER", "ASK something odd", back, 200)
	s.check(answer().body, true, "can't help with this question")
	if s.number("SELECT count(*) FROM pilot_messages WHERE state='held' AND text LIKE '%something odd'") != 1 {
		t.Fatal("the question was not held")
	}
	numbers := s.call("owner", "GET", "/integrations/ai/numbers", "", 200)
	s.check(numbers, true, `"kind":"category","name":"slack"`, `"topic":"suggestion","name":"made"`)
	s.call("member", "GET", "/integrations/ai/numbers", "", 403)
}
