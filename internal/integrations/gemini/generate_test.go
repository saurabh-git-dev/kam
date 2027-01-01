package gemini

import (
	"errors"
	"strings"
	"testing"

	"kam/internal/contracts/points/ai"
)

// One question asks for JSON only with a schema, and reads the answer without the summary of the thinking.
func TestCompleteAsksForAFormatOnlyWithASchema(t *testing.T) {
	answer := `{"candidates":[{"content":{"parts":[{"text":"Thinking.","thought":true},{"text":" Done. "}]},"finishReason":"STOP"}],"modelVersion":"gemini-helium",` +
		`"usageMetadata":{"promptTokenCount":50,"cachedContentTokenCount":20,"candidatesTokenCount":4,"thoughtsTokenCount":6}}`
	g := &google{t: t, answers: []string{answer, answer}}
	got, err := (Provider{}).Complete(t.Context(), g.settings("gemini-helium"), ai.Request{System: "Summarize.", Prompt: "Hi", MaxTokens: 100})
	if err != nil {
		t.Fatal(err)
	}
	if g.paths[0] != "POST /v1beta/models/gemini-helium:generateContent" ||
		g.bodies[0] != `{"contents":[{"role":"user","parts":[{"text":"Hi"}]}],"generationConfig":{"maxOutputTokens":100},"systemInstruction":{"parts":[{"text":"Summarize."}]}}` {
		t.Errorf("asked %s with %s", g.paths[0], g.bodies[0])
	}
	if got.Text != "Done." || got.Model != "gemini-helium" || got.Usage.Input != 50 || got.Usage.Output != 10 || got.Usage.CacheRead != 20 {
		t.Errorf("answer: %+v", got)
	}
	if _, err := (Provider{}).Complete(t.Context(), g.settings("gemini-helium"), ai.Request{Prompt: "Hi", MaxTokens: 100, Effort: "low", Schema: map[string]any{"type": "object"}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(g.bodies[1], `"generationConfig":{"maxOutputTokens":100,"responseJsonSchema":{"type":"object"},"responseMimeType":"application/json","thinkingConfig":{"thinkingLevel":"low"}}`) {
		t.Errorf("the schema or the effort was not sent: %s", g.bodies[1])
	}
}

func TestCompleteEndings(t *testing.T) {
	for name, test := range map[string]struct {
		answer string
		want   error
	}{
		"declined":       {`{"candidates":[{"content":{"parts":[{"text":"I"}]},"finishReason":"SAFETY"}],"usageMetadata":{"promptTokenCount":5,"candidatesTokenCount":1}}`, ai.ErrDeclined},
		"blocked":        {`{"promptFeedback":{"blockReason":"SAFETY"},"usageMetadata":{"promptTokenCount":5}}`, ai.ErrDeclined},
		"the limit":      {`{"candidates":[{"content":{"parts":[{"text":"So"}]},"finishReason":"MAX_TOKENS"}],"usageMetadata":{"promptTokenCount":5,"candidatesTokenCount":1}}`, ai.ErrCutOff},
		"only a thought": {`{"candidates":[{"content":{"parts":[{"text":"Hm","thought":true}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":5}}`, ai.ErrCutOff},
	} {
		g := &google{t: t, answers: []string{test.answer}}
		got, err := (Provider{}).Complete(t.Context(), g.settings("gemini-helium"), ai.Request{Prompt: "Hi", MaxTokens: 100})
		if !errors.Is(err, test.want) || got.Usage.Input != 5 {
			t.Errorf("%s: %v with %+v", name, err, got.Usage)
		}
	}
}

// A model that can't write as much as Pilot allows is asked once more for less.
func TestAsksAgainForAShorterAnswer(t *testing.T) {
	g := &google{t: t, answers: []string{
		`400 {"error":{"code":400,"message":"Invalid value at generation_config.max_output_tokens: must be at most 8192.","status":"INVALID_ARGUMENT"}}`,
		`{"candidates":[{"content":{"parts":[{"text":"Done."}]},"finishReason":"STOP"}]}`,
	}}
	if _, err := (Provider{}).Complete(t.Context(), g.settings("gemini-small"), ai.Request{Prompt: "Hi", MaxTokens: 32_000}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(g.bodies[0], `"maxOutputTokens":32000`) || !strings.Contains(g.bodies[1], `"maxOutputTokens":16000`) {
		t.Errorf("asked for %s, then %s", g.bodies[0], g.bodies[1])
	}
}

// The key is checked without tokens: by the model it is for, else by the list.
func TestCheck(t *testing.T) {
	g := &google{t: t, answers: []string{`{"name":"models/gemini-helium"}`, `{"models":[]}`,
		`404 {"error":{"code":404,"message":"models/gemini-9 is not found.","status":"NOT_FOUND"}}`,
		`400 {"error":{"code":400,"message":"API key not valid.","details":[{"reason":"API_KEY_INVALID"}]}}`}}
	if err := (Provider{}).Check(t.Context(), g.settings("gemini-helium")); err != nil {
		t.Error(err)
	}
	if err := (Provider{}).Check(t.Context(), g.settings("")); err != nil {
		t.Error(err)
	}
	if err := (Provider{}).Check(t.Context(), g.settings("gemini-9")); !errors.Is(err, ai.ErrModel) {
		t.Errorf("a model Google does not have gives %v", err)
	}
	if err := (Provider{}).Check(t.Context(), g.settings("")); !errors.Is(err, ai.ErrKey) {
		t.Errorf("a wrong key gives %v", err)
	}
	if got := strings.Join(g.paths, ", "); got != "GET /v1beta/models/gemini-helium, GET /v1beta/models?pageSize=1, GET /v1beta/models/gemini-9, GET /v1beta/models?pageSize=1" {
		t.Errorf("asked %s", got)
	}
}

// The list is every page of the models that answer, by their own names, with Google's limits.
func TestModels(t *testing.T) {
	g := &google{t: t, answers: []string{
		`{"models":[{"name":"models/gemini-helium","displayName":"Gemini Helium","inputTokenLimit":1048576,"outputTokenLimit":65536,"supportedGenerationMethods":["generateContent","countTokens"]},` +
			`{"name":"models/gemini-embedding-2","displayName":"Embedding","supportedGenerationMethods":["embedContent"]}],"nextPageToken":"p 2"}`,
		`{"models":[{"name":"models/gemini-4-carbon","displayName":"Gemini Carbon","supportedGenerationMethods":["generateContent"]}]}`,
	}}
	list, err := (Provider{}).Models(t.Context(), g.settings(""))
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != "gemini-4-carbon" || list[0].MaxOutputTokens != nil || list[1].Name != "Gemini Helium" || *list[1].MaxInputTokens != 1048576 || *list[1].MaxOutputTokens != 65536 {
		t.Errorf("models: %+v", list)
	}
	if _, ok := ai.FindReadable(list[0].Reads, "image/png"); !ok {
		t.Error("a listed model does not say what it reads")
	}
	if g.paths[1] != "GET /v1beta/models?pageSize=1000&pageToken=p+2" {
		t.Errorf("asked %s", g.paths[1])
	}
}
