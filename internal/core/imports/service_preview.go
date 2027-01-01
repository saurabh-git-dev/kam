package imports

import (
	"cmp"
	"context"
	"encoding/json"
	"slices"
	"strings"

	"kam/internal/contracts/points/importer"
	"kam/internal/core/imports/queries"
	"kam/internal/platform/support"

	"github.com/google/uuid"
)

// Preview is what a run found and how it will bring it over, for the admin to look at and change before it goes on.
type Preview struct {
	Statuses []StatusChoice `json:"statuses"`
	People   []PersonChoice `json:"people"`
	// Table is null for a source that has no columns to choose.
	Table *importer.Table `json:"table"`
	// Read is what the table was read with. Once it is what the admin chose, the preview shows that.
	Read  importer.Matching `json:"read"`
	Items []PreviewItem     `json:"items"`
	// New and Known count the items that will be added and those an earlier import brought, which are updated.
	New   int `json:"new"`
	Known int `json:"known"`
	// Labels, Modules and Cycles are those the project does not have yet.
	Labels  []string `json:"labels"`
	Modules []string `json:"modules"`
	Cycles  []string `json:"cycles"`
}

type StatusChoice struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Count int    `json:"count"`
	State string `json:"state" format:"uuid"`
	// Guessed means that no status of the project has this name, so State is only of the same kind.
	Guessed bool `json:"guessed"`
}

// PersonChoice is someone of the source, with the member that the rules found, or null.
type PersonChoice struct {
	Name     string     `json:"name"`
	Items    int        `json:"items"`
	Comments int        `json:"comments"`
	Member   *uuid.UUID `json:"member"`
}

