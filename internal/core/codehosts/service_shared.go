package codehosts

// What other parts of kam may read and change in codehosts. Each runs on db: the database, or the transaction
// of the caller's change.

import (
	"context"

	"kam/internal/core/codehosts/queries"

	"github.com/google/uuid"
)

type (
	CodeHost                  = queries.CodeHost
	ItemCodeLinksParams       = queries.ItemCodeLinksParams
	ItemCodeLinksRow          = queries.ItemCodeLinksRow
	ListItemGitHubLinksParams = queries.ListItemGitHubLinksParams
	ListItemGitHubLinksRow    = queries.ListItemGitHubLinksRow
)

// Keeps a host from being removed while something is saved for it.
// The host of this kind that is reached through an app.
func HostOfApp(ctx context.Context, db queries.DBTX, kind string) (uuid.UUID, error) {
	return queries.New(db).AppHost(ctx, kind)
}

// The hosts an admin connected with an account. Those reached through an app are AppHosts.
func CodeHosts(ctx context.Context, db queries.DBTX) ([]CodeHost, error) {
	return queries.New(db).CodeHosts(ctx)
}

func ForgetCodeHostDeliveries(ctx context.Context, db queries.DBTX) error {
	return queries.New(db).ForgetCodeHostDeliveries(ctx)
}

// SweepCodeObjects forgets what no item links to any more and no history names.
func SweepCodeObjects(ctx context.Context, db queries.DBTX) (int64, error) {
	return queries.New(db).SweepCodeObjects(ctx)
}

// The caller must still check each repository with the account of the person who looks. Hosts reached through an
// app are read apart.
func ItemCodeLinks(ctx context.Context, db queries.DBTX, arg ItemCodeLinksParams) ([]ItemCodeLinksRow, error) {
	return queries.New(db).ItemCodeLinks(ctx, arg)
}

func ListItemGitHubLinks(ctx context.Context, db queries.DBTX, arg ListItemGitHubLinksParams) ([]ListItemGitHubLinksRow, error) {
	return queries.New(db).ListItemGitHubLinks(ctx, arg)
}
