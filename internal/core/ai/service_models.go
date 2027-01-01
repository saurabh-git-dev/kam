package ai

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	aipoint "kam/internal/contracts/points/ai"
	"kam/internal/contracts/provider"
	"kam/internal/core/ai/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ErrNoPrice refuses to turn on a model whose use could not be counted in money.
var ErrNoPrice = errors.New("a model needs an input and an output price before it is turned on")

// Efforts are the levels a model may be asked to think at.
var Efforts = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}

// ProviderName is the name of a provider of AI models, or empty when kam has none of that kind.
func ProviderName(kind string) string {
	if _, ok := aipoint.Lookup(kind); !ok {
		return ""
	}
	if p, ok := provider.Lookup(aipoint.Models.Name, kind); ok {
		return p.About().Name
	}
	return ""
}

// Priced says whether what a model costs is known, which it must be before it is turned on.
func Priced(m aipoint.ModelInfo) bool { return m.InputPrice != nil && m.OutputPrice != nil }

// FillRegistry gives every provider that has no model yet the ones it ships with. It runs when kam starts, so a
// provider added to the build has its models without a migration.
func (s Service) FillRegistry(ctx context.Context) error {
	have, err := s.Queries.AIModelProviders(ctx)
	if err != nil {
		return err
	}
	for _, one := range aipoint.Models.All() {
		if !slices.Contains(have, one.Kind) {
			if _, err := LoadDefaults(ctx, s.Queries, one.Kind); err != nil {
				return err
			}
		}
		// Models saved before kam knew built-in tools learn them from the defaults of the same name.
		for _, m := range one.Impl.Defaults() {
			// The same for where a chat is summarised. One an admin emptied gets the default back at the next start.
			if m.CompactAt != nil {
				if err := s.Queries.FillAIModelCompactAt(ctx, queries.FillAIModelCompactAtParams{Provider: one.Kind, Model: m.ID, CompactAt: *m.CompactAt}); err != nil {
					return err
				}
			}
			if m.BuiltinTools == nil {
				continue
			}
			err := s.Queries.FillAIModelTools(ctx, queries.FillAIModelToolsParams{Provider: one.Kind, Model: m.ID, BuiltinTools: builtinTools(m.BuiltinTools)})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// LoadDefaults adds the models a provider ships with that its registry does not have, and says how many. Those it
// has stay as they are.
func LoadDefaults(ctx context.Context, q *queries.Queries, kind string) (int, error) {
	model, ok := aipoint.Lookup(kind)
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

func addParams(kind string, m aipoint.ModelInfo, origin string) queries.AddAIModelParams {
	return queries.AddAIModelParams{Provider: kind, Model: m.ID, Name: m.Name, ContextWindow: m.ContextWindow, MaxInputTokens: m.MaxInputTokens,
		MaxOutputTokens: m.MaxOutputTokens, EffortLevels: efforts(m.EffortLevels), Tools: m.Tools, Reads: reads(m.Reads), InputPrice: m.InputPrice,
		OutputPrice: m.OutputPrice, CacheReadPrice: m.CacheReadPrice, CacheWritePrice: m.CacheWritePrice, PriceTiers: tiers(m.PriceTiers), Origin: origin,
		BuiltinTools: builtinTools(m.BuiltinTools), CompactAt: m.CompactAt}
}

// reads keeps "not known" apart from "none", as efforts does.
func reads(list []aipoint.ReadableFiles) []byte {
	if list == nil {
		return nil
	}
	return encode(list, "[]")
}

// builtinTools keeps "not known" apart from "none", as efforts does.
func builtinTools(list []aipoint.BuiltinTool) []byte {
	if list == nil {
		return nil
	}
	return encode(list, "[]")
}

// efforts keeps "not known" apart from "none": the first is no value at all.
func efforts(levels []string) []byte {
	if levels == nil {
		return nil
	}
	return encode(levels, "[]")
}

func tiers(list []aipoint.PriceTier) []byte { return encode(list, "[]") }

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
func Add(ctx context.Context, q *queries.Queries, kind string, m aipoint.ModelInfo, enabled bool) (uuid.UUID, error) {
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
func Change(ctx context.Context, q *queries.Queries, kind string, id uuid.UUID, m aipoint.ModelInfo, enabled bool) (string, error) {
	return q.ChangeAIModel(ctx, queries.ChangeAIModelParams{ID: id, Provider: kind, Name: m.Name, ContextWindow: m.ContextWindow,
		MaxInputTokens: m.MaxInputTokens, MaxOutputTokens: m.MaxOutputTokens, EffortLevels: efforts(m.EffortLevels), Tools: m.Tools, Reads: reads(m.Reads),
		InputPrice: m.InputPrice, OutputPrice: m.OutputPrice, CacheReadPrice: m.CacheReadPrice, CacheWritePrice: m.CacheWritePrice,
		PriceTiers: tiers(m.PriceTiers), BuiltinTools: builtinTools(m.BuiltinTools), CompactAt: m.CompactAt, Enabled: enabled && Priced(m)})
}
