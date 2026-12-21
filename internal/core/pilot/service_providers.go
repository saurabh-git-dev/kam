package pilot

import (
	"context"
	"errors"
	"log"
	"time"

	"kam/internal/contracts/inference"
	"kam/internal/contracts/provider"
	"kam/internal/core/app"
	"kam/internal/core/pilot/assistant"
	"kam/internal/core/pilot/queries"
	"kam/internal/platform/product"
)

func ProviderName(kind string) string {
	if _, ok := inference.Lookup(kind); !ok {
		return ""
	}
	if p, ok := provider.Lookup(inference.Models.Name, kind); ok {
		return p.About().Name
	}
	return ""
}

func KeyScope(kind string) []byte { return []byte(kind + "-key:" + app.SealScope) }

// Providers opens the keys. One that failed a moment ago is tried last, so people don't wait for it each time.
func (s Service) Providers(ctx context.Context) (assistant.Providers, error) {
	out := assistant.Providers{HTTP: s.ClaudeHTTP}
	settings, err := s.Queries.AISettings(ctx)
	if err != nil {
		return out, err
	}
	out.Instructions = settings.ChatInstructions
	rows, err := s.Queries.AIProviders(ctx)
	if err != nil {
		return out, err
	}
	var later []assistant.Provider
	failed := map[string]bool{}
	for _, row := range rows {
		if !row.Enabled {
			continue
		}
		key, err := s.IntegrationCipher.Open(nil, nil, row.SealedKey, KeyScope(row.Kind))
		if err != nil {
			log.Printf("The saved key of %s could not be opened", row.Kind)
			s.NoteError(ctx, row.Kind, "Opening the saved API key", err)
			if row.Failure != "key" {
				if err := s.Queries.ReportAIProvider(ctx, queries.ReportAIProviderParams{Kind: row.Kind, Failure: "key"}); err != nil {
					return out, err
				}
			}
			continue
		}
		one := assistant.Provider{Kind: row.Kind, Key: string(key), Model: row.Model}
		if failed[row.Kind] = row.Failure != ""; row.Failure != "" && time.Since(row.FailedAt.Time) < 5*time.Minute {
			later = append(later, one)
		} else {
			out.List = append(out.List, one)
		}
	}
	out.List = append(out.List, later...)
	if len(out.List) == 0 {
		return out, Refusal{409, "AI is turned off in this " + product.Name + "."}
	}
	out.Report = func(kind, failure string, err error) {
		s.NoteError(ctx, kind, "Asking the model", assistant.Explain(err))
		if failure == "" && (err != nil || !failed[kind]) {
			return
		}
		failed[kind] = failure != ""
		save, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		if err := s.Queries.ReportAIProvider(save, queries.ReportAIProviderParams{Kind: kind, Failure: failure}); err != nil {
			log.Print("The state of an AI provider could not be saved")
		}
		if failure != "" {
			log.Printf("An AI provider could not answer (%s, %s)", kind, failure)
		}
	}
	return out, nil
}

func ProviderError(kind string, err error) error {
	name := ProviderName(kind)
	switch {
	case errors.Is(err, assistant.ErrKey):
		return Refusal{422, name + " rejected this API key. Check it and try again."}
	case errors.Is(err, assistant.ErrModel), assistant.Failure(err) == "model":
		return Refusal{422, name + " does not have this model."}
	}
	return Refusal{502, product.Name + " could not check the key with " + name + ". Try again shortly."}
}

func (s Service) CheckProvider(ctx context.Context, one assistant.Provider) error {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	err := assistant.Providers{HTTP: s.ClaudeHTTP, List: []assistant.Provider{one}}.Check(ctx)
	if err != nil {
		s.NoteError(ctx, one.Kind, "Checking the key", assistant.Explain(err))
		return ProviderError(one.Kind, err)
	}
	return nil
}
