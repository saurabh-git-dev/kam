package pilot

import (
	"context"
	"log"

	"kam/internal/core/ai"
	"kam/internal/core/pilot/assistant"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// ErrNoModel is the answer when a task has no model that can answer now.
var ErrNoModel = Refusal{409, "No model is available right now."}

// Providers are the ways to ask for a task, in the order to try them: its models, and for each the accounts that may
// run it. A chat and a summary ask one model only, and a collector the main models when it has none of its own. With an effort, each model thinks that hard when it can.
func (s Service) Providers(ctx context.Context, task, effort string) (assistant.Providers, error) {
	out := assistant.Providers{HTTP: s.AIHTTP}
	settings, err := s.Queries.AISettings(ctx)
	if err != nil {
		return out, err
	}
	out.Instructions = settings.ChatInstructions
	listed := task
	if task == TaskSummary {
		listed = TaskMain
	}
	models, err := s.TaskModels(ctx, listed)
	if err != nil {
		return out, err
	}
	if task == TaskCollector && len(models) == 0 {
		if models, err = s.TaskModels(ctx, TaskMain); err != nil {
			return out, err
		}
	}
	if (task == TaskChat || task == TaskSummary) && len(models) > 1 {
		models = models[:1]
	}
	return s.providersFor(ctx, out, models, effort)
}

// ChatProviders asks the one model a chat uses. A chat has no fallback: a model that cannot answer now is no model.
func (s Service) ChatProviders(ctx context.Context, model uuid.UUID, effort string) (assistant.Providers, error) {
	out := assistant.Providers{HTTP: s.AIHTTP}
	settings, err := s.Queries.AISettings(ctx)
	if err != nil {
		return out, err
	}
	out.Instructions = settings.ChatInstructions
	available, err := ai.AvailableModels(ctx, s.DB)
	if err != nil {
		return out, err
	}
	models := taskModels([]Chosen{{Model: model, Effort: effort}}, available)
	return s.providersFor(ctx, out, models, "")
}

// ChatModel is the model a chat asks: its own, else the one set for chats, with how hard it thinks.
func (s Service) ChatModel(ctx context.Context, own pgtype.UUID, effort string) (Chosen, error) {
	if own.Valid {
		return Chosen{Model: own.Bytes, Effort: effort}, nil
	}
	set, err := chosen(ctx, s.Queries)
	if err != nil {
		return Chosen{}, err
	}
	if len(set[TaskChat]) == 0 {
		return Chosen{}, ErrNoModel
	}
	return set[TaskChat][0], nil
}

func (s Service) providersFor(ctx context.Context, out assistant.Providers, models []TaskModel, effort string) (assistant.Providers, error) {
	failed := map[uuid.UUID]bool{}
	if len(models) > 0 && models[0].ContextWindow != nil {
		out.Window = *models[0].ContextWindow
	}
	if len(models) > 0 {
		out.CompactAt = models[0].CompactAt
	}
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
			one := assistant.Provider{Kind: seat.Provider, Key: seat.Key, Model: model.Model, Effort: model.Effort, Account: seat.Account, ModelID: model.ID}
			if model.MaxOutputTokens != nil {
				one.MaxOutput = int64(*model.MaxOutputTokens)
			}
			out.List = append(out.List, one)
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
