package anthropic

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"kam/internal/contracts/points/inference"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

// A plain-text answer asks for no format, which the API refuses without a schema; a JSON one sends its schema.
func TestCompleteAsksForAFormatOnlyWithASchema(t *testing.T) {
	var sent string
	way := &http.Client{Transport: roundTrip(func(req *http.Request) (*http.Response, error) {
		raw, _ := io.ReadAll(req.Body)
		sent = string(raw)
		body := `{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","stop_reason":"end_turn","content":[{"type":"text","text":"Done."}],"usage":{"input_tokens":10,"output_tokens":2}}`
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})}
	settings := inference.Settings{HTTP: way, Key: "sk-ant-test"}
	if _, err := (Provider{}).Complete(t.Context(), settings, inference.Request{Prompt: "Hi", MaxTokens: 100}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(sent, `"format"`) || strings.Contains(sent, `"effort"`) {
		t.Fatal("plain text asked for a format or an effort:", sent)
	}
	schema := map[string]any{"type": "object"}
	if _, err := (Provider{}).Complete(t.Context(), settings, inference.Request{Prompt: "Hi", MaxTokens: 100, Effort: "low", Schema: schema}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sent, `"format":{"schema":{"type":"object"}`) || !strings.Contains(sent, `"effort":"low"`) {
		t.Fatal("the schema or the effort was not sent:", sent)
	}
}
