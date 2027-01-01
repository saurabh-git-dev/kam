package board

import (
	"context"

	"kam/internal/core/board/queries"

	"github.com/google/uuid"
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

// CopyProjectSetupParams says which parts of the setup of project Source the new project Target gets. Actor must manage
// both.
type CopyProjectSetupParams struct {
	Source, Target, Actor uuid.UUID

	Statuses, Labels, Fields, Templates, BlockedRule bool
}

// CopyProjectSetup copies how a project is set up for its work into a new one. The new project may not have statuses or
// labels yet when those are copied.
func CopyProjectSetup(ctx context.Context, tx queries.DBTX, arg CopyProjectSetupParams) error {
	q := queries.New(tx)
	if arg.Statuses {
		if err := q.CopyStates(ctx, queries.CopyStatesParams{Source: arg.Source, Target: arg.Target, Actor: arg.Actor}); err != nil {
			return err
		}
	}
	if arg.Labels {
		if err := q.CopyLabels(ctx, queries.CopyLabelsParams{Source: arg.Source, Target: arg.Target, Actor: arg.Actor}); err != nil {
			return err
		}
	}
	if arg.Fields {
		if err := q.CopyFields(ctx, queries.CopyFieldsParams{Source: arg.Source, Target: arg.Target, Actor: arg.Actor}); err != nil {
			return err
		}
	}
	// After the labels, which the templates point to.
	if arg.Templates {
		if err := q.CopyTemplates(ctx, queries.CopyTemplatesParams{Source: arg.Source, Target: arg.Target, Actor: arg.Actor}); err != nil {
			return err
		}
	}
	if arg.BlockedRule {
		return q.CopyBlockedRule(ctx, queries.CopyBlockedRuleParams{Source: arg.Source, Target: arg.Target, Actor: arg.Actor})
	}
	return nil
}
