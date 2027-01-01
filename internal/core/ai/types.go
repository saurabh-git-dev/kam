package ai

import (
	"encoding/json"

	aipoint "kam/internal/contracts/points/ai"
	"kam/internal/core/ai/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// Model is one model of a provider's registry. A limit, an ability or a price that is null is not known.
type Model struct {
	ID              uuid.UUID               `json:"id"`
	Provider        string                  `json:"provider" enum:"@ai"`
	Model           string                  `json:"model" doc:"The name the provider knows it by."`
	Name            string                  `json:"name"`
	ContextWindow   *int32                  `json:"contextWindow" nullable:"true"`
	MaxInputTokens  *int32                  `json:"maxInputTokens" nullable:"true"`
	MaxOutputTokens *int32                  `json:"maxOutputTokens" nullable:"true"`
	CompactAt       *int32                  `json:"compactAt" nullable:"true" doc:"Tokens a chat on it may hold before it is summarised. Null uses 60% of the window, at most 200,000."`
	EffortLevels    []string                `json:"effortLevels" nullable:"true" enum:"none,minimal,low,medium,high,xhigh,max" doc:"Null when not known, empty when the model has none."`
	Tools           *bool                   `json:"tools" nullable:"true"`
	Reads           []aipoint.ReadableFiles `json:"reads" nullable:"true" doc:"The files it can be shown, by media type, with the limits its provider states. Null when not known: it is then shown text only."`
	InputPrice      *float64                `json:"inputPrice" nullable:"true" doc:"US dollars per million tokens, as every price here."`
	OutputPrice     *float64                `json:"outputPrice" nullable:"true"`
	CacheReadPrice  *float64                `json:"cacheReadPrice" nullable:"true"`
	CacheWritePrice *float64                `json:"cacheWritePrice" nullable:"true"`
	PriceTiers      []aipoint.PriceTier     `json:"priceTiers"`
	BuiltinTools    []BuiltinTool           `json:"builtinTools" nullable:"true" doc:"The tools the provider runs itself. Null when not known."`
	Enabled         bool                    `json:"enabled" doc:"Only a model with an input and an output price can be on."`
	Origin          string                  `json:"origin" enum:"default,provider,manual"`
	UpdatedAt       pgtype.Timestamptz      `json:"updatedAt"`
}

type ModelInput struct {
	Model           string                  `json:"model,omitempty" check:"max=200" doc:"Only when adding one; it cannot change."`
	Name            string                  `json:"name,omitempty" check:"max=200"`
	ContextWindow   *int32                  `json:"contextWindow,omitempty" check:"min=1,max=100000000"`
	MaxInputTokens  *int32                  `json:"maxInputTokens,omitempty" check:"min=1,max=100000000"`
	MaxOutputTokens *int32                  `json:"maxOutputTokens,omitempty" check:"min=1,max=100000000"`
	CompactAt       *int32                  `json:"compactAt,omitempty" check:"min=1000,max=100000000" doc:"No more than the context window."`
	EffortLevels    []string                `json:"effortLevels,omitempty" enum:"none,minimal,low,medium,high,xhigh,max" check:"max=7"`
	Tools           *bool                   `json:"tools,omitempty"`
	Reads           []aipoint.ReadableFiles `json:"reads,omitempty" check:"max=20" doc:"Left out, it is not known, and the model is shown text only."`
	InputPrice      *float64                `json:"inputPrice,omitempty" check:"min=0,max=100000"`
	OutputPrice     *float64                `json:"outputPrice,omitempty" check:"min=0,max=100000"`
	CacheReadPrice  *float64                `json:"cacheReadPrice,omitempty" check:"min=0,max=100000"`
	CacheWritePrice *float64                `json:"cacheWritePrice,omitempty" check:"min=0,max=100000"`
	PriceTiers      []aipoint.PriceTier     `json:"priceTiers,omitempty" check:"max=10"`
	BuiltinTools    []BuiltinTool           `json:"builtinTools,omitempty" check:"max=10" doc:"Left out, they are not known."`
	Enabled         bool                    `json:"enabled,omitempty"`
}

// BuiltinTool is a tool the provider runs itself, with what 1,000 calls of it cost on top of the tokens.
type BuiltinTool struct {
	Name            string   `json:"name" enum:"web_search,web_fetch"`
	PricePer1kCalls *float64 `json:"pricePer1kCalls,omitempty" nullable:"true" check:"min=0,max=100000" doc:"US dollars per 1,000 calls. None when the provider counts only tokens."`
}

func builtins(list []BuiltinTool) []aipoint.BuiltinTool {
	if list == nil {
		return nil
	}
	out := make([]aipoint.BuiltinTool, len(list))
	for i, one := range list {
		out[i] = aipoint.BuiltinTool{Name: one.Name, PricePer1kCalls: one.PricePer1kCalls}
	}
	return out
}

// readBuiltins reads the stored tools of a model, nil when they are not known.
func readBuiltins(raw []byte) []BuiltinTool {
	if raw == nil {
		return nil
	}
	list := []BuiltinTool{}
	_ = json.Unmarshal(raw, &list)
	return list
}

// readableFiles reads the stored files a model can be shown, nil when they are not known.
func readableFiles(raw []byte) []aipoint.ReadableFiles {
	if raw == nil {
		return nil
	}
	list := []aipoint.ReadableFiles{}
	_ = json.Unmarshal(raw, &list)
	return list
}

func (in ModelInput) info() aipoint.ModelInfo {
	return aipoint.ModelInfo{ID: in.Model, Name: in.Name, ContextWindow: in.ContextWindow, MaxInputTokens: in.MaxInputTokens,
		MaxOutputTokens: in.MaxOutputTokens, CompactAt: in.CompactAt, EffortLevels: in.EffortLevels, Tools: in.Tools, Reads: in.Reads, InputPrice: in.InputPrice,
		OutputPrice: in.OutputPrice, CacheReadPrice: in.CacheReadPrice, CacheWritePrice: in.CacheWritePrice, PriceTiers: in.PriceTiers,
		BuiltinTools: builtins(in.BuiltinTools)}
}

type AddModelAnswer struct {
	ID uuid.UUID `json:"id"`
}

type LoadDefaultsAnswer struct {
	Added int `json:"added" doc:"How many models were missing and are there now."`
}

func modelOf(row queries.AiModel) Model {
	m := Model{ID: row.ID, Provider: row.Provider, Model: row.Model, Name: row.Name, ContextWindow: row.ContextWindow,
		MaxInputTokens: row.MaxInputTokens, MaxOutputTokens: row.MaxOutputTokens, CompactAt: row.CompactAt, Tools: row.Tools, InputPrice: row.InputPrice,
		OutputPrice: row.OutputPrice, CacheReadPrice: row.CacheReadPrice, CacheWritePrice: row.CacheWritePrice, PriceTiers: []aipoint.PriceTier{},
		Enabled: row.Enabled, Origin: row.Origin, UpdatedAt: row.UpdatedAt}
	// What is stored was written by kam, so it always reads. No levels at all stay null, which means not known.
	if row.EffortLevels != nil {
		m.EffortLevels = []string{}
		_ = json.Unmarshal(row.EffortLevels, &m.EffortLevels)
	}
	_ = json.Unmarshal(row.PriceTiers, &m.PriceTiers)
	m.BuiltinTools = readBuiltins(row.BuiltinTools)
	m.Reads = readableFiles(row.Reads)
	return m
}

// Account is one key of a provider. The key itself is never sent back, only its last characters.
type Account struct {
	ID        uuid.UUID          `json:"id"`
	Provider  string             `json:"provider" enum:"@ai"`
	Name      string             `json:"name"`
	KeyHint   string             `json:"keyHint"`
	AllModels bool               `json:"allModels" doc:"Whether it may use every model of its provider, also those added later."`
	Models    []uuid.UUID        `json:"models" doc:"The models it may use when not all of them."`
	Enabled   bool               `json:"enabled"`
	Failure   string             `json:"failure" enum:",key,balance,busy,model,down" doc:"Why it could not answer last time, or empty."`
	FailedAt  pgtype.Timestamptz `json:"failedAt"`
}

type AccountInput struct {
	Name      string      `json:"name" check:"max=200" doc:"Up to 40 characters once spaces are tidied."`
	Key       string      `json:"key,omitempty" check:"max=400" doc:"20 to 300 characters without spaces. Needed for a new account; left out, the saved key stays."`
	AllModels bool        `json:"allModels,omitempty"`
	Models    []uuid.UUID `json:"models,omitempty" check:"max=1000"`
	Enabled   bool        `json:"enabled,omitempty"`
}

type AddAccountAnswer struct {
	ID uuid.UUID `json:"id"`
}

type OrderAccountsInput struct {
	Accounts []uuid.UUID `json:"accounts,omitempty" check:"max=1000"`
}
