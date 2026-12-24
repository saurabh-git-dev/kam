package ai

import (
	"context"
	"encoding/json"
	"log"
	"time"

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

// Seat is an account that may run a model, with its key opened.
type Seat struct {
	Account             uuid.UUID
	Name, Provider, Key string
	// Failed is whether it could not answer last time.
	Failed bool
}

// Seats are the accounts to ask a model through, in the order to try them. An account whose saved key no longer
// opens is marked and left out.
func (s Service) Seats(ctx context.Context, model uuid.UUID) ([]Seat, error) {
	rows, err := s.Queries.AIAccountsFor(ctx, model)
	if err != nil {
		return nil, err
	}
	var seats []Seat
	for _, row := range rows {
		key, err := s.IntegrationCipher.Open(nil, nil, row.SealedKey, KeyScope(row.Provider))
		if err != nil {
			log.Printf("The saved key of an AI account of %s could not be opened", row.Provider)
			s.NoteError(ctx, row.Provider, "Opening the saved API key", err)
			if row.Failure != "key" {
				s.Report(ctx, row.ID, "key")
			}
			continue
		}
		seats = append(seats, Seat{Account: row.ID, Name: row.Name, Provider: row.Provider, Key: string(key), Failed: row.Failure != ""})
	}
	return seats, nil
}

// Report saves why an account could not answer, or with nothing that it answers again. It goes on when the request
// was cancelled.
func (s Service) Report(ctx context.Context, account uuid.UUID, failure string) {
	save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	if err := s.Queries.ReportAIAccount(save, queries.ReportAIAccountParams{ID: account, Failure: failure}); err != nil {
		log.Print("The state of an AI account could not be saved")
	}
}
