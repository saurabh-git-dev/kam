package accounts

import (
	"context"

	"kam/internal/contracts/provider"
)

// Sealed are the saved secrets of signing in: the client secrets of providers, and people's authenticator apps.
func (s Service) Sealed(ctx context.Context) ([]provider.Sealed, error) {
	providers, err := s.Queries.SealedProviderSecrets(ctx)
	if err != nil {
		return nil, err
	}
	var sealed []provider.Sealed
	for _, row := range providers {
		sealed = append(sealed, provider.Sealed{What: "The client secret of the sign-in provider " + row.Name, Value: row.SealedSecret, Scope: SecretScope(row.ID)})
	}
	apps, err := s.Queries.SealedAppSteps(ctx)
	for _, row := range apps {
		sealed = append(sealed, provider.Sealed{What: "People's authenticator apps (they need a recovery code, or a reset of their two-step sign-in)", Value: row.SealedSecret, Scope: TwoStepScope(row.PersonID)})
	}
	return sealed, err
}
