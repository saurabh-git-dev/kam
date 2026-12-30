package items

import (
	"context"
	"fmt"

	"kam/internal/core/items/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// DuplicateRefused is why an item can't be marked as a duplicate, to show the person.
type DuplicateRefused string

func (d DuplicateRefused) Error() string { return string(d) }

type DuplicateParams struct {
	Key                string
	Actor              uuid.UUID
	ItemID, OriginalID uuid.UUID
}

// Duplicate is what marking an item as a duplicate sets, and what of it is there already.
type Duplicate = queries.DuplicateToMarkRow

// CheckDuplicate reads what MarkDuplicate would do, or gives its refusal: a DuplicateRefused, or pgx.ErrNoRows when
// the actor can't change the item or one of the two is gone.
func CheckDuplicate(ctx context.Context, db queries.DBTX, arg DuplicateParams) (Duplicate, error) {
	row, err := queries.New(db).DuplicateToMark(ctx, queries.DuplicateToMarkParams{Key: arg.Key, Actor: arg.Actor, ItemID: arg.ItemID, OriginalID: arg.OriginalID})
	if err != nil {
		return row, err
	}
	refuse := func(format string, args ...any) (Duplicate, error) {
		return row, DuplicateRefused(fmt.Sprintf(format, args...))
	}
	switch {
	case !row.SameProject:
		return refuse("%s and %s are in different projects. Only a work item of the same project can be closed as a duplicate. A plain duplicate link can go to another project.", row.Item, row.Original)
	case row.OriginalOf != "":
		return refuse("%s is itself closed as a duplicate of %s.", row.Original, row.OriginalOf)
	case row.HasDuplicate != "":
		return refuse("%s is closed as a duplicate of %s, so %s can't be a duplicate itself.", row.HasDuplicate, row.Item, row.Item)
	case row.AlreadyOf != "":
		return refuse("%s is already a duplicate of %s. Remove that link first.", row.Item, row.AlreadyOf)
	case !row.ClosedID.Valid:
		return refuse("The project of %s has no cancelled status, which a duplicate gets.", row.Item)
	case !row.LabelID.Valid:
		return refuse("The project of %s no longer has its Duplicate label, which a duplicate gets.", row.Item)
	}
	return row, nil
}

// MarkDuplicate closes an item as the duplicate of another one: the link, the Duplicate label and a cancelled status
// together. It gives what was there before, for an undo. It needs a transaction.
func MarkDuplicate(ctx context.Context, tx pgx.Tx, arg DuplicateParams) (Duplicate, error) {
	found, err := CheckDuplicate(ctx, tx, arg)
	if err != nil || found.Marked {
		return found, err
	}
	_, err = queries.New(tx).ResolveDuplicate(ctx, queries.ResolveDuplicateParams{Key: arg.Key, Actor: arg.Actor, ItemID: arg.ItemID, OriginalID: arg.OriginalID, StateID: found.ClosedID.Bytes})
	return found, err
}

// UnlinkDuplicate takes back the link of MarkDuplicate, whatever the status of the item, and says whether it was
// still there. The label and the status stay. It needs a transaction.
func UnlinkDuplicate(ctx context.Context, tx pgx.Tx, arg DuplicateParams) (bool, error) {
	// The link is only locked while it says which of the two is the duplicate.
	if err := queries.New(tx).UnlockDuplicate(ctx, queries.UnlockDuplicateParams{Key: arg.Key, Actor: arg.Actor, ItemID: arg.ItemID, OriginalID: arg.OriginalID}); err != nil {
		return false, err
	}
	return SetRelation(ctx, tx, RelateParams{Key: arg.Key, Actor: arg.Actor, ItemID: arg.ItemID, OtherID: arg.OriginalID, Kind: "duplicate"}, false)
}
