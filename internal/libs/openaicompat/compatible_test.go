package openaicompat

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"kam/internal/contracts/inference"
)

// service answers each request with the next of the answers, and keeps the limits it was asked for.
func service(t *testing.T, limits *[]int64, answers ...string) Adapter {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Limit int64 }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		*limits = append(*limits, body.Limit)
		next := answers[0]
		answers = answers[1:]
		if next[0] == '{' {
			w.WriteHeader(400)
		}
		_, _ = io.WriteString(w, next)
	}))
	t.Cleanup(server.Close)
	return Adapter{Address: server.URL, Limit: func(body map[string]any, limit int64) { body["limit"] = limit }}
}

func ask(t *testing.T, a Adapter, turn inference.Turn) (inference.Reply, error) {
	t.Helper()
	if turn.Said == nil {
		turn.Said = func(string) {}
	}
	return a.Chat(t.Context(), inference.Settings{Key: "k", Model: "m"}, turn)
}

func TestAsksForLessWhenTheModelCannotWriteAsMuch(t *testing.T) {
	var limits []int64
	a := service(t, &limits, `{"error":{"message":"max_tokens is too large: 32000. This model supports at most 16384."}}`,
		"data: {\"model\":\"m\",\"choices\":[{\"delta\":{\"content\":\"Done.\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	reply, err := ask(t, a, inference.Turn{MaxTokens: 32_000})
	if err != nil || reply.Text != "Done." || !slices.Equal(limits, []int64{32_000, smallLimit}) {
		t.Fatalf("%+v, %v, asked for %v", reply, err, limits)
	}
}
