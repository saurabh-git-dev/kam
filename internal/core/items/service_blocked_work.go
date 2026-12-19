package items

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"kam/internal/core/items/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// BlockedWork says why items were not completed: something that has to be done first is still open.
type BlockedWork struct {
	Rule  string        `json:"rule"`
	Items []blockedItem `json:"items"`
}

type blockedItem struct {
	Key      string        `json:"key"`
	Blockers []openBlocker `json:"blockers"`
	// Hidden counts the blockers that the person cannot open.
	Hidden int `json:"hidden"`
}

type openBlocker struct {
	Key   string `json:"key"`
	Title string `json:"title"`
}

func (e *BlockedWork) Error() string {
	if len(e.Items) != 1 {
		return fmt.Sprintf("%d items are blocked by open work.", len(e.Items))
	}
	item := e.Items[0]
	names := []string{}
	for _, one := range item.Blockers {
		names = append(names, one.Key)
	}
	if item.Hidden == 1 {
		names = append(names, "an item that you can't open")
	} else if item.Hidden > 1 {
		names = append(names, fmt.Sprintf("%d items that you can't open", item.Hidden))
	}
	text := names[0]
	if last := len(names) - 1; last > 0 {
		text = strings.Join(names[:last], ", ") + " and " + names[last]
	}
	return item.Key + " is blocked by " + text + "."
}

// MoveItems changes the status of items. Every way to do that comes through here, so the rule of the project for
// blocked work is the same everywhere. With anyway, a warning has been read and accepted. Strict projects refuse still.
// MoveItemsParams says which items move to which state, by whom.
type MoveItemsParams = queries.MoveItemsParams

// db is the database or the transaction of the change.
func MoveItems(ctx context.Context, db queries.DBTX, move queries.MoveItemsParams, anyway bool) (int32, error) {
	q := queries.New(db)
	rows, err := q.OpenBlockers(ctx, queries.OpenBlockersParams{StateID: move.StateID, ItemIds: move.ItemIds, Actor: move.Actor, Key: move.Key})
	if err != nil {
		return 0, err
	}
	if len(rows) > 0 && (rows[0].Rule == "strict" || !anyway) {
		refused := &BlockedWork{Rule: rows[0].Rule}
		for _, row := range rows {
			key := fmt.Sprintf("%s-%d", move.Key, row.Number)
			at := slices.IndexFunc(refused.Items, func(one blockedItem) bool { return one.Key == key })
			if at < 0 {
				at = len(refused.Items)
				refused.Items = append(refused.Items, blockedItem{Key: key, Blockers: []openBlocker{}})
			}
			if row.BlockerKey == "" {
				refused.Items[at].Hidden++
			} else {
				refused.Items[at].Blockers = append(refused.Items[at].Blockers, openBlocker{row.BlockerKey, row.BlockerTitle})
			}
		}
		return 0, refused
	}
	return q.MoveItems(ctx, move)
}

// ChangeRelation runs a change of a link and then writes down for whom that ends or starts a block.
func (s Service) ChangeRelation(ctx context.Context, actor uuid.UUID, relation uuid.UUID, ends []uuid.UUID, change func(*queries.Queries) error) error {
	return s.Tx(ctx, func(tx pgx.Tx) error {
		q := s.Queries.WithTx(tx)
		if relation != uuid.Nil {
			// A link that is gone gives nothing here, and the change itself reports that.
			if before, err := q.RelationTarget(ctx, relation); err == nil && !slices.Contains(ends, before) {
				ends = append(ends, before)
			}
		}
		if err := change(q); err != nil {
			return err
		}
		return q.NoteBlocked(ctx, queries.NoteBlockedParams{Actor: actor, ItemIds: ends})
	})
}
