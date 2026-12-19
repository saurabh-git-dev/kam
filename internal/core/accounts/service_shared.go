package accounts

// What other parts of kam may read and change in accounts. Each runs on db: the database, or the transaction
// of the caller's change.

import (
	"context"

	"kam/internal/core/accounts/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type (
	AddOIDCIdentityParams = queries.AddOIDCIdentityParams
	AddProviderRoleParams = queries.AddProviderRoleParams
	AllowPasswordParams   = queries.AllowPasswordParams
	ChangeAppParams       = queries.ChangeAppParams
	ChangeProviderParams  = queries.ChangeProviderParams
	CreateAppParams       = queries.CreateAppParams
	CreatePersonParams    = queries.CreatePersonParams
	CreateProviderParams  = queries.CreateProviderParams
	InvitePersonParams    = queries.InvitePersonParams
	Person                = queries.Person
	RemoveAppParams       = queries.RemoveAppParams
	SetRoleParams         = queries.SetRoleParams
	SignInProvider        = queries.SignInProvider
	UnlinkProviderParams  = queries.UnlinkProviderParams
)

func AddOIDCIdentity(ctx context.Context, db queries.DBTX, arg AddOIDCIdentityParams) error {
	return queries.New(db).AddOIDCIdentity(ctx, arg)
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
