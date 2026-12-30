package codehosts

import (
	"context"

	"kam/internal/core/codehosts/queries"
)

type (
	CodeHost            = queries.CodeHost
	ItemCodeLinksParams = queries.ItemCodeLinksParams
	ItemCodeLinksRow    = queries.ItemCodeLinksRow
)

func CodeHosts(ctx context.Context, db queries.DBTX) ([]CodeHost, error) {
	return queries.New(db).CodeHosts(ctx)
}

// AnyCodeHost says whether this kam is connected to a code host at all.
func AnyCodeHost(ctx context.Context, db queries.DBTX) (bool, error) {
	return queries.New(db).AnyCodeHost(ctx)
}

func DeleteOldCodeHostDeliveries(ctx context.Context, db queries.DBTX) error {
	return queries.New(db).DeleteOldCodeHostDeliveries(ctx)
}

func SweepCodeObjects(ctx context.Context, db queries.DBTX) (int64, error) {
	return queries.New(db).SweepCodeObjects(ctx)
}

// ItemCodeLinks are the links of an item at every host. The caller must still check each repository with the account
// of the person who looks.
func ItemCodeLinks(ctx context.Context, db queries.DBTX, arg ItemCodeLinksParams) ([]ItemCodeLinksRow, error) {
	return queries.New(db).ItemCodeLinks(ctx, arg)
}
