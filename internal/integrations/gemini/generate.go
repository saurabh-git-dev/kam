package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"slices"
	"strings"

	"kam/internal/contracts/points/ai"
)

// levels are the thinking levels the API knows. kam's other efforts ask for none, and the model takes its own.
var levels = []string{"minimal", "low", "medium", "high", "xhigh"}

// request is the body of one request. The limit counts the model's thinking too.
func request(rules string, contents []content, limit int64, effort string, summary bool) map[string]any {
	config := map[string]any{"maxOutputTokens": limit}
	thinking := map[string]any{}
	if slices.Contains(levels, effort) {
		thinking["thinkingLevel"] = effort
	}
	if summary {
		thinking["includeThoughts"] = true
	}
	if len(thinking) > 0 {
		config["thinkingConfig"] = thinking
	}
	body := map[string]any{"contents": contents, "generationConfig": config}
	if rules != "" {
		body["systemInstruction"] = map[string]any{"parts": []any{map[string]any{"text": rules}}}
	}
	return body
}

// smallLimit is for a model that can't write as much as Pilot allows, which the API only says when asked for more.
const smallLimit = 16_000

func tooManyTokens(err error) bool {
	var refused *ai.APIError
	return errors.As(err, &refused) && refused.Status == 400 &&
		(strings.Contains(refused.Text, "maxOutputTokens") || strings.Contains(refused.Text, "max_output_tokens"))
}

// post sends a request to a model, and once more with a smaller limit when the model can't write as much.
func post(ctx context.Context, s ai.Settings, method string, body map[string]any) (io.ReadCloser, error) {
	path := "/models/" + url.PathEscape(s.Model) + ":" + method
	res, err := send(ctx, s, "POST", path, body)
	config := body["generationConfig"].(map[string]any)
	if tooManyTokens(err) && config["maxOutputTokens"].(int64) > smallLimit {
		config["maxOutputTokens"] = int64(smallLimit)
		res, err = send(ctx, s, "POST", path, body)
	}
	if err != nil {
		return nil, err
	}
	return res.Body, nil
}

// response is what the API answers, in full or as one piece of a stream.
type response struct {
	Candidates     []candidate
	PromptFeedback *struct{ BlockReason string }
	UsageMetadata  *struct {
		PromptTokenCount, ToolUsePromptTokenCount, CachedContentTokenCount int64
		CandidatesTokenCount, ThoughtsTokenCount                           int64
	}
	ModelVersion string
	// A stream that fails halfway says so in a piece of its own.
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
}

// usage counts the tokens of an answer. The API counts what a web tool read apart from the prompt, and the thinking
// apart from the answer; both are paid like the rest. It has no price for writing its cache.
func (r response) usage() ai.Usage {
	used := r.UsageMetadata
	if used == nil {
		return ai.Usage{}
	}
	return ai.Usage{Input: used.PromptTokenCount + used.ToolUsePromptTokenCount, Output: used.CandidatesTokenCount + used.ThoughtsTokenCount,
		CacheRead: used.CachedContentTokenCount}
}

type candidate struct {
	Content struct {
		Parts []json.RawMessage
	}
	FinishReason      string
	GroundingMetadata *struct {
		GroundingChunks []struct {
			Web struct{ URI, Title string }
		}
	}
}

// declined are the reasons to end that say the model, or Google, would not answer.
var declined = []string{"SAFETY", "RECITATION", "LANGUAGE", "BLOCKLIST", "PROHIBITED_CONTENT", "SPII", "IMAGE_SAFETY", "IMAGE_PROHIBITED_CONTENT",
	"IMAGE_RECITATION", "ESCALATION", "PUP_LIMITED_DISABLED"}

// stop is why the answer ended, in the API's words: what blocked the prompt, else the reason of the answer.
func (r response) stop() string {
	if r.PromptFeedback != nil && r.PromptFeedback.BlockReason != "" {
		return r.PromptFeedback.BlockReason
	}
	if len(r.Candidates) > 0 {
		return r.Candidates[0].FinishReason
	}
	return ""
}

// ended turns how an answer ended into an error: none when it is complete.
func (r response) ended() error {
	switch stop := r.stop(); {
	case r.Error != nil:
		// In the form of a refused request, which is how its words are read.
		text, _ := json.Marshal(map[string]any{"error": r.Error})
		return &ai.APIError{Status: r.Error.Code, Text: string(text)}
	case r.PromptFeedback != nil && r.PromptFeedback.BlockReason != "", slices.Contains(declined, stop):
		return ai.ErrDeclined
	case stop != "STOP":
		return ai.ErrCutOff
	}
	return nil
}

func (r response) full() bool { return r.stop() == "MAX_TOKENS" }

func (Provider) Complete(ctx context.Context, s ai.Settings, asked ai.Request) (ai.Answer, error) {
	body := request(asked.System, []content{{Role: "user", Parts: []any{textPart(asked.Prompt)}}}, asked.MaxTokens, asked.Effort, false)
	// Plain text asks for no format.
	if asked.Schema != nil {
		config := body["generationConfig"].(map[string]any)
		config["responseMimeType"], config["responseJsonSchema"] = "application/json", asked.Schema
	}
	got, err := post(ctx, s, "generateContent", body)
	if err != nil {
		return ai.Answer{}, err
	}
	defer got.Close()
	var r response
	if err := json.NewDecoder(io.LimitReader(got, 4<<20)).Decode(&r); err != nil {
		return ai.Answer{}, fmt.Errorf("read the answer: %w", err)
	}
	answer := ai.Answer{Model: r.ModelVersion, Usage: r.usage()}
	var text strings.Builder
	if len(r.Candidates) > 0 {
		for _, raw := range r.Candidates[0].Content.Parts {
			var one part
			if json.Unmarshal(raw, &one) == nil && !one.Thought {
				text.WriteString(one.Text)
			}
		}
	}
	answer.Text = strings.TrimSpace(text.String())
	if err := r.ended(); err != nil {
		return answer, err
	}
	if answer.Text == "" {
		return answer, ai.ErrCutOff
	}
	return answer, nil
}
