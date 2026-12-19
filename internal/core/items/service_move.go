package items

import (
	"context"
	"errors"
	"fmt"

	"kam/internal/core/items/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

// MoveToProject moves a work item to another project (ATL-268).
type MoveToProject struct {
	Key    string
	ItemID uuid.UUID
	Actor  uuid.UUID
	// Target is the key of the project it goes to.
	Target      string
	StateID     uuid.UUID
	LabelIDs    []uuid.UUID
	AssigneeIDs []uuid.UUID
	CycleID     pgtype.UUID
	ModuleID    pgtype.UUID
	// SkipRelations drops its links to other work, apart from those to its own sub-items.
	SkipRelations bool
	// LeaveSubItems keeps the sub-items where they are, without this parent.
	LeaveSubItems bool
}

// Moved says where the item is now.
type Moved struct {
	ID      uuid.UUID
	Project string
	Number  int64
	// SubItems are the new keys of the sub-items that moved with it.
	SubItems []string
	// Unwatched are the people who stopped following, because they can't see the target.
	Unwatched []string
}

func (m Moved) Key() string { return fmt.Sprintf("%s-%d", m.Project, m.Number) }

// MoveRefused is a reason to show the person.
type MoveRefused string

func (m MoveRefused) Error() string { return string(m) }

// MoveItemToProject moves the item, and its sub-items unless they stay, on the caller's transaction. The item keeps its
// id, comments, history, files, people who may still see it, priority, dates and links; its old key leads to it.
// pgx.ErrNoRows means the person can't change work in one of the two projects, or the item is gone or archived.
func MoveItemToProject(ctx context.Context, tx pgx.Tx, m MoveToProject) (Moved, error) {
	q := queries.New(tx)
	source, err := q.MoveSource(ctx, queries.MoveSourceParams{Key: m.Key, ItemID: m.ItemID, Target: m.Target, Actor: m.Actor, StateID: m.StateID})
	if err != nil {
		return Moved{}, err
	}
	if !source.StateFits {
		return Moved{}, MoveRefused("Pick a status of " + source.ToKey + ".")
	}
	if m.LeaveSubItems {
		if err := q.UnlinkChildren(ctx, queries.UnlinkChildrenParams{ItemID: source.ID, FromProject: source.FromProject}); err != nil {
			return Moved{}, err
		}
	}
	ids, err := q.MovingItems(ctx, queries.MovingItemsParams{ItemID: source.ID, FromProject: source.FromProject, WithChildren: !m.LeaveSubItems})
	if err != nil {
		return Moved{}, err
	}
	if m.SkipRelations {
		if err := q.DropRelations(ctx, ids); err != nil {
			return Moved{}, err
		}
	}
	rows, err := q.MoveItemsTo(ctx, queries.MoveItemsToParams{ItemID: source.ID, ItemIds: ids, FromProject: source.FromProject, ToProject: source.ToProject,
		StateID: m.StateID, CycleID: m.CycleID, ModuleID: m.ModuleID, LabelIds: nonNil(m.LabelIDs), Actor: m.Actor, FromKey: source.FromKey, ToKey: source.ToKey})
	var broken *pgconn.PgError
	if errors.As(err, &broken) && broken.Code == "23503" && (broken.ConstraintName == "work_items_project_id_cycle_id_fkey" || broken.ConstraintName == "work_items_project_id_module_id_fkey") {
		return Moved{}, MoveRefused("Pick a cycle and module of " + source.ToKey + ", or none.")
	}
	if err != nil {
		return Moved{}, err
	}
	if len(rows) != len(ids) {
		return Moved{}, errors.New("not every item moved")
	}
	if err := q.ChooseAssignees(ctx, queries.ChooseAssigneesParams{ItemIds: ids, ItemID: source.ID, AssigneeIds: nonNil(m.AssigneeIDs), ToProject: source.ToProject}); err != nil {
		return Moved{}, err
	}
	gone, err := q.DropWatchers(ctx, queries.DropWatchersParams{ItemIds: ids, ToProject: source.ToProject})
	if err != nil {
		return Moved{}, err
	}
	moved := Moved{ID: source.ID, Project: source.ToKey, Unwatched: gone}
	for _, row := range rows {
		if row.ID == source.ID {
			moved.Number = row.NewNumber
		} else {
			moved.SubItems = append(moved.SubItems, fmt.Sprintf("%s-%d", source.ToKey, row.NewNumber))
		}
	}
	return moved, nil
}

func nonNil(ids []uuid.UUID) []uuid.UUID {
	if ids == nil {
		return []uuid.UUID{}
	}
	return ids
}

// MoveToProject moves the item in a transaction of its own.
func (s Service) MoveToProject(ctx context.Context, m MoveToProject) (moved Moved, err error) {
	err = s.Tx(ctx, func(tx pgx.Tx) error {
		moved, err = MoveItemToProject(ctx, tx, m)
		return err
	})
	return moved, err
}
