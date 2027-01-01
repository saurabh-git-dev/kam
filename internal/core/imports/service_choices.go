package imports

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"
	"time"

	"kam/internal/contracts/points/importer"
	"kam/internal/core/imports/queries"

	"github.com/google/uuid"
)

// Choices are what the admin changed in the preview. Names are those of the source.
type Choices struct {
	Statuses map[string]uuid.UUID `json:"statuses" check:"max=1600"`
	// People gives the member for each person; null leaves their work unassigned.
	People map[string]*uuid.UUID `json:"people" check:"max=1600"`
	// Columns gives the column for each field; left out, the importer's own rules choose.
	Columns  map[string]string `json:"columns,omitempty" nullable:"true" check:"max=40"`
	DayFirst *bool             `json:"dayFirst,omitempty"`
}

type answer struct {
	choices   Choices
	confirmed bool
}

// person is who someone of the source is: the one chosen, or the one that the rules find.
func (c Choices) person(byRules func(importer.Person) (uuid.UUID, bool)) func(importer.Person) (uuid.UUID, bool) {
	return func(p importer.Person) (uuid.UUID, bool) {
		if chosen, ok := c.People[personName(p)]; ok {
			if chosen == nil {
				return uuid.Nil, false
			}
			return *chosen, true
		}
		return byRules(p)
	}
}

func sameMatching(a, b importer.Matching) bool {
	sameOrder := a.DayFirst == b.DayFirst || a.DayFirst != nil && b.DayFirst != nil && *a.DayFirst == *b.DayFirst
	return sameOrder && maps.Equal(a.Columns, b.Columns)
}

// carry reads the source and shows a preview until the admin confirms it, then brings the items over. When other
// columns are chosen, it reads the source again for a new preview.
func (r *run) carry(ctx context.Context) error {
	table, _ := r.source.(importer.Tabular)
	var byRules map[string]string
	var read importer.Matching
	var said answer
	changed := func(c Choices) bool {
		return table != nil && !sameMatching(read, importer.Matching{Columns: orRules(c.Columns, byRules), DayFirst: c.DayFirst})
	}
	for {
		batch, err := r.fetch(ctx)
		if err != nil {
			return err
		}
		if table != nil && byRules == nil {
			byRules = columnsRead(table.Table())
			read.Columns = byRules
		}
		project, err := r.readProject(ctx)
		if err != nil {
			return err
		}
		if err := r.savePreview(ctx, batch, project, table, read); err != nil {
			return err
		}
		if len(batch.Items) == 0 && (table == nil || table.Table().Rows == 0) {
			return nil
		}
		if !said.confirmed {
			if said, err = r.wait(ctx, changed); err != nil {
				return err
			}
		}
		if !changed(said.choices) {
			return r.write(ctx, batch, said.choices, project)
		}
		read = importer.Matching{Columns: orRules(said.choices.Columns, byRules), DayFirst: said.choices.DayFirst}
		table.Match(read)
	}
}

func orRules(chosen, byRules map[string]string) map[string]string {
	if chosen == nil {
		return byRules
	}
	return chosen
}

func columnsRead(table importer.Table) map[string]string {
	columns := map[string]string{}
	for _, one := range table.Columns {
		if one.Field != "" {
			columns[one.Field] = one.Name
		}
	}
	return columns
}

// wait gives the admin's answer once they confirm it, or when changed says that the preview no longer fits it.
func (r *run) wait(ctx context.Context, changed func(Choices) bool) (answer, error) {
	r.waiting.Store(true)
	defer r.waiting.Store(false)
	late := time.NewTimer(r.Wait)
	defer late.Stop()
	for {
		select {
		case said := <-r.answers:
			if said.confirmed || changed(said.choices) {
				return said, nil
			}
		case <-ctx.Done():
			return answer{}, ctx.Err()
		case <-late.C:
			return answer{}, importer.Problem("Nobody confirmed the import in time, so nothing was brought over. Start it again when you are ready.")
		}
	}
}

func (r *run) fetch(ctx context.Context) (importer.Batch, error) {
	batch, err := r.source.Fetch(ctx, func(n int) { r.found.Store(int32(n)) })
	if err != nil {
		if ctx.Err() != nil {
			return batch, ctx.Err()
		}
		// The sources write their errors for the admin and never put the token in them.
		return batch, importer.Problem(err.Error())
	}
	for i := range batch.Items {
		status := &batch.Items[i].Status
		status.Name = cmp.Or(excerpt(status.Name, 120), "(no status)")
	}
	r.found.Store(int32(len(batch.Items)))
	r.mu.Lock()
	r.skipped = append([]importer.Skip{}, batch.Skipped...)
	r.mu.Unlock()
	return batch, nil
}

func (r *run) readProject(ctx context.Context) (now projectNow, err error) {
	now.states, err = r.queries.ImportStates(ctx, queries.ImportStatesParams{ProjectID: r.project, Actor: r.actor})
	if err != nil {
		return now, err
	}
	if len(now.states) == 0 {
		return now, importer.Problem("You may no longer manage this project, or it has no statuses.")
	}
	people, err := r.queries.ImportPeople(ctx, queries.ImportPeopleParams{ProjectID: r.project, Actor: r.actor, Accounts: accounts(r.source.Name())})
	if err != nil {
		return now, err
	}
	now.match = matcher(people)
	return now, nil
}

// members are the people that someone of the source can be matched to, by name.
func (s Service) members(ctx context.Context, project, actor uuid.UUID) ([]Member, error) {
	rows, err := s.queries.ImportPeople(ctx, queries.ImportPeopleParams{ProjectID: project, Actor: actor})
	if err != nil {
		return nil, err
	}
	members := make([]Member, len(rows))
	for i, row := range rows {
		members[i] = Member{ID: row.ID, Name: cmp.Or(row.Name, row.Email)}
	}
	slices.SortFunc(members, func(a, b Member) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return members, nil
}
