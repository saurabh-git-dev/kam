package accounts

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	shared "kam/internal/core/app/queries"

	"kam/internal/contracts/auth"
	"kam/internal/core/accounts/queries"
	"kam/internal/platform/config"
	"kam/internal/platform/product"
	"kam/internal/platform/support"

	"github.com/jackc/pgx/v5"
)

// PrepareInstance copies sign-in settings from the environment once, and writes a setup code to the log while nobody can
// sign in as Root. Every start makes a new code, so an old log is of no use.
func (s Service) PrepareInstance(ctx context.Context, from config.SignIn) error {
	settings, err := s.Shared().InstanceSettings(ctx)
	if err != nil {
		return err
	}
	if !settings.Imported {
		if err := s.importSignIn(ctx, from); err != nil {
			return fmt.Errorf("copy sign-in settings from the environment: %w", err)
		}
	}
	if settings.HasRoot {
		return nil
	}
	code := support.Token()
	if err := s.Queries.SetSetupCode(ctx, support.Digest(code)); err != nil {
		return err
	}
	log.Printf("Nobody can sign in with the Root role yet. Give it to an account with the command \""+product.Name+" account root EMAIL\", or make a new account at %s/setup with this setup code: %s", s.Origin, code)
	return nil
}

// importSignIn turns the variables that older versions read into a provider in the settings.
func (s Service) importSignIn(ctx context.Context, from config.SignIn) error {
	issuer := from.Issuer
	return s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		changed, err := q.FinishImport(ctx, from.LocalLogin || issuer == "")
		if err != nil || changed == 0 || issuer == "" {
			return err
		}
		provider := queries.CreateProviderParams{Kind: auth.Kinds()[0], Name: "Single sign-on", Issuer: issuer, ClientID: from.ClientID, SyncRoles: true}
		if provider.ClientID == "" {
			return errors.New("KAM_OIDC_CLIENT_ID is required")
		}
		path, entries := "", []queries.AddProviderRoleParams{}
		if from.Mode == "keycloak" {
			provider.Name = "Keycloak"
			if path, entries, err = keycloakRoles(from); err != nil {
				return err
			}
		}
		id, err := q.CreateProvider(ctx, provider)
		if err != nil {
			return err
		}
		change := queries.ChangeProviderParams{ID: id, Name: provider.Name, Issuer: issuer, ClientID: provider.ClientID, Scopes: "openid profile email", RolesPath: path, Enabled: true, SyncRoles: true, RequiredRoles: []string{}}
		if secret := from.ClientSecret; secret != "" {
			change.SealedSecret = s.IntegrationCipher.Seal(nil, nil, []byte(secret), SecretScope(id))
		}
		if _, err := q.ChangeProvider(ctx, change); err != nil {
			return err
		}
		for i, entry := range entries {
			entry.ProviderID, entry.Position = id, int32(i)
			if err := q.AddProviderRole(ctx, entry); err != nil {
				return err
			}
		}
		return s.Shared().WithTx(tx).AddHistory(ctx, shared.AddHistoryParams{Actor: product.Name, Action: "Copied the sign-in provider from the environment", Detail: provider.Name})
	})
}

// keycloakRoles reads entries such as realm:admins and client:editors.
func keycloakRoles(from config.SignIn) (path string, entries []queries.AddProviderRoleParams, err error) {
	client := from.ClientID
	if from.KeycloakClient != "" {
		client = from.KeycloakClient
	}
	paths := map[string]string{"realm": "realm_access.roles", "client": `resource_access."` + client + `".roles`}
	given := map[string]bool{}
	for _, one := range []struct{ names, role string }{{from.KeycloakAdmin, "admin"}, {from.KeycloakMember, "member"}} {
		for part := range strings.SplitSeq(one.names, ",") {
			kind, value, ok := strings.Cut(strings.TrimSpace(part), ":")
			if !ok || value == "" || paths[kind] == "" || given[kind+value] {
				continue
			}
			if path != "" && path != paths[kind] {
				// One table cannot tell a realm role from a client role of the same name.
				return "", nil, errors.New("KAM_KEYCLOAK_ADMIN_ROLES and KAM_KEYCLOAK_MEMBER_ROLES use both realm and client roles. Keep one kind")
			}
			path, given[kind+value] = paths[kind], true
			entries = append(entries, queries.AddProviderRoleParams{Value: value, Role: one.role})
		}
	}
	return path, entries, nil
}
