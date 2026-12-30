package pilot

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math"
	"slices"

	"kam/internal/core/ai"
	"kam/internal/core/pilot/engine"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// SessionChoice is a model a chat asks and how hard it thinks there. An empty effort is the model's own.
type SessionChoice struct {
	Model  uuid.UUID `json:"model"`
	Effort string    `json:"effort"`
}

// SessionChoices are the models a person may pick for a chat: those that can answer now and use Pilot's tools. The
// first one set for chats is what a new chat starts with, when it is one of them.
func (s Service) SessionChoices(ctx context.Context) ([]ai.Available, *SessionChoice, error) {
	available, err := ai.AvailableModels(ctx, s.DB)
	if err != nil {
		return nil, nil, err
	}
	available = slices.DeleteFunc(available, func(m ai.Available) bool { return m.Tools != nil && !*m.Tools })
	set, err := chosen(ctx, s.Queries)
	if err != nil {
		return nil, nil, err
	}
	if list := taskModels(set[TaskChat], available); len(list) > 0 {
		return available, &SessionChoice{Model: list[0].ID, Effort: list[0].Effort}, nil
	}
	return available, nil, nil
}

// Full says whether a chat holds as many tokens as its model says a chat may, so that it is summarised before the
// next question. A model that says nothing is never full.
func Full(used *int32, compactAt int32) bool {
	return used != nil && compactAt > 0 && *used >= compactAt
}

// CompactSession writes a summary that stands for the chat so far: the model reads it in place of the messages before
// it, and the person still sees them. The models set for summaries write it.
func (s Service) CompactSession(ctx context.Context, who engine.Caller, session uuid.UUID) error {
	rows, err := s.Queries.Messages(ctx, queries.MessagesParams{SessionID: session, Actor: who.Person})
	if err != nil {
		return err
	}
	if len(rows) == 0 || rows[len(rows)-1].Role == "summary" {
		return Refusal{409, "There is nothing new to summarise."}
	}
	providers, err := s.Providers(ctx, TaskSummary, "")
	if err != nil {
		return err
	}
	asking, err := s.Begin(ctx, &providers, who, Request{Kind: KindCompact, Chat: session})
	if err != nil {
		return err
	}
	_, err = s.summarise(ctx, &providers, asking, session, rows, rows[len(rows)-1].ID)
	asking.End(ctx, Ended(err))
	return err
}

// summarise writes the summary of a chat's messages up to and with upTo, for the request asking. A chat longer than
// the summary models can read at once is summarised a part at a time, each part with the summary until then.
func (s Service) summarise(ctx context.Context, providers *engine.Providers, asking *Asking, session uuid.UUID,
	rows []queries.MessagesRow, upTo int64) (json.RawMessage, error) {
	at := slices.IndexFunc(rows, func(r queries.MessagesRow) bool { return r.ID == upTo })
	history, _ := historyOf(rows[:at+1])
	transcript := engine.Transcript(history)
	if transcript == "" {
		return nil, Refusal{409, "There is nothing new to summarise."}
	}
	room, err := s.summaryRoom(ctx)
	if err != nil {
		return nil, err
	}
	summary := ""
	for _, part := range engine.Chunks(transcript, room) {
		prompt := part
		if summary != "" {
			prompt = engine.SoFar(summary, part)
		}
		answer, failure := providers.Complete(ctx, engine.Request{System: engine.CompactSystem, Prompt: prompt, MaxTokens: summaryTokens})
		if failure != nil {
			return nil, completeProblem(KindCompact, failure)
		}
		summary = answer.Text
	}
	content := engine.Summary(summary)
	// Until the next answer counts it, the chat is about as long as its summary and the messages after it.
	after := 0
	for _, row := range rows[at+1:] {
		after += len(row.Content)
	}
	return content, s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if err := q.AddSessionSummary(ctx, queries.AddSessionSummaryParams{SessionID: session, Content: content, CoversID: upTo, RequestID: asking.Request()}); err != nil {
			return err
		}
		return q.EstimateSessionContext(ctx, queries.EstimateSessionContextParams{Tokens: estimate(len(summary) + after), ID: session})
	})
}

// summaryTokens is the longest summary a model may write.
const summaryTokens = 8000

// summaryRoom is how much of a transcript, in bytes, the smallest window among the summary models takes in one
// call, with room left for the instructions, the summary until then and the new one. 0 is no limit, when no window
// is known.
func (s Service) summaryRoom(ctx context.Context) (int, error) {
	available, err := ai.AvailableModels(ctx, s.DB)
	if err != nil {
		return 0, err
	}
	set, err := chosen(ctx, s.Queries)
	if err != nil {
		return 0, err
	}
	smallest := 0
	// A summary asks the first general model only.
	models := taskModels(set[TaskMain], available)
	for _, m := range models[:min(1, len(models))] {
		if w := m.ContextWindow; w != nil && *w > 0 && (smallest == 0 || int(*w) < smallest) {
			smallest = int(*w)
		}
	}
	if smallest == 0 {
		return 0, nil
	}
	// Two summaries and the instructions stay out of the part.
	return max(smallest-3*summaryTokens, smallest/4) * bytesPerToken, nil
}

// estimate guesses the tokens of a text from its length, at about four bytes a token.
func estimate(bytes int) int32 { return int32(min(bytes/4, math.MaxInt32)) }

// bytesPerToken is how much text a token holds at the least, to keep what is sent within a window.
const bytesPerToken = 3

// ContextOf is how much of a model's window a chat fills: what its last answer counted, else a guess from the
// messages after its latest summary.
func ContextOf(counted *int32, rows []queries.MessagesRow) (tokens int32, estimated bool) {
	if counted != nil {
		return *counted, false
	}
	size := 0
	for _, row := range rows {
		if row.Role == "summary" {
			size = 0
		}
		size += len(row.Content)
	}
	return estimate(size), true
}

// completeProblem says why a single call to the model did not answer, in words for the person.
func completeProblem(feature string, failure error) error {
	switch {
	case errors.Is(failure, engine.ErrKey):
		return Refusal{Status: 502, Message: KeyProblem}
	case errors.Is(failure, engine.ErrDeclined):
		return Refusal{Status: 422, Message: "The AI declined to answer this."}
	case engine.TooLong(failure):
		return errTooLong
	}
	log.Printf("AI request failed (%s, %s)", feature, engine.Reason(failure))
	if engine.Failure(failure) == "balance" {
		return Refusal{Status: 502, Message: BalanceProblem}
	}
	return Refusal{Status: 502, Message: "The AI did not answer. Try again shortly."}
}
