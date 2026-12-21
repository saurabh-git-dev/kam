package codehosts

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

func CodeHosts(ctx context.Context, db queries.DBTX) ([]CodeHost, error) {
	return queries.New(db).CodeHosts(ctx)
}

// AnyCodeHost says whether this kam is connected to a code host at all.
func AnyCodeHost(ctx context.Context, db queries.DBTX) (bool, error) {
	return queries.New(db).AnyCodeHost(ctx)
}

func ForgetCodeHostDeliveries(ctx context.Context, db queries.DBTX) error {
	return queries.New(db).ForgetCodeHostDeliveries(ctx)
}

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
