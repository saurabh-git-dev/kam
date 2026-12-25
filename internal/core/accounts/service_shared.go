package accounts

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"kam/internal/core/accounts/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type (
	AddProviderRoleParams   = queries.AddProviderRoleParams
	AddSignInIdentityParams = queries.AddSignInIdentityParams
	AllowPasswordParams     = queries.AllowPasswordParams
	ChangeAppParams         = queries.ChangeAppParams
	ChangeProviderParams    = queries.ChangeProviderParams
	CreateAppParams         = queries.CreateAppParams
	CreatePersonParams      = queries.CreatePersonParams
	CreateProviderParams    = queries.CreateProviderParams
	InvitePersonParams      = queries.InvitePersonParams
	Person                  = queries.Person
	RemoveAppParams         = queries.RemoveAppParams
	SetRoleParams           = queries.SetRoleParams
	SignInProvider          = queries.SignInProvider
	UnlinkProviderParams    = queries.UnlinkProviderParams
)

func AddSignInIdentity(ctx context.Context, db queries.DBTX, arg AddSignInIdentityParams) error {
	return queries.New(db).AddSignInIdentity(ctx, arg)
}

func AddProviderRole(ctx context.Context, db queries.DBTX, arg AddProviderRoleParams) error {
	return queries.New(db).AddProviderRole(ctx, arg)
}

// Without it, the password goes as well, and links to choose one stop working.
func AllowPassword(ctx context.Context, db queries.DBTX, arg AllowPasswordParams) error {
	return queries.New(db).AllowPassword(ctx, arg)
}

func ChangeApp(ctx context.Context, db queries.DBTX, arg ChangeAppParams) (pgtype.UUID, error) {
	return queries.New(db).ChangeApp(ctx, arg)
}

// Without a new secret the stored one stays.
func ChangeProvider(ctx context.Context, db queries.DBTX, arg ChangeProviderParams) (int64, error) {
	return queries.New(db).ChangeProvider(ctx, arg)
}

func CreateApp(ctx context.Context, db queries.DBTX, arg CreateAppParams) error {
	return queries.New(db).CreateApp(ctx, arg)
}

func CreatePerson(ctx context.Context, db queries.DBTX, arg CreatePersonParams) (uuid.UUID, error) {
	return queries.New(db).CreatePerson(ctx, arg)
}

func CreateProvider(ctx context.Context, db queries.DBTX, arg CreateProviderParams) (uuid.UUID, error) {
	return queries.New(db).CreateProvider(ctx, arg)
}

func DiscardSignInLeftovers(ctx context.Context, db queries.DBTX) error {
	return queries.New(db).DiscardSignInLeftovers(ctx)
}

func DropPasswordLinks(ctx context.Context, db queries.DBTX, personID uuid.UUID) error {
	return queries.New(db).DropPasswordLinks(ctx, personID)
}

func InvitePerson(ctx context.Context, db queries.DBTX, arg InvitePersonParams) error {
	return queries.New(db).InvitePerson(ctx, arg)
}

func MyTimeZone(ctx context.Context, db queries.DBTX, id uuid.UUID) (string, error) {
	return queries.New(db).MyTimeZone(ctx, id)
}

func PasswordAllowed(ctx context.Context, db queries.DBTX, id uuid.UUID) (bool, error) {
	return queries.New(db).PasswordAllowed(ctx, id)
}

// ProviderIssuer is the issuer of the provider with the name, or of the only one turned on when the name is empty.
func ProviderIssuer(ctx context.Context, db queries.DBTX, name string) (string, error) {
	providers, err := queries.New(db).ProviderIssuers(ctx)
	if err != nil {
		return "", err
	}
	names := make([]string, len(providers))
	for i, p := range providers {
		if strings.EqualFold(p.Name, name) || name == "" && len(providers) == 1 {
			return p.Issuer, nil
		}
		names[i] = p.Name
	}
	if len(providers) == 0 {
		return "", errors.New("no sign-in provider is turned on. Add one under Settings → Sign-in methods")
	}
	return "", fmt.Errorf("name the sign-in provider after the subject, one of: %s", strings.Join(names, ", "))
}

func PersonByEmail(ctx context.Context, db queries.DBTX, email string) (Person, error) {
	return queries.New(db).PersonByEmail(ctx, email)
}

// The account of a machine stays, so its name stays in the history of what it did.
func RemoveApp(ctx context.Context, db queries.DBTX, arg RemoveAppParams) (string, error) {
	return queries.New(db).RemoveApp(ctx, arg)
}

func RemoveTwoStep(ctx context.Context, db queries.DBTX, personID uuid.UUID) (int64, error) {
	return queries.New(db).RemoveTwoStep(ctx, personID)
}

// A change by hand counts as from kam. A provider that syncs roles sets its own again at the next sign-in.
func SetRole(ctx context.Context, db queries.DBTX, arg SetRoleParams) (int64, error) {
	return queries.New(db).SetRole(ctx, arg)
}

func ProviderByID(ctx context.Context, db queries.DBTX, id uuid.UUID) (SignInProvider, error) {
	return queries.New(db).SignInProvider(ctx, id)
}

// Apps that the person approved end as well, and so do their calendar link and unused password links.
func SignOutPerson(ctx context.Context, db queries.DBTX, id uuid.UUID) (int64, error) {
	return queries.New(db).SignOutPerson(ctx, id)
}

// The role stays, as one from kam.
func UnlinkProvider(ctx context.Context, db queries.DBTX, arg UnlinkProviderParams) (int32, error) {
	return queries.New(db).UnlinkProvider(ctx, arg)
}
