package pilot

import (
	"context"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	aipoint "kam/internal/contracts/points/ai"
	"kam/internal/core/ai"
	"kam/internal/core/pilot/engine"
)

// ErrNoModel is the answer when a task has no model that can answer now.
var ErrNoModel = Refusal{409, "No model is available right now."}

// Providers are the ways to ask for a task, in the order to try them: its models, and for each the accounts that may
// run it. A chat and a summary ask one model only, and a collector the main models when it has none of its own. With an effort, each model thinks that hard when it can.
func (s Service) Providers(ctx context.Context, task, effort string) (engine.Providers, error) {
	out := engine.Providers{HTTP: s.AIHTTP}
	settings, err := s.Queries.Settings(ctx)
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

// SessionProviders asks the one model a chat uses. A chat has no fallback: a model that cannot answer now is no model.
func (s Service) SessionProviders(ctx context.Context, model uuid.UUID, effort string) (engine.Providers, error) {
	out := engine.Providers{HTTP: s.AIHTTP}
	settings, err := s.Queries.Settings(ctx)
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

// SessionModel is the model a chat asks: its own, else the one set for chats, with how hard it thinks.
func (s Service) SessionModel(ctx context.Context, own pgtype.UUID, effort string) (Chosen, error) {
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

// firstReads is what the model that answers a surface first reads: the session's own, else the first main one. It is nil
// when none can answer now.
func (s Service) firstReads(ctx context.Context, own *Chosen) ([]aipoint.ReadableFiles, error) {
	available, err := ai.AvailableModels(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	var list []Chosen
	if own != nil {
		list = []Chosen{*own}
	} else {
		set, err := chosen(ctx, s.Queries)
		if err != nil {
			return nil, err
		}
		list = set[TaskMain]
	}
	if models := taskModels(list, available); len(models) > 0 {
		return models[0].Reads, nil
	}
	return nil, nil
}

func (s Service) providersFor(ctx context.Context, out engine.Providers, models []TaskModel, effort string) (engine.Providers, error) {
	failed := map[uuid.UUID]bool{}
	if len(models) > 0 && models[0].ContextWindow != nil {
		out.Window = *models[0].ContextWindow
	}
	if len(models) > 0 {
		out.CompactAt = models[0].CompactAt
	}
	out.Reads = map[uuid.UUID][]aipoint.ReadableFiles{}
	for _, model := range models {
		out.Reads[model.ID] = model.Reads
		seats, err := s.AI.Seats(ctx, model.ID)
		if err != nil {
			return out, err
		}
		if effort != "" {
			model.Effort = fitEffort(effort, model.Available)
		}
		for _, seat := range seats {
			failed[seat.Account] = seat.Failed
			one := engine.Provider{Kind: seat.Provider, Key: seat.Key, Model: model.Model, Effort: model.Effort, Account: seat.Account, ModelID: model.ID}
			if model.MaxOutputTokens != nil {
				one.MaxOutput = int64(*model.MaxOutputTokens)
			}
			out.List = append(out.List, one)
		}
	}
	if len(out.List) == 0 {
		return out, ErrNoModel
	}
	out.Report = func(one engine.Provider, failure string, err error) {
		s.SaveIntegrationError(ctx, one.Kind, "Asking the model", engine.Explain(err))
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
