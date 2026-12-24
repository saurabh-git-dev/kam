package ai

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"kam/internal/contracts/inference"
	"kam/internal/contracts/provider"
	"kam/internal/core/ai/queries"
	"kam/internal/core/app"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ErrNoPrice refuses to turn on a model whose use could not be counted in money.
var ErrNoPrice = errors.New("a model needs an input and an output price before it is turned on")

// Efforts are the levels a model may be asked to think at.
var Efforts = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}

// ProviderName is the name of a provider of AI models, or empty when kam has none of that kind.
func ProviderName(kind string) string {
	if _, ok := inference.Lookup(kind); !ok {
		return ""
	}
	if p, ok := provider.Lookup(inference.Models.Name, kind); ok {
		return p.About().Name
	}
	return ""
}

// Priced says whether what a model costs is known, which it must be before it is turned on.
func Priced(m inference.ModelInfo) bool { return m.InputPrice != nil && m.OutputPrice != nil }

// TEMPORARY (claude renamed to anthropic, Dec 2026): remove once every kam has started on a version with this rename. With it go adopt,
// inference.Renamed, the Formerly of the anthropic provider, the four queries after SealedKeysOf in ai.sql, the call in
// internal/app/start.go and its test in test/database/ai_chat_test.go.
// AdoptFormerKinds moves what was stored under a provider's former kinds to its own. A key is sealed with its kind, so
// each is opened with the old one and sealed again with the new. It runs when kam starts, before the registry fills.
func (s Service) AdoptFormerKinds(ctx context.Context) error {
	for _, one := range inference.Models.All() {
		model, _ := inference.Lookup(one.Kind)
		renamed, ok := model.(inference.Renamed)
		if !ok {
			continue
		}
		for _, former := range renamed.Formerly() {
			if err := s.adopt(ctx, former, one.Kind); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s Service) adopt(ctx context.Context, former, kind string) error {
	return s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		keys, err := q.SealedKeysOf(ctx, former)
		if err != nil {
			return err
		}
		for _, one := range keys {
			key, err := s.IntegrationCipher.Open(nil, nil, one.SealedKey, KeyScope(former))
			if err != nil {
				return app.ErrUnreadable
			}
			if err := q.MoveAIAccount(ctx, queries.MoveAIAccountParams{Provider: kind, SealedKey: s.seal(kind, string(key)), ID: one.ID}); err != nil {
				return err
			}
		}
		if err := q.MoveAIModels(ctx, queries.MoveAIModelsParams{Provider: kind, Former: former}); err != nil {
			return err
		}
		return q.MoveAIUsage(ctx, queries.MoveAIUsageParams{Provider: kind, Former: former})
	})
}

// FillRegistry gives every provider that has no model yet the ones it ships with. It runs when kam starts, so a
// provider added to the build has its models without a migration.
func (s Service) FillRegistry(ctx context.Context) error {
	have, err := s.Queries.AIModelProviders(ctx)
	if err != nil {
		return err
	}
	for _, one := range inference.Models.All() {
		if slices.Contains(have, one.Kind) {
			continue
		}
		if _, err := LoadDefaults(ctx, s.Queries, one.Kind); err != nil {
			return err
		}
	}
	return nil
}

// LoadDefaults adds the models a provider ships with that its registry does not have, and says how many. Those it
// has stay as they are.
func LoadDefaults(ctx context.Context, q *queries.Queries, kind string) (int, error) {
	model, ok := inference.Lookup(kind)
	if !ok {
		return 0, nil
	}
	added := 0
	for _, one := range model.Defaults() {
		row := addParams(kind, one, "default")
		row.Enabled = Priced(one)
		if _, err := q.AddAIModel(ctx, row); err == nil {
			added++
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return added, err
		}
	}
	return added, nil
}

func addParams(kind string, m inference.ModelInfo, origin string) queries.AddAIModelParams {
	return queries.AddAIModelParams{Provider: kind, Model: m.ID, Name: m.Name, ContextWindow: m.ContextWindow, MaxInputTokens: m.MaxInputTokens,
		MaxOutputTokens: m.MaxOutputTokens, EffortLevels: efforts(m.EffortLevels), Tools: m.Tools, Vision: m.Vision, InputPrice: m.InputPrice,
		OutputPrice: m.OutputPrice, CacheReadPrice: m.CacheReadPrice, CacheWritePrice: m.CacheWritePrice, PriceTiers: tiers(m.PriceTiers), Origin: origin}
}

// efforts keeps "not known" apart from "none": the first is no value at all.
func efforts(levels []string) []byte {
	if levels == nil {
		return nil
	}
	return encode(levels, "[]")
}

func tiers(list []inference.PriceTier) []byte { return encode(list, "[]") }

func encode[T any](list []T, empty string) []byte {
	if len(list) == 0 {
		return []byte(empty)
	}
	raw, err := json.Marshal(list)
	if err != nil {
		panic(err) // Numbers and strings always encode.
	}
	return raw
}

// Add puts a model in a provider's registry. It answers uuid.Nil when the provider has that model already.
func Add(ctx context.Context, q *queries.Queries, kind string, m inference.ModelInfo, enabled bool) (uuid.UUID, error) {
	if enabled && !Priced(m) {
		return uuid.Nil, ErrNoPrice
	}
	row := addParams(kind, m, "manual")
	row.Enabled = enabled
	id, err := q.AddAIModel(ctx, row)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, nil
	}
	return id, err
}

// Change saves what an admin set for a model. One whose price was taken away is turned off with it.
func Change(ctx context.Context, q *queries.Queries, kind string, id uuid.UUID, m inference.ModelInfo, enabled bool) (string, error) {
	return q.ChangeAIModel(ctx, queries.ChangeAIModelParams{ID: id, Provider: kind, Name: m.Name, ContextWindow: m.ContextWindow,
		MaxInputTokens: m.MaxInputTokens, MaxOutputTokens: m.MaxOutputTokens, EffortLevels: efforts(m.EffortLevels), Tools: m.Tools, Vision: m.Vision,
		InputPrice: m.InputPrice, OutputPrice: m.OutputPrice, CacheReadPrice: m.CacheReadPrice, CacheWritePrice: m.CacheWritePrice,
		PriceTiers: tiers(m.PriceTiers), Enabled: enabled && Priced(m)})
}
