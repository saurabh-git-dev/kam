package board

import (
	"context"

	"kam/internal/core/board/queries"
)

type (
	BoardStatesParams   = queries.BoardStatesParams
	BoardStatesRow      = queries.BoardStatesRow
	ListCyclesParams    = queries.ListCyclesParams
	ListCyclesRow       = queries.ListCyclesRow
	ProjectLabelsParams = queries.ProjectLabelsParams
	ProjectLabelsRow    = queries.ProjectLabelsRow
)

func BoardStates(ctx context.Context, db queries.DBTX, arg BoardStatesParams) ([]BoardStatesRow, error) {
	return queries.New(db).BoardStates(ctx, arg)
}

func ListCycles(ctx context.Context, db queries.DBTX, arg ListCyclesParams) ([]ListCyclesRow, error) {
	return queries.New(db).ListCycles(ctx, arg)
}

func ProjectLabels(ctx context.Context, db queries.DBTX, arg ProjectLabelsParams) ([]ProjectLabelsRow, error) {
	return queries.New(db).ProjectLabels(ctx, arg)
}
