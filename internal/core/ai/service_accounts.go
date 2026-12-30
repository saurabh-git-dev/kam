package ai

import (
	"cmp"
	"context"
	"errors"
	"time"

	aipoint "kam/internal/contracts/points/ai"
	"kam/internal/contracts/provider"
	"kam/internal/core/ai/queries"
	"kam/internal/core/app"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/google/uuid"
)

// Refusal is an answer to the person, with the status it goes out with.
type Refusal struct {
	Status  int
	Message string
}

func (e Refusal) Error() string { return e.Message }

// KeyScope is what the key of an account is sealed with. Every account of a provider shares it.
func KeyScope(kind string) []byte { return []byte(kind + "-key:" + app.SealScope) }

func (s Service) seal(kind, key string) []byte {
	return s.IntegrationCipher.Seal(nil, nil, []byte(key), KeyScope(kind))
}

// Key opens the saved key of an account.
func (s Service) Key(ctx context.Context, q *queries.Queries, kind string, id uuid.UUID) (string, error) {
	sealed, err := q.AIAccountKey(ctx, queries.AIAccountKeyParams{ID: id, Provider: kind})
	if err != nil {
		return "", err
	}
	key, err := s.IntegrationCipher.Open(nil, nil, sealed, KeyScope(kind))
	if err != nil {
		return "", app.ErrUnreadable
	}
	return string(key), nil
}

// CheckKey asks the provider whether it takes a key. It uses no tokens.
func (s Service) CheckKey(ctx context.Context, kind, key string) error {
	model, ok := aipoint.Lookup(kind)
	if !ok {
		return Refusal{404, ""}
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	err := model.Check(ctx, aipoint.Settings{HTTP: s.AIHTTP, Key: key})
	if err == nil {
		return nil
	}
	s.SaveIntegrationError(ctx, kind, "Checking the key", aipoint.Explain(err))
	name := ProviderName(kind)
	if errors.Is(err, aipoint.ErrKey) {
		return Refusal{422, name + " rejected this API key. Check it and try again."}
	}
	return Refusal{502, product.Name + " could not check the key with " + name + ". Try again shortly."}
}

// Sealed lists the saved keys, for the check that the server's secret key still opens them.
func (s Service) Sealed(ctx context.Context) ([]provider.Sealed, error) {
	rows, err := s.Queries.SealedAIAccounts(ctx)
	if err != nil {
		return nil, err
	}
	sealed := make([]provider.Sealed, len(rows))
	for i, row := range rows {
		sealed[i] = provider.Sealed{What: "The API key of " + cmp.Or(ProviderName(row.Provider), row.Provider) + " (" + row.Name + ")",
			Value: row.SealedKey, Scope: KeyScope(row.Provider)}
	}
	return sealed, nil
}

// setModels replaces the models an account may use, and refuses one that is not of its provider.
func setModels(ctx context.Context, q *queries.Queries, id uuid.UUID, models []uuid.UUID) error {
	if err := q.ClearAIAccountModels(ctx, id); err != nil {
		return err
	}
	added, err := q.AddAIAccountModels(ctx, queries.AddAIAccountModelsParams{ID: id, Models: models})
	if err == nil && int(added) != len(models) {
		return support.Refusal("Choose models of this provider.")
	}
	return err
}
