package pilot

import (
	"context"
	"errors"
	"log"
	"math"
	"slices"

	"kam/internal/core/ai"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Compact is the request feature of a chat's summary.
const Compact = "compact"

// compactAt is how full a chat's model window may get before the next question summarises the chat first.
const compactAt = 0.8

// ChatChoice is a model a chat asks and how hard it thinks there. An empty effort is the model's own.
type ChatChoice struct {
	Model  uuid.UUID `json:"model"`
	Effort string    `json:"effort"`
}

// ChatChoices are the models a person may pick for a chat: those that can answer now and use Pilot's tools. The
// first one set for chats is what a new chat starts with, when it is one of them.
func (s Service) ChatChoices(ctx context.Context) ([]ai.Available, *ChatChoice, error) {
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
		return available, &ChatChoice{Model: list[0].ID, Effort: list[0].Effort}, nil
	}
	return available, nil, nil
}

// Full says whether a chat fills enough of a model's window to be summarised before the next question.
func Full(used *int32, window *int32) bool {
	return used != nil && window != nil && *window > 0 && float64(*used) >= compactAt*float64(*window)
}

// CompactChat writes a summary that stands for the chat so far: the model reads it in place of the messages before
// it, and the person still sees them. The models set for summaries write it.
func (s Service) CompactChat(ctx context.Context, who assistant.Caller, chat uuid.UUID) error {
	rows, err := s.Queries.AIMessages(ctx, queries.AIMessagesParams{ChatID: chat, Actor: who.Person})
	if err != nil {
		return err
	}
	if len(rows) == 0 || rows[len(rows)-1].Role == "summary" {
		return Refusal{409, "There is nothing new to summarise."}
	}
	history, _, _, err := s.ChatHistory(ctx, chat, who.Person, false, false)
	if err != nil {
		return err
	}
	transcript := assistant.Transcript(history)
	if transcript == "" {
		return Refusal{409, "There is nothing new to summarise."}
	}
	providers, err := s.Providers(ctx, TaskSummary, "")
	if err != nil {
		return err
	}
	asking, err := s.Begin(ctx, &providers, who, Request{Feature: Compact, Task: TaskSummary, Chat: chat})
	if err != nil {
		return err
	}
	answer, failure := providers.Complete(ctx, assistant.Request{System: assistant.CompactSystem, Prompt: transcript, MaxTokens: 8000})
	asking.End(ctx, Ended(failure))
	if failure != nil {
		return completeProblem(Compact, failure)
	}
	return s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if err := q.AddChatSummary(ctx, queries.AddChatSummaryParams{ChatID: chat, Content: assistant.Summary(answer.Text),
			CoversID: rows[len(rows)-1].ID, RequestID: asking.Request()}); err != nil {
			return err
		}
		// Until the next answer counts it, the chat is about as long as its summary.
		return q.EstimateChatContext(ctx, queries.EstimateChatContextParams{Tokens: estimate(len(answer.Text)), ID: chat})
	})
}

// estimate guesses the tokens of a text from its length, at about four bytes a token.
func estimate(bytes int) int32 { return int32(min(bytes/4, math.MaxInt32)) }

// ContextOf is how much of a model's window a chat fills: what its last answer counted, else a guess from the
// messages after its latest summary.
func ContextOf(counted *int32, rows []queries.AIMessagesRow) (tokens int32, estimated bool) {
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
	case errors.Is(failure, assistant.ErrKey):
		return Refusal{Status: 502, Message: KeyProblem}
	case errors.Is(failure, assistant.ErrDeclined):
		return Refusal{Status: 422, Message: "The AI declined to answer this."}
	case assistant.TooLong(failure):
		return errTooLong
	}
	log.Printf("AI request failed (%s, %s)", feature, assistant.Reason(failure))
	if assistant.Failure(failure) == "balance" {
		return Refusal{Status: 502, Message: BalanceProblem}
	}
	return Refusal{Status: 502, Message: "The AI did not answer. Try again shortly."}
}
