package inbox

import (
	"context"
	"errors"
	"slices"

	"kam/internal/core/app"
	"kam/internal/core/inbox/queries"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// PageSize is how many entries one page of an inbox holds at most.
const PageSize = 100

// rounds is how often one page picks again for entries the person can no longer see.
const rounds = 4

// ErrBadCursor is a cursor that this inbox did not give.
var ErrBadCursor = errors.New("That page link is not valid any more. Reload and try again.")

type Service struct {
	app   *app.App
	kinds map[string]Kind
	names []string
}

// NewService makes the inbox of the item kind and these others.
func NewService(a *app.App, others ...Kind) Service {
	s := Service{app: a, kinds: map[string]Kind{}}
	for _, kind := range append([]Kind{itemKind{}}, others...) {
		s.kinds[kind.Name()] = kind
		s.names = append(s.names, kind.Name())
	}
	return s
}

// Kinds are the kinds a reader of the inbox may have: every kind for the person, and for an app the person allowed only
// those whose right it has.
func (s Service) Kinds(isApp bool, rights []string) []string {
	kinds := []string{}
	for _, name := range s.names {
		if !isApp || slices.Contains(rights, s.kinds[name].Right()) {
			kinds = append(kinds, name)
		}
	}
	return kinds
}

// Details are a zero detail of each kind, for the API description.
func (s Service) Details() []any {
	var details []any
	for _, name := range s.names {
		details = append(details, s.kinds[name].Detail())
	}
	return details
}

// Page asks for one page of an inbox.
type Page struct {
	Kinds  []string
	Cursor string
	Unread bool
	Limit  int
}

// List reads one page of a person's inbox, newest first, and the cursor of the next one, empty at the end. It never
// marks an entry read.
func (s Service) List(ctx context.Context, person uuid.UUID, page Page) ([]Entry, string, error) {
	beforeAt, beforeID, err := readCursor(page.Cursor)
	if err != nil {
		return nil, "", err
	}
	limit := min(max(page.Limit, 1), PageSize)
	q := queries.New(s.app.DB)
	var out []Entry
	for range rounds {
		need := limit - len(out)
		picked, err := s.pick(ctx, q, person, page, beforeAt, beforeID, need+1)
		if err != nil {
			return nil, "", err
		}
		more := len(picked) > need
		picked = picked[:min(len(picked), need)]
		shown, err := s.show(ctx, person, picked)
		if err != nil {
			return nil, "", err
		}
		for _, one := range picked {
			if what, ok := shown[one.ID]; ok {
				out = append(out, Entry{ID: one.ID, Kind: one.Kind, At: one.At.Time, Seen: one.Seen, Title: what.Title, Text: what.Text,
					Link: what.Link, Project: what.Project, Group: what.Group, Detail: what.Detail})
			}
		}
		if !more {
			return out, "", nil
		}
		last := picked[len(picked)-1]
		beforeAt, beforeID = last.At, &last.ID
		if len(out) == limit {
			break
		}
	}
	return out, cursorOf(beforeAt.Time, *beforeID), nil
}

// picked is one entry the pick chose, before its kind shows it.
type picked struct {
	ID   int64
	Kind string
	At   pgtype.Timestamptz
	Seen bool
}

func (s Service) pick(ctx context.Context, q *queries.Queries, person uuid.UUID, page Page, at pgtype.Timestamptz, id *int64, max int) ([]picked, error) {
	var out []picked
	if page.Unread {
		rows, err := q.PickUnreadEntries(ctx, queries.PickUnreadEntriesParams{Actor: person, Kinds: page.Kinds, BeforeAt: at, BeforeID: id, Max: int32(max)})
		for _, row := range rows {
			out = append(out, picked{row.ID, row.Kind, row.At, false})
		}
		return out, err
	}
	rows, err := q.PickEntries(ctx, queries.PickEntriesParams{Actor: person, Kinds: page.Kinds, BeforeAt: at, BeforeID: id, Max: int32(max)})
	for _, row := range rows {
		out = append(out, picked{row.ID, row.Kind, row.At, row.Seen})
	}
	return out, err
}

// show asks each kind about its entries of the page.
func (s Service) show(ctx context.Context, person uuid.UUID, entries []picked) (map[int64]Shown, error) {
	ids := map[string][]int64{}
	for _, one := range entries {
		ids[one.Kind] = append(ids[one.Kind], one.ID)
	}
	shown := map[int64]Shown{}
	for name, list := range ids {
		kind, ok := s.kinds[name]
		if !ok {
			continue
		}
		some, err := kind.Show(ctx, s.app.DB, person, list)
		if err != nil {
			return nil, err
		}
		for id, what := range some {
			shown[id] = what
		}
	}
	return shown, nil
}

// Unread counts the person's unread entries of these kinds that their inbox shows.
func (s Service) Unread(ctx context.Context, person uuid.UUID, kinds []string) (int64, error) {
	var total int64
	for _, name := range kinds {
		kind, ok := s.kinds[name]
		if !ok {
			continue
		}
		n, err := kind.Unread(ctx, s.app.DB, person)
		if err != nil {
			return 0, err
		}
		total += n
	}
	return total, nil
}

// SetSeen marks the person's own entries of these ids and kinds read or unread, and says how many it marked.
func (s Service) SetSeen(ctx context.Context, person uuid.UUID, kinds []string, ids []int64, seen bool) (int, error) {
	return s.mark(ctx, person, seen, func(q *queries.Queries) ([]marked, error) {
		rows, err := q.SetEntriesSeen(ctx, queries.SetEntriesSeenParams{Actor: person, Ids: ids, Kinds: kinds, Seen: seen})
		return markedOf(rows, func(row queries.SetEntriesSeenRow) marked { return marked{row.ID, row.Kind} }), err
	})
}

// ReadAll marks every unread entry of these kinds read, also on pages not loaded.
func (s Service) ReadAll(ctx context.Context, person uuid.UUID, kinds []string) error {
	_, err := s.mark(ctx, person, true, func(q *queries.Queries) ([]marked, error) {
		rows, err := q.ReadAllEntries(ctx, queries.ReadAllEntriesParams{Actor: person, Kinds: kinds})
		return markedOf(rows, func(row queries.ReadAllEntriesRow) marked { return marked{row.ID, row.Kind} }), err
	})
	return err
}

type marked struct {
	ID   int64
	Kind string
}

func markedOf[T any](rows []T, of func(T) marked) []marked {
	out := make([]marked, len(rows))
	for i, row := range rows {
		out[i] = of(row)
	}
	return out
}

// mark changes the entries and lets each kind do what follows, in one transaction.
func (s Service) mark(ctx context.Context, person uuid.UUID, seen bool, change func(*queries.Queries) ([]marked, error)) (int, error) {
	tx, err := s.app.DB.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	rows, err := change(queries.New(tx))
	if err != nil {
		return 0, err
	}
	ids := map[string][]int64{}
	for _, row := range rows {
		ids[row.Kind] = append(ids[row.Kind], row.ID)
	}
	for name, list := range ids {
		if kind, ok := s.kinds[name]; ok {
			if err := kind.Marked(ctx, tx, person, list, seen); err != nil {
				return 0, err
			}
		}
	}
	return len(rows), tx.Commit(ctx)
}