// PreviewItem is an item as it will be written. Its status and people are named as in the source.
type PreviewItem struct {
	Key         string   `json:"key"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Status      string   `json:"status"`
	Priority    string   `json:"priority"`
	Labels      []string `json:"labels"`
	People      []string `json:"people"`
	StartDate   string   `json:"startDate"`
	DueDate     string   `json:"dueDate"`
	Module      string   `json:"module"`
	Cycle       string   `json:"cycle"`
	Comments    int      `json:"comments"`
}

// How much of a source the preview shows. What is beyond goes by the rules.
const (
	mostStatuses     = 200
	mostPeople       = 300
	mostNames        = 100
	mostPreviewItems = 5
)

// projectNow is what the project has that an import is matched to.
type projectNow struct {
	states []queries.ImportStatesRow
	match  func(importer.Person) (uuid.UUID, bool)
}

func (r *run) savePreview(ctx context.Context, batch importer.Batch, project projectNow, table importer.Tabular, read importer.Matching) error {
	names, err := r.queries.ImportNames(ctx, queries.ImportNamesParams{ProjectID: r.project, Actor: r.actor})
	if err != nil {
		return err
	}
	rows, err := r.queries.ImportedItems(ctx, queries.ImportedItemsParams{ProjectID: r.project, Source: r.source.Name(), Site: batch.Site, Actor: r.actor})
	if err != nil {
		return err
	}
	known := map[string]bool{}
	for _, row := range rows {
		known[row.SourceKey] = true
	}
	shown := newPreview(batch.Items, project, names, known)
	shown.Read = read
	if table == nil {
		shown.Read.Columns = map[string]string{}
	} else {
		shown.Table = new(tableExcerpt(table.Table()))
	}
	written, err := json.Marshal(shown)
	if err != nil {
		return err
	}
	return r.queries.SaveImportPreview(ctx, queries.SaveImportPreviewParams{ID: r.id, Label: support.Cut(batch.Label, 300), Found: int32(len(batch.Items)),
		Preview: written, Skipped: r.skippedJSON()})
}

func newPreview(found []importer.Item, project projectNow, names []queries.ImportNamesRow, known map[string]bool) Preview {
	shown := Preview{Statuses: Suggest(found, project.states), People: findPeople(found, project.match), Items: []PreviewItem{}}
	shown.Statuses = shown.Statuses[:min(len(shown.Statuses), mostStatuses)]
	has := map[string]bool{}
	for _, one := range names {
		has[one.Kind+" "+one.Name] = true
	}
	missing := func(kind, name string, into *[]string) {
		name = limitName(name)
		key := kind + " " + strings.ToLower(name)
		if name != "" && !has[key] && len(*into) < mostNames {
			has[key] = true
			*into = append(*into, excerpt(name, 120))
		}
	}
	shown.Labels, shown.Modules, shown.Cycles = []string{}, []string{}, []string{}
	for _, item := range found {
		if known[item.Key] {
			shown.Known++
		} else {
			shown.New++
		}
		if len(shown.Items) < mostPreviewItems {
			shown.Items = append(shown.Items, previewItem(item))
		}
		for _, name := range item.Labels {
			missing("label", name, &shown.Labels)
		}
		missing("module", item.Module, &shown.Modules)
		// A cycle without dates is not made.
		if item.Cycle != nil && day(item.Cycle.StartsOn).Valid && day(item.Cycle.EndsOn).Valid {
			missing("cycle", item.Cycle.Name, &shown.Cycles)
		}
	}
	return shown
}

func previewItem(item importer.Item) PreviewItem {
	one := PreviewItem{Key: excerpt(importer.ShownKey(item.Key), 120), Title: cleanTitle(item.Title), Description: excerpt(item.Description, 300),
		Status: item.Status.Name, Priority: item.Priority, Labels: []string{}, People: []string{}, StartDate: item.StartDate, DueDate: item.DueDate,
		Module: excerpt(item.Module, 120), Comments: len(item.Comments)}
	for _, name := range item.Labels[:min(len(item.Labels), 20)] {
		one.Labels = append(one.Labels, excerpt(name, 120))
	}
	for _, p := range item.Assignees[:min(len(item.Assignees), 20)] {
		one.People = append(one.People, personName(p))
	}
	if item.Cycle != nil {
		one.Cycle = excerpt(item.Cycle.Name, 120)
	}
	return one
}

// findPeople lists who is assigned or wrote a comment, those with the most work first.
func findPeople(found []importer.Item, match func(importer.Person) (uuid.UUID, bool)) []PersonChoice {
	people, at := []PersonChoice{}, map[string]int{}
	count := func(p importer.Person) *PersonChoice {
		name := personName(p)
		i, ok := at[name]
		if !ok {
			i = len(people)
			at[name] = i
			people = append(people, PersonChoice{Name: name})
			if id, found := match(p); found {
				people[i].Member = &id
			}
		}
		return &people[i]
	}
	for _, item := range found {
		for _, p := range item.Assignees {
			count(p).Items++
		}
		for _, c := range item.Comments {
			count(c.Author).Comments++
		}
	}
	slices.SortStableFunc(people, func(a, b PersonChoice) int {
		return cmp.Or(cmp.Compare(b.Items, a.Items), cmp.Compare(b.Comments, a.Comments))
	})
	return people[:min(len(people), mostPeople)]
}

func tableExcerpt(table importer.Table) importer.Table {
	columns := make([]importer.Column, len(table.Columns))
	for i, one := range table.Columns {
		columns[i] = importer.Column{Name: one.Name, Field: one.Field, Samples: []string{}, Frequent: []importer.Value{}}
		for _, text := range one.Samples {
			columns[i].Samples = append(columns[i].Samples, excerpt(text, 80))
		}
		for _, value := range one.Frequent {
			columns[i].Frequent = append(columns[i].Frequent, importer.Value{Text: excerpt(value.Text, 80), Count: value.Count})
		}
	}
	table.Columns = columns
	return table
}

// excerpt is text of the source as kam may keep and show it: on one line, cut, and without credentials.
func excerpt(text string, limit int) string {
	// Scrubbing all of a long text that is then cut would only cost time.
	text = support.Cut(text, 20*limit)
	return support.Cut(strings.Join(strings.Fields(support.ScrubSecrets(text)), " "), limit)
}
