package ai

import (
	"context"
	"encoding/json"

	"kam/internal/contracts/inference"
	"kam/internal/core/ai/queries"

	"github.com/google/uuid"
)

// Available is a model that can answer now, with what a caller needs to choose it. A limit or an ability that is nil
// is not known.
type Available struct {
	ID              uuid.UUID `json:"id"`
	Provider        string    `json:"provider" enum:"@inference"`
	Model           string    `json:"model" doc:"The name the provider knows it by."`
	Name            string    `json:"name"`
	ContextWindow   *int32    `json:"contextWindow" nullable:"true"`
	MaxInputTokens  *int32    `json:"maxInputTokens" nullable:"true"`
	MaxOutputTokens *int32    `json:"maxOutputTokens" nullable:"true"`
	EffortLevels    []string  `json:"effortLevels" nullable:"true" enum:"none,minimal,low,medium,high,xhigh,max" doc:"Null when not known, empty when the model has none."`
	Tools           *bool     `json:"tools" nullable:"true"`
	Vision          *bool     `json:"vision" nullable:"true"`
}

// AvailableModels lists the models that are turned on and that an account which is on may use, of the providers this
// kam has. It is what other areas choose from.
func AvailableModels(ctx context.Context, db queries.DBTX) ([]Available, error) {
	rows, err := queries.New(db).AvailableAIModels(ctx)
	if err != nil {
		return nil, err
	}
	list := []Available{}
	for _, row := range rows {
		if _, ok := inference.Lookup(row.Provider); !ok {
			continue
		}
		one := Available{ID: row.ID, Provider: row.Provider, Model: row.Model, Name: row.Name, ContextWindow: row.ContextWindow,
			MaxInputTokens: row.MaxInputTokens, MaxOutputTokens: row.MaxOutputTokens, Tools: row.Tools, Vision: row.Vision}
		if row.EffortLevels != nil {
			one.EffortLevels = []string{}
			_ = json.Unmarshal(row.EffortLevels, &one.EffortLevels)
		}
		list = append(list, one)
	}
	return list, nil
}
