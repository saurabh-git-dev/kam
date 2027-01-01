package imports

import (
	"strings"
	"testing"

	"kam/internal/contracts/points/importer"
	"kam/internal/core/imports/queries"

	"github.com/google/uuid"
)

func TestMatcher(t *testing.T) {
	ada, sam, otherSam := uuid.New(), uuid.New(), uuid.New()
	match := matcher([]queries.ImportPeopleRow{
		{ID: ada, Email: "ada@example.com", Name: "Ada Byron", Login: "ada-b"},
		{ID: sam, Email: "sam@example.com", Name: "Sam Lee"},
		{ID: otherSam, Email: "sam2@example.com", Name: "sam  lee"},
	})
	for _, one := range []struct {
		person importer.Person
		want   uuid.UUID
	}{
		{importer.Person{Email: "ADA@example.com"}, ada},
		{importer.Person{Login: "Ada-B"}, ada},
		{importer.Person{Name: "ada  byron"}, ada},
		{importer.Person{Name: "Sam Lee"}, uuid.Nil},
		{importer.Person{Name: "Sam Lee", Email: "sam@example.com"}, sam},
		{importer.Person{}, uuid.Nil},
	} {
		if got, found := match(one.person); got != one.want || found != (one.want != uuid.Nil) {
			t.Errorf("%+v is %s", one.person, got)
		}
	}
	nobody := Choices{People: map[string]*uuid.UUID{"Ada Byron": nil, "Sam Lee": &otherSam}}.person(match)
	if _, found := nobody(importer.Person{Name: "Ada Byron"}); found {
		t.Error("someone left out is matched")
	}
	if got, _ := nobody(importer.Person{Name: "Sam Lee"}); got != otherSam {
		t.Error("the choice does not win")
	}
}

func TestNewPreview(t *testing.T) {
	todo, ada := uuid.New(), uuid.New()
	project := projectNow{states: []queries.ImportStatesRow{{ID: todo, Name: "Todo", StateGroup: "unstarted"}},
		match: matcher([]queries.ImportPeopleRow{{ID: ada, Name: "Ada"}})}
	found := []importer.Item{
		{Key: "A-1", Title: "One", Description: "password: hunter2secret99", Status: importer.Status{Name: "Todo"}, Labels: []string{"Old", "New"}, Module: "Launch",
			Cycle: &importer.Plan{Name: "No dates"}, Comments: []importer.Comment{{Author: importer.Person{Name: "Ada"}}}},
		{Key: "A-2", Title: "Two", Status: importer.Status{Name: "Todo"}, Labels: []string{"new"}, Assignees: []importer.Person{{Name: "Bo"}},
			Cycle: &importer.Plan{Name: "Sprint 1", StartsOn: "2026-01-01", EndsOn: "2026-01-14"}},
	}
	got := newPreview(found, project, []queries.ImportNamesRow{{Kind: "label", Name: "old"}}, map[string]bool{"A-2": true})
	if got.New != 1 || got.Known != 1 || strings.Join(got.Labels, "|") != "New" || strings.Join(got.Modules, "|") != "Launch" || strings.Join(got.Cycles, "|") != "Sprint 1" {
		t.Fatalf("%+v", got)
	}
	if len(got.People) != 2 || got.People[0].Name != "Bo" || got.People[0].Member != nil || *got.People[1].Member != ada || got.People[1].Comments != 1 {
		t.Fatalf("%+v", got.People)
	}
	if strings.Contains(got.Items[0].Description, "hunter2") {
		t.Fatal("a secret is in the preview")
	}
}
