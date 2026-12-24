package pilot

import (
	"context"
	"log"

	"kam/internal/core/pilot/assistant"

	"github.com/google/uuid"
)

// ErrNoModel is the answer when a task has no model that can answer now.
var ErrNoModel = Refusal{409, "No model is available right now."}

// Providers are the ways to ask for a task, in the order to try them: its models, and for each the accounts that may
// run it. A chat asks one model only. With an effort, each model thinks that hard when it can.
func (s Service) Providers(ctx context.Context, task, effort string) (assistant.Providers, error) {
	out := assistant.Providers{HTTP: s.ClaudeHTTP}
	settings, err := s.Queries.AISettings(ctx)
	if err != nil {
		return out, err
	}
	out.Instructions = settings.ChatInstructions
	models, err := s.TaskModels(ctx, task)
	if err != nil {
		return out, err
	}
	if task == TaskChat && len(models) > 1 {
		models = models[:1]
	}
	failed := map[uuid.UUID]bool{}
	for _, model := range models {
		seats, err := s.AI.Seats(ctx, model.ID)
		if err != nil {
			return out, err
		}
		if effort != "" {
			model.Effort = fitEffort(effort, model.Available)
		}
		for _, seat := range seats {
			failed[seat.Account] = seat.Failed
			out.List = append(out.List, assistant.Provider{Kind: seat.Provider, Key: seat.Key, Model: model.Model, Effort: model.Effort, Account: seat.Account, ModelID: model.ID})
		}
	}
	if len(out.List) == 0 {
		return out, ErrNoModel
	}
	out.Report = func(one assistant.Provider, failure string, err error) {
		s.NoteError(ctx, one.Kind, "Asking the model", assistant.Explain(err))
		// A model the provider does not have says nothing about the account.
		if failure == "model" || failure == "" && (err != nil || !failed[one.Account]) {
			return
		}
		failed[one.Account] = failure != ""
		s.AI.Report(ctx, one.Account, failure)
		if failure != "" {
			log.Printf("An AI account could not answer (%s, %s)", one.Kind, failure)
		}
	}
	return out, nil
}
