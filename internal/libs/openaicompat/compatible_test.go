package openaicompat

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"kam/internal/contracts/points/inference"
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
	if turn.Thinks == nil {
		turn.Thinks = func(bool) { t.Error("nothing was thought") }
	}
	return a.Chat(t.Context(), inference.Settings{Key: "k", Model: "m"}, turn)
}

func TestAsksForLessWhenTheModelCannotWriteAsMuch(t *testing.T) {
	var limits []int64
	a := service(t, &limits, `{"error":{"message":"max_tokens is too large: 32000. This model supports at most 16384."}}`,
		"data: {\"model\":\"m\",\"choices\":[{\"delta\":{\"content\":\"Done.\"},\"finish_reason\":\"stop\"}]}\n\ndata: [DONE]\n\n")
	reply, err := ask(t, a, inference.Turn{MaxTokens: 32_000})
	if err != nil || reply.Text != "Done." || !slices.Equal(limits, []int64{32_000, SmallLimit}) {
		t.Fatalf("%+v, %v, asked for %v", reply, err, limits)
	}
}

func TestKeepsWhatAReplyWroteBeforeItsLimit(t *testing.T) {
	var limits []int64
	a := service(t, &limits,
		"data: {\"model\":\"m\",\"choices\":[{\"delta\":{\"content\":\"Half of \",\"tool_calls\":[{\"index\":0,\"function\":{\"name\":\"get_item\",\"arguments\":\"{\\\"ke\"}}]},\"finish_reason\":\"length\"}]}\n\ndata: [DONE]\n\n",
		"data: {\"model\":\"m\",\"choices\":[{\"delta\":{},\"finish_reason\":\"length\"}]}\n\ndata: [DONE]\n\n")
	reply, err := ask(t, a, inference.Turn{MaxTokens: 100})
	if !errors.Is(err, inference.ErrCutOff) || !reply.Full || reply.Stop != "length" || string(reply.Content) != `[{"kind":"text","text":"Half of "}]` {
		t.Fatalf("%+v, %v", reply, err)
	}
	reply, err = ask(t, a, inference.Turn{MaxTokens: 100})
	if !errors.Is(err, inference.ErrCutOff) || !reply.Full || reply.Content != nil {
		t.Fatalf("%+v, %v", reply, err)
	}
}

func TestSaysWhenTheModelThinks(t *testing.T) {
	for name, field := range map[string]string{"some": "reasoning", "others": "reasoning_content"} {
		t.Run(name, func(t *testing.T) {
			var limits []int64
			chunk := func(delta string) string { return `data: {"model":"m","choices":[{"delta":{` + delta + `}}]}` + "\n\n" }
			a := service(t, &limits, chunk(`"content":"","`+field+`":"First"`)+chunk(`"`+field+`":" then"`)+chunk(`"content":"Done.","`+field+`":null`)+
				chunk(`"`+field+`":"Hm"`)+"data: [DONE]\n\n")
			var heard []any
			reply, err := ask(t, a, inference.Turn{MaxTokens: 100, Said: func(text string) { heard = append(heard, text) }, Thinks: func(now bool) { heard = append(heard, now) }})
			if err != nil || reply.Text != "Done." || !slices.Equal(heard, []any{true, false, "Done.", true, false}) {
				t.Fatalf("%v, %v", heard, err)
			}
		})
	}
}

func TestPassesOnlySummariesOfThoughts(t *testing.T) {
	var limits []int64
	chunk := func(delta string) string { return `data: {"model":"m","choices":[{"delta":{` + delta + `}}]}` + "\n\n" }
	answer := chunk(`"reasoning":"Raw","reasoning_details":[{"type":"reasoning.text","text":"Raw"}]`) + chunk(`"reasoning_content":"Raw"`) +
		chunk(`"reasoning_details":[{"type":"reasoning.summary","summary":"Compares "}]`) + chunk(`"reasoning_details":[{"type":"reasoning.summary","summary":"both."}]`) +
		chunk(`"content":"Done."`) + "data: [DONE]\n\n"
	heard := ""
	reply, err := ask(t, service(t, &limits, answer), inference.Turn{MaxTokens: 100, Said: func(string) {}, Thinks: func(bool) {}, Thought: func(text string) { heard += text }})
	if err != nil || heard != "Compares both." || strings.Contains(string(reply.Content), "Compares") {
		t.Fatalf("%q, %s, %v", heard, reply.Content, err)
	}
	if _, err := ask(t, service(t, &limits, answer), inference.Turn{MaxTokens: 100, Said: func(string) {}, Thinks: func(bool) {}}); err != nil {
		t.Fatal("without anyone to hear it", err)
	}
}
